using System.ComponentModel;
using System.Diagnostics;
using System.Net;
using System.Text;
using System.Text.Json;
using LanAdmin.Core;

namespace LanAdmin.Agent;

/// <summary>
/// Chạy quyền SYSTEM (tác vụ theo lịch, chỉ có ở bản cài cố định) để sửa file hosts và tắt ứng dụng bị chặn.
/// Danh sách nằm trong Program Files nên người dùng thường không sửa được.
/// </summary>
internal sealed class Blocker : IAgentActions
{
    private static readonly string HostsPath = Path.Combine(Environment.SystemDirectory, "drivers", "etc", "hosts");

    private readonly object _gate = new();
    private readonly string _listPath;
    private BlockList _blocks;
    private Restrictions _restrictions;

    private Blocker(string listPath)
    {
        _listPath = listPath;
        _blocks = Load(listPath);
        _restrictions = LoadRestrictions(listPath);
    }

    private static string RestrictionsPath(string listPath) => Path.Combine(Path.GetDirectoryName(listPath)!, "restrictions.json");

    private static Restrictions LoadRestrictions(string listPath)
    {
        try
        {
            var path = RestrictionsPath(listPath);
            return File.Exists(path) ? JsonSerializer.Deserialize<Restrictions>(File.ReadAllText(path)) ?? new() : new();
        }
        catch (Exception e) when (e is IOException or JsonException) { return new(); }
    }

    public Restrictions GetRestrictions()
    {
        lock (_gate) return _restrictions;
    }

    public void SetRestrictions(Restrictions restrictions)
    {
        lock (_gate)
        {
            // Lưu trước: nếu áp dụng dở dang thì khi gỡ vẫn biết để mở lại.
            var old = _restrictions;
            File.WriteAllText(RestrictionsPath(_listPath), JsonSerializer.Serialize(restrictions));
            _restrictions = restrictions;
            try { SystemRestrictions.Apply(old, restrictions); }
            catch
            {
                // Coi mọi mục đã đụng tới là đang khóa, để bấm Khóa/Mở lần nữa sẽ áp dụng lại.
                _restrictions = new(old.Usb || restrictions.Usb, old.Cd || restrictions.Cd,
                    old.Print || restrictions.Print, old.Internet || restrictions.Internet);
                File.WriteAllText(RestrictionsPath(_listPath), JsonSerializer.Serialize(_restrictions));
                throw;
            }
        }
    }

    /// <summary>Mở mọi hạn chế, dùng khi gỡ agent.</summary>
    public static void Release(string listPath)
    {
        SystemRestrictions.Apply(LoadRestrictions(listPath), new());
        File.Delete(RestrictionsPath(listPath));
    }

    public static void Run(AgentCredential credential, string listPath)
    {
        var blocker = new Blocker(listPath);
        using var server = new AgentServer(credential, blocker, IPAddress.Any, Ports.Blocker,
            [Command.GetBlocks, Command.SetBlocks, Command.GetRestrictions, Command.SetRestrictions]);
        server.Start();
        while (true)
        {
            blocker.Enforce();
            Thread.Sleep(2000);
        }
    }

    private static BlockList Load(string path)
    {
        try
        {
            if (!File.Exists(path)) return BlockList.Empty;
            var saved = JsonSerializer.Deserialize<BlockList>(File.ReadAllText(path));
            return saved?.Sites == null || saved.Apps == null ? BlockList.Empty : BlockList.Create(saved.Sites, saved.Apps);
        }
        catch (Exception e) when (e is IOException or JsonException or ArgumentException) { return BlockList.Empty; }
    }

    public BlockList GetBlocks()
    {
        lock (_gate) return _blocks;
    }

    public void SetBlocks(BlockList blocks)
    {
        lock (_gate)
        {
            File.WriteAllText(_listPath, JsonSerializer.Serialize(blocks));
            _blocks = blocks;
            ApplyHosts(blocks.Sites); // Lỗi (VD: phần mềm diệt virus khóa file) được báo về bảng điều khiển.
        }
    }

    private void Enforce()
    {
        lock (_gate)
        {
            // Ghi lại nếu file hosts bị sửa; lỗi tạm thời thì lần sau thử lại.
            try { ApplyHosts(_blocks.Sites); }
            catch (Exception e) when (e is IOException or UnauthorizedAccessException) { }
            KillBlocked(_blocks);
        }
    }

    public static void ApplyHosts(IReadOnlyCollection<string> sites)
    {
        // Latin1 giữ nguyên từng byte của các dòng có sẵn.
        var current = File.Exists(HostsPath) ? File.ReadAllText(HostsPath, Encoding.Latin1) : "";
        var updated = HostsFile.Apply(current, sites);
        if (updated == current) return;
        File.WriteAllText(HostsPath, updated, Encoding.Latin1);
        using var flush = Process.Start(new ProcessStartInfo(Path.Combine(Environment.SystemDirectory, "ipconfig.exe"), "/flushdns")
        {
            CreateNoWindow = true, UseShellExecute = false,
        });
        flush?.WaitForExit(5000);
    }

    private static void KillBlocked(BlockList blocks)
    {
        if (blocks.Apps.Length == 0) return;
        foreach (var process in Process.GetProcesses())
            using (process)
            {
                try { if (blocks.BlocksProcess(process.ProcessName)) process.Kill(); }
                catch (Exception e) when (e is Win32Exception or InvalidOperationException) { } // Đã thoát hoặc được Windows bảo vệ.
            }
    }

    public void SessionChanged(string adminAddress, bool connected) { }
    public void SendInput(IReadOnlyList<InputEvent> events) { }
    public string ReceiveFolder => Path.GetDirectoryName(_listPath)!;
    public void FileReceived(string path) => throw new NotSupportedException();
    public byte[] CaptureScreen(int maxWidth) => throw new NotSupportedException();
    public void Lock() => throw new NotSupportedException();
    public void ShowMessage(string text) => throw new NotSupportedException();
    public void Shutdown(bool restart, int delaySeconds) => throw new NotSupportedException();
    public void CancelShutdown() => throw new NotSupportedException();
}
