using System.Collections.Concurrent;
using System.Net;
using System.Net.Security;
using System.Net.Sockets;
using System.Security.Authentication;
using System.Security.Cryptography;
using System.Security.Cryptography.X509Certificates;
using System.Text.Json;

namespace LanAdmin.Core;

/// <summary>Các thao tác trên máy được quản lý.</summary>
public interface IAgentActions
{
    /// <param name="maxWidth">Thu ảnh về không rộng quá mức này.</param>
    byte[] CaptureScreen(int maxWidth);
    void Lock();
    void ShowMessage(string text);
    /// <param name="delaySeconds">0 là làm ngay, không chờ người dùng lưu việc.</param>
    void Shutdown(bool restart, int delaySeconds);
    void CancelShutdown();
    /// <summary>Thư mục lưu file quản trị viên gửi tới.</summary>
    string ReceiveFolder { get; }
    /// <summary>Báo cho người dùng máy biết có file mới.</summary>
    void FileReceived(string path);
    void SendInput(IReadOnlyList<InputEvent> events);
    /// <summary>Gọi khi quản trị viên kết nối/ngắt, để người dùng máy luôn được biết.</summary>
    void SessionChanged(string adminAddress, bool connected);
    ActivityEntry[] GetActivity(DateOnly day) => throw new NotSupportedException("Máy này chưa hỗ trợ thống kê.");
    Restrictions GetRestrictions() => throw new NotSupportedException("Lệnh không được hỗ trợ.");
    void SetRestrictions(Restrictions restrictions) => throw new NotSupportedException("Lệnh không được hỗ trợ.");
    void SetMute(bool on) => throw new NotSupportedException("Lệnh không được hỗ trợ.");
    void SetBlank(bool on) => throw new NotSupportedException("Lệnh không được hỗ trợ.");
    ProcessEntry[] GetProcesses() => throw new NotSupportedException("Lệnh không được hỗ trợ.");
    void KillProcess(int id) => throw new NotSupportedException("Lệnh không được hỗ trợ.");
    LocationFix[] GetLocations() => throw new NotSupportedException("Chỉ tablet Android có định vị.");
    InstallState GetInstalls() => throw new NotSupportedException("Chỉ tablet Android có duyệt cài ứng dụng.");
    void SetInstallLock(bool on) => throw new NotSupportedException("Chỉ tablet Android có duyệt cài ứng dụng.");
    void DecideInstall(string id, bool approve) => throw new NotSupportedException("Chỉ tablet Android có duyệt cài ứng dụng.");
    FileAlert[] GetAlerts() => throw new NotSupportedException("Chỉ máy Windows có cảnh báo gửi file.");
    ChatOnly GetChatOnly() => throw new NotSupportedException("Chỉ máy Windows có chế độ chỉ cho chat.");
    void SetChatOnly(ChatOnly apps) => throw new NotSupportedException("Chỉ máy Windows có chế độ chỉ cho chat.");
    BlockList GetBlocks() => throw new NotSupportedException("Lệnh không được hỗ trợ.");
    void SetBlocks(BlockList blocks) => throw new NotSupportedException("Lệnh không được hỗ trợ.");
}

public sealed record AgentCredential(byte[] Salt, byte[] Key)
{
    public static AgentCredential Create(string password)
    {
        if (password.Length < Auth.MinPasswordLength)
            throw new ArgumentException($"Mật khẩu cần ít nhất {Auth.MinPasswordLength} ký tự.");
        var salt = Auth.NewRandom();
        return new AgentCredential(salt, Auth.DeriveKey(password, salt));
    }

    public bool Verify(string password) => Auth.Matches(Key, Auth.DeriveKey(password, Salt));
}

public sealed class AgentServer : IDisposable
{
    public const int MaxImageWidth = 1600;
    public const int DefaultShutdownDelay = 30;
    public const int MaxShutdownDelay = 600;
    private const int MaxFailures = 5;
    private static readonly TimeSpan LockoutTime = TimeSpan.FromMinutes(5);
    private static readonly TimeSpan HandshakeTimeout = TimeSpan.FromSeconds(15);

    private readonly AgentCredential _credential;
    private readonly IAgentActions _actions;
    private readonly X509Certificate2 _certificate = CreateCertificate();
    private readonly TcpListener _listener;
    private readonly CancellationTokenSource _stop = new();
    private readonly ConcurrentDictionary<IPAddress, (int Count, DateTime Last)> _failures = new();
    private readonly SemaphoreSlim _slots = new(16);

    private readonly Command[]? _allowed;

    /// <param name="allowed">Nếu có, chỉ nhận các lệnh này.</param>
    public AgentServer(AgentCredential credential, IAgentActions actions, IPAddress address, int port, Command[]? allowed = null)
    {
        _allowed = allowed;
        _credential = credential;
        _actions = actions;
        _listener = new TcpListener(address, port);
    }

    public int Port => ((IPEndPoint)_listener.LocalEndpoint).Port;

    public void Start()
    {
        _listener.Start();
        _ = AcceptLoopAsync();
    }

    private async Task AcceptLoopAsync()
    {
        while (!_stop.IsCancellationRequested)
        {
            try
            {
                var client = await _listener.AcceptTcpClientAsync(_stop.Token);
                if (_slots.Wait(0)) _ = HandleAsync(client);
                else client.Dispose();
            }
            catch (OperationCanceledException) { return; }
            catch (SocketException) { if (_stop.IsCancellationRequested) return; }
        }
    }

    private async Task HandleAsync(TcpClient client)
    {
        string? session = null;
        var held = new HeldInputs();
        byte[]? lastScreen = null;
        using var files = new FileReceiver(_actions.ReceiveFolder);
        try
        {
            using var _ = client;
            var remote = ((IPEndPoint)client.Client.RemoteEndPoint!).Address;
            if (IsLockedOut(remote)) return;

            await using var tls = new SslStream(client.GetStream());
            using (var timeout = CancellationTokenSource.CreateLinkedTokenSource(_stop.Token))
            {
                timeout.CancelAfter(HandshakeTimeout);
                await tls.AuthenticateAsServerAsync(new SslServerAuthenticationOptions { ServerCertificate = _certificate }, timeout.Token);
                if (!await AuthenticateAsync(tls, remote, timeout.Token)) return;
            }

            session = remote.ToString();
            _actions.SessionChanged(session, true);
            while (!_stop.IsCancellationRequested)
            {
                var request = await Wire.ReadAsync(tls, ct: _stop.Token);
                var reply = Execute(request, held, files);
                if (request.Command == Command.Screenshot) reply = SkipUnchanged(reply, ref lastScreen);
                await Wire.WriteAsync(tls, reply, _stop.Token);
            }
        }
        catch (Exception e) when (e is IOException or InvalidDataException or AuthenticationException
                                     or OperationCanceledException or SocketException or JsonException)
        {
            // Mất kết nối hoặc dữ liệu sai: đóng phiên.
        }
        finally
        {
            if (session != null)
            {
                try { _actions.SendInput(held.ReleaseAll()); }
                catch (InvalidOperationException) { } // VD: máy đang khóa.
                _actions.SessionChanged(session, false);
            }
            _slots.Release();
        }
    }

    /// <summary>
    /// Màn hình không đổi so với lần gửi trước trong phiên này thì trả Ok không kèm dữ liệu, đỡ tốn đường truyền.
    /// </summary>
    private static Packet SkipUnchanged(Packet reply, ref byte[]? last)
    {
        if (reply is not { Command: Command.Ok, Data: { } image })
        {
            last = null; // Lỗi: bảng điều khiển đã xóa ảnh, lần sau phải gửi đủ.
            return reply;
        }
        var hash = SHA256.HashData(image);
        if (last != null && hash.AsSpan().SequenceEqual(last)) return new Packet(Command.Ok);
        last = hash;
        return reply;
    }

    private async Task<bool> AuthenticateAsync(Stream stream, IPAddress remote, CancellationToken ct)
    {
        var agentNonce = Auth.NewRandom();
        await Wire.WriteAsync(stream, new Packet(Command.Hello, Data: [.. _credential.Salt, .. agentNonce]), ct);

        var reply = await Wire.ReadAsync(stream, Wire.MaxHandshakeFrame, ct);
        var certHash = SHA256.HashData(_certificate.RawData);
        if (reply is { Command: Command.Auth, Data.Length: 64 })
        {
            var adminNonce = reply.Data[..32];
            var expected = Auth.Proof(_credential.Key, "admin", agentNonce, adminNonce, certHash);
            if (Auth.Matches(expected, reply.Data.AsSpan(32)))
            {
                _failures.TryRemove(remote, out _);
                var proof = Auth.Proof(_credential.Key, "agent", agentNonce, adminNonce, certHash);
                await Wire.WriteAsync(stream, new Packet(Command.Ok, Data: proof), ct);
                return true;
            }
        }

        _failures.AddOrUpdate(remote, (1, DateTime.UtcNow), (_, f) => (f.Count + 1, DateTime.UtcNow));
        await Wire.WriteAsync(stream, new Packet(Command.Error, "Sai mật khẩu."), ct);
        return false;
    }

    private bool IsLockedOut(IPAddress address)
    {
        if (!_failures.TryGetValue(address, out var f)) return false;
        if (DateTime.UtcNow - f.Last > LockoutTime) { _failures.TryRemove(address, out _); return false; }
        return f.Count >= MaxFailures;
    }

    private Packet Execute(Packet request, HeldInputs held, FileReceiver files)
    {
        if (_allowed != null && !_allowed.Contains(request.Command))
            return new Packet(Command.Error, "Lệnh không được hỗ trợ.");
        try
        {
            switch (request.Command)
            {
                case Command.Screenshot:
                    var width = int.TryParse(request.Text, out var w) ? Math.Clamp(w, 160, MaxImageWidth) : MaxImageWidth;
                    return new Packet(Command.Ok, Data: _actions.CaptureScreen(width));
                case Command.Lock: _actions.Lock(); break;
                case Command.Message:
                    var text = request.Text?.Trim();
                    if (string.IsNullOrEmpty(text) || text.Length > 1000)
                        return new Packet(Command.Error, "Tin nhắn phải từ 1 đến 1000 ký tự.");
                    _actions.ShowMessage(text);
                    break;
                case Command.Shutdown: _actions.Shutdown(restart: false, Delay(request.Text)); break;
                case Command.Restart: _actions.Shutdown(restart: true, Delay(request.Text)); break;
                case Command.CancelShutdown: _actions.CancelShutdown(); break;
                case Command.Input:
                    var events = JsonSerializer.Deserialize<List<InputEvent>>(request.Text ?? "[]");
                    if (events == null || events.Count > InputEvent.MaxBatch || !events.All(e => e is { IsValid: true }))
                        return new Packet(Command.Error, "Dữ liệu điều khiển không hợp lệ.");
                    foreach (var e in events) held.Track(e);
                    _actions.SendInput(events);
                    break;
                case Command.FileStart:
                    var offer = JsonSerializer.Deserialize<FileOffer>(request.Text ?? "null");
                    if (offer == null) return new Packet(Command.Error, "Thiếu thông tin file.");
                    files.Start(offer);
                    break;
                case Command.FileChunk: files.Append(request.Data ?? []); break;
                case Command.FileEnd: _actions.FileReceived(files.Finish(request.Data ?? [])); break;
                case Command.GetActivity:
                    if (!ActivityLog.TryParse(request.Text, out var day)) return new Packet(Command.Error, "Ngày không hợp lệ.");
                    return new Packet(Command.Ok, Data: JsonSerializer.SerializeToUtf8Bytes(_actions.GetActivity(day)));
                case Command.GetRestrictions:
                    return new Packet(Command.Ok, Data: JsonSerializer.SerializeToUtf8Bytes(_actions.GetRestrictions()));
                case Command.SetRestrictions:
                    var restrictions = JsonSerializer.Deserialize<Restrictions>(request.Text ?? "null");
                    if (restrictions == null) return new Packet(Command.Error, "Thiếu danh sách hạn chế.");
                    _actions.SetRestrictions(restrictions);
                    break;
                case Command.SetMute: _actions.SetMute(request.Text == "1"); break;
                case Command.SetBlank: _actions.SetBlank(request.Text == "1"); break;
                case Command.GetProcesses:
                    return new Packet(Command.Ok, Data: JsonSerializer.SerializeToUtf8Bytes(_actions.GetProcesses()));
                case Command.KillProcess:
                    if (!int.TryParse(request.Text, out var id) || id <= 0) return new Packet(Command.Error, "Tiến trình không hợp lệ.");
                    _actions.KillProcess(id);
                    break;
                case Command.GetLocations:
                    return new Packet(Command.Ok, Data: JsonSerializer.SerializeToUtf8Bytes(_actions.GetLocations()));
                case Command.GetInstalls:
                    return new Packet(Command.Ok, Data: JsonSerializer.SerializeToUtf8Bytes(_actions.GetInstalls()));
                case Command.SetInstallLock: _actions.SetInstallLock(request.Text == "1"); break;
                case Command.DecideInstall:
                    var answer = (request.Text ?? "").Split('|');
                    if (answer.Length != 2 || answer[0].Length == 0 || answer[1] is not ("0" or "1"))
                        return new Packet(Command.Error, "Trả lời không hợp lệ.");
                    _actions.DecideInstall(answer[0], answer[1] == "1");
                    break;
                case Command.GetAlerts:
                    return new Packet(Command.Ok, Data: JsonSerializer.SerializeToUtf8Bytes(_actions.GetAlerts()));
                case Command.GetChatOnly:
                    return new Packet(Command.Ok, Data: JsonSerializer.SerializeToUtf8Bytes(_actions.GetChatOnly()));
                case Command.SetChatOnly:
                    var wanted = JsonSerializer.Deserialize<ChatOnly>(request.Text ?? "null");
                    if (wanted?.Apps == null) return new Packet(Command.Error, "Thiếu danh sách ứng dụng.");
                    _actions.SetChatOnly(ChatOnly.Create(wanted.Apps));
                    break;
                case Command.GetBlocks:
                    return new Packet(Command.Ok, Data: JsonSerializer.SerializeToUtf8Bytes(_actions.GetBlocks()));
                case Command.SetBlocks:
                    var blocks = JsonSerializer.Deserialize<BlockList>(request.Text ?? "null");
                    if (blocks?.Sites == null || blocks.Apps == null) return new Packet(Command.Error, "Thiếu danh sách chặn.");
                    _actions.SetBlocks(BlockList.Create(blocks.Sites, blocks.Apps));
                    break;
                default: return new Packet(Command.Error, "Lệnh không được hỗ trợ.");
            }
            return new Packet(Command.Ok);
        }
        catch (Exception e)
        {
            return new Packet(Command.Error, e.Message);
        }
    }

    private static int Delay(string? text) =>
        int.TryParse(text, out var seconds) ? Math.Clamp(seconds, 0, MaxShutdownDelay) : DefaultShutdownDelay;

    private static X509Certificate2 CreateCertificate()
    {
        using var key = RSA.Create(2048);
        var request = new CertificateRequest("CN=LanAdmin Agent", key, HashAlgorithmName.SHA256, RSASignaturePadding.Pkcs1);
        using var certificate = request.CreateSelfSigned(DateTimeOffset.UtcNow.AddDays(-1), DateTimeOffset.UtcNow.AddYears(5));
        // Nạp lại từ PFX để SChannel trên Windows dùng được khóa riêng.
        return new X509Certificate2(certificate.Export(X509ContentType.Pfx));
    }

    public void Dispose()
    {
        _stop.Cancel();
        _listener.Stop();
        _certificate.Dispose();
    }
}
