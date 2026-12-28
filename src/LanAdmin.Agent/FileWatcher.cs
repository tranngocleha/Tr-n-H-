using System.Diagnostics;
using System.Runtime.InteropServices;
using System.Text;
using System.Text.Json;
using LanAdmin.Core;

namespace LanAdmin.Agent;

/// <summary>
/// Cảnh báo khi có dấu hiệu gửi file ra ngoài: mở hộp chọn file trong ứng dụng chat/trình duyệt, chép file ra USB.
/// Với ứng dụng "chỉ chat": đóng hộp chọn file và xóa file khỏi bộ nhớ tạm. Không bắt được kéo thả file.
/// </summary>
internal sealed class FileWatcher : IDisposable
{
    private const int WmClose = 0x0010;

    [DllImport("user32.dll")] private static extern IntPtr GetForegroundWindow();
    [DllImport("user32.dll", CharSet = CharSet.Unicode)] private static extern int GetClassName(IntPtr window, StringBuilder name, int count);
    [DllImport("user32.dll", CharSet = CharSet.Unicode)] private static extern int GetWindowText(IntPtr window, StringBuilder text, int count);
    [DllImport("user32.dll")] private static extern uint GetWindowThreadProcessId(IntPtr window, out uint processId);
    [DllImport("user32.dll")] private static extern bool PostMessage(IntPtr window, int message, IntPtr wParam, IntPtr lParam);
    private delegate bool ChildCallback(IntPtr window, IntPtr parameter);
    [DllImport("user32.dll")] private static extern bool EnumChildWindows(IntPtr parent, ChildCallback callback, IntPtr parameter);

    private static readonly string Folder = Path.Combine(
        Environment.GetFolderPath(Environment.SpecialFolder.LocalApplicationData), "LanAdmin");
    private static readonly string ChatOnlyPath = Path.Combine(Folder, "chatonly.json");

    private readonly System.Windows.Forms.Timer _timer = new() { Interval = 400 };
    private readonly Dictionary<string, FileSystemWatcher> _drives = [];
    private readonly Dictionary<string, DateTime> _copied = [];
    private readonly object _copyGate = new();
    private readonly Action<string> _notify;
    private ChatOnly _chatOnly = Load();
    private IntPtr _seen;
    private int _ticks;

    public AlertLog Alerts { get; } = new(Path.Combine(Folder, "alerts.json"));

    public FileWatcher(Action<string> notify)
    {
        _notify = notify;
        _timer.Tick += (_, _) => Check();
        _timer.Start();
    }

    public ChatOnly ChatOnly
    {
        get => _chatOnly;
        set
        {
            Directory.CreateDirectory(Folder);
            File.WriteAllText(ChatOnlyPath, JsonSerializer.Serialize(value));
            _chatOnly = value;
        }
    }

    private static ChatOnly Load()
    {
        try
        {
            if (!File.Exists(ChatOnlyPath)) return ChatOnly.None;
            var saved = JsonSerializer.Deserialize<ChatOnly>(File.ReadAllText(ChatOnlyPath));
            return saved?.Apps == null ? ChatOnly.None : ChatOnly.Create(saved.Apps);
        }
        catch (Exception e) when (e is IOException or JsonException or ArgumentException) { return ChatOnly.None; }
    }

    private void Check()
    {
        try
        {
            if (_ticks++ % 5 == 0) WatchDrives(); // Mỗi 2 giây.
            var window = GetForegroundWindow();
            if (window == IntPtr.Zero) return;
            var app = AppOf(window);
            if (app == null) return;
            var blocked = _chatOnly.Contains(app);

            if (blocked && Clipboard.ContainsFileDropList())
            {
                Clipboard.Clear();
                Add("Đã chặn dán file", app, "Xóa file khỏi bộ nhớ tạm");
                _notify("Ứng dụng này chỉ được chat, không được gửi file.");
            }

            if ((!blocked && !FileRules.CanSend(app)) || !IsPickDialog(window, out var title)) return;
            if (blocked) PostMessage(window, WmClose, IntPtr.Zero, IntPtr.Zero);
            if (window == _seen) return; // Một hộp thoại chỉ báo một lần.
            _seen = window;
            Add(blocked ? "Đã chặn chọn file" : "Mở hộp chọn file", app, title);
            if (blocked) _notify("Ứng dụng này chỉ được chat, không được gửi file.");
        }
        // Bộ nhớ tạm có thể đang bị ứng dụng khác giữ; lần sau thử lại.
        catch (Exception e) when (e is IOException or UnauthorizedAccessException or ExternalException) { }
    }

    private static string? AppOf(IntPtr window)
    {
        GetWindowThreadProcessId(window, out var id);
        try
        {
            using var process = Process.GetProcessById((int)id);
            return process.ProcessName + ".exe";
        }
        catch (Exception e) when (e is ArgumentException or InvalidOperationException) { return null; }
    }

    private static bool IsPickDialog(IntPtr window, out string title)
    {
        title = "";
        if (ClassOf(window) != "#32770") return false;
        var text = new StringBuilder(256);
        GetWindowText(window, text, text.Capacity);
        title = text.ToString();
        var hasFileView = false;
        EnumChildWindows(window, (child, _) =>
        {
            if (ClassOf(child) is "DUIViewWndClassName" or "SHELLDLL_DefView") hasFileView = true;
            return !hasFileView;
        }, IntPtr.Zero);
        return FileRules.IsPickDialog(title, hasFileView);
    }

    private static string ClassOf(IntPtr window)
    {
        var name = new StringBuilder(64);
        GetClassName(window, name, name.Capacity);
        return name.ToString();
    }

    /// <summary>Theo dõi file mới xuất hiện trên các ổ di động.</summary>
    private void WatchDrives()
    {
        var present = DriveInfo.GetDrives().Where(d => d.DriveType == DriveType.Removable && d.IsReady)
            .Select(d => d.Name).ToHashSet();
        foreach (var (name, watcher) in _drives.Where(d => !present.Contains(d.Key)).ToList())
        {
            watcher.Dispose();
            _drives.Remove(name);
        }
        foreach (var name in present.Where(n => !_drives.ContainsKey(n)))
        {
            var watcher = new FileSystemWatcher(name) { IncludeSubdirectories = true, NotifyFilter = NotifyFilters.FileName };
            watcher.Created += (_, e) => Copied(e.FullPath);
            watcher.EnableRaisingEvents = true;
            _drives[name] = watcher;
        }
    }

    private void Copied(string path)
    {
        lock (_copyGate)
        {
            var now = DateTime.Now;
            // Chép cả thư mục lớn không được làm đầy danh sách: mỗi phút tối đa 20 file.
            foreach (var old in _copied.Where(c => now - c.Value > TimeSpan.FromMinutes(1)).Select(c => c.Key).ToList())
                _copied.Remove(old);
            if (_copied.Count >= 20 || !_copied.TryAdd(path, now)) return;
            try { Add("Chép file ra USB", "", path); }
            catch (Exception e) when (e is IOException or UnauthorizedAccessException) { }
        }
    }

    private void Add(string kind, string app, string detail) => Alerts.Add(new FileAlert(DateTime.Now, kind, app, detail));

    public void Dispose()
    {
        _timer.Dispose();
        foreach (var watcher in _drives.Values) watcher.Dispose();
    }
}
