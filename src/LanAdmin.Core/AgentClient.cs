using System.Net.Security;
using System.Net.Sockets;
using System.Security.Cryptography;

namespace LanAdmin.Core;

/// <summary>Kết nối từ bảng điều khiển tới một agent.</summary>
public sealed class AgentClient : IDisposable
{
    private readonly TcpClient _tcp;
    private readonly SslStream _tls;
    private readonly SemaphoreSlim _gate = new(1);

    private AgentClient(TcpClient tcp, SslStream tls) => (_tcp, _tls) = (tcp, tls);

    public static async Task<AgentClient> ConnectAsync(string host, int port, string password, CancellationToken ct = default)
    {
        using var timeout = CancellationTokenSource.CreateLinkedTokenSource(ct);
        timeout.CancelAfter(TimeSpan.FromSeconds(15));
        var tcp = new TcpClient();
        SslStream? tls = null;
        try
        {
            await tcp.ConnectAsync(host, port, timeout.Token);
            byte[] certHash = [];
            // Chứng chỉ tự ký: không tin qua CA mà kiểm bằng chữ ký HMAC ở bước sau.
            tls = new SslStream(tcp.GetStream(), false, (_, certificate, _, _) =>
            {
                if (certificate == null) return false;
                certHash = SHA256.HashData(certificate.GetRawCertData());
                return true;
            });
            await tls.AuthenticateAsClientAsync(new SslClientAuthenticationOptions { TargetHost = "LanAdmin Agent" }, timeout.Token);

            var hello = await Wire.ReadAsync(tls, Wire.MaxHandshakeFrame, timeout.Token);
            if (hello is not { Command: Command.Hello, Data.Length: 64 }) throw new InvalidDataException("Agent trả lời sai giao thức.");
            var agentNonce = hello.Data[32..];
            var adminNonce = Auth.NewRandom();
            var key = Auth.DeriveKey(password, hello.Data[..32]);
            var proof = Auth.Proof(key, "admin", agentNonce, adminNonce, certHash);
            await Wire.WriteAsync(tls, new Packet(Command.Auth, Data: [.. adminNonce, .. proof]), timeout.Token);

            var result = await Wire.ReadAsync(tls, Wire.MaxHandshakeFrame, timeout.Token);
            if (result.Command != Command.Ok) throw new UnauthorizedAccessException(result.Text ?? "Xác thực thất bại.");
            var expected = Auth.Proof(key, "agent", agentNonce, adminNonce, certHash);
            if (result.Data == null || !Auth.Matches(expected, result.Data))
                throw new UnauthorizedAccessException("Máy này không chứng minh được là agent hợp lệ.");
            return new AgentClient(tcp, tls);
        }
        catch
        {
            tls?.Dispose();
            tcp.Dispose();
            throw;
        }
    }

    public async Task<byte[]?> SendAsync(Command command, string? text = null, CancellationToken ct = default)
    {
        using var timeout = CancellationTokenSource.CreateLinkedTokenSource(ct);
        timeout.CancelAfter(TimeSpan.FromSeconds(20));
        await _gate.WaitAsync(timeout.Token);
        try
        {
            Packet reply;
            try
            {
                await Wire.WriteAsync(_tls, new Packet(command, text), timeout.Token);
                reply = await Wire.ReadAsync(_tls, ct: timeout.Token);
            }
            catch
            {
                Dispose(); // Luồng đã lệch khung, không dùng lại được.
                throw;
            }
            return reply.Command == Command.Ok ? reply.Data : throw new InvalidOperationException(reply.Text);
        }
        finally { _gate.Release(); }
    }

    public Task SendInputAsync(IReadOnlyList<InputEvent> events, CancellationToken ct = default) =>
        SendAsync(Command.Input, System.Text.Json.JsonSerializer.Serialize(events), ct);

    public bool Connected => _tcp.Client?.Connected == true;

    public void Dispose()
    {
        _tls.Dispose();
        _tcp.Dispose();
    }
}
