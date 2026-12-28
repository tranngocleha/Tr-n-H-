using System.Text.Json;
using System.Text.RegularExpressions;

namespace LanAdmin.Core;

/// <summary>Một dấu hiệu file có thể đang được gửi ra ngoài.</summary>
public sealed record FileAlert(DateTime Time, string Kind, string App, string Detail);

/// <summary>Các ứng dụng chỉ cho chat, không cho chọn hay dán file.</summary>
public sealed record ChatOnly(string[] Apps)
{
    public const int MaxApps = 50;
    public static readonly ChatOnly None = new([]);

    public bool Contains(string app) => Apps.Contains(app, StringComparer.OrdinalIgnoreCase);

    /// <summary>Chuẩn hóa tên tiến trình: bỏ đường dẫn, thêm .exe, bỏ trùng.</summary>
    public static ChatOnly Create(IEnumerable<string> apps)
    {
        var names = new List<string>();
        foreach (var line in apps)
        {
            var name = line.Trim();
            if (name.Length == 0) continue;
            if (!name.EndsWith(".exe", StringComparison.OrdinalIgnoreCase)) name += ".exe";
            if (name.IndexOfAny(['\\', '/', ':', '*', '?', '"', '<', '>', '|']) >= 0 || name.Length > 100)
                throw new ArgumentException($"Tên ứng dụng không hợp lệ: {line}");
            // Chặn hộp chọn file của Explorer sẽ làm hỏng cả máy.
            if (BlockList.IsProtected(name)) throw new ArgumentException($"Không được chặn tiến trình hệ thống: {name}");
            if (!names.Contains(name, StringComparer.OrdinalIgnoreCase)) names.Add(name);
        }
        if (names.Count > MaxApps) throw new ArgumentException($"Tối đa {MaxApps} ứng dụng.");
        return new ChatOnly([.. names]);
    }
}

/// <summary>Quy tắc nhận biết, tách khỏi Windows để kiểm thử được.</summary>
public static partial class FileRules
{
    // Ứng dụng có thể đưa file ra khỏi máy.
    private static readonly HashSet<string> Senders = new(StringComparer.OrdinalIgnoreCase)
    {
        "Zalo.exe", "chrome.exe", "msedge.exe", "firefox.exe", "browser.exe", "brave.exe", "opera.exe", "Telegram.exe",
        "Viber.exe", "Skype.exe", "Teams.exe", "ms-teams.exe", "olk.exe", "OUTLOOK.EXE", "thunderbird.exe",
        "Discord.exe", "Messenger.exe", "WhatsApp.exe",
    };

    [GeneratedRegex(@"^\s*(Save|Lưu)\b", RegexOptions.IgnoreCase)]
    private static partial Regex SaveTitle();

    public static bool CanSend(string app) => Senders.Contains(app);

    /// <summary>Hộp thoại có khung duyệt file và không phải hộp lưu file.</summary>
    public static bool IsPickDialog(string title, bool hasFileView) => hasFileView && !SaveTitle().IsMatch(title);
}

/// <summary>Giữ các cảnh báo gần nhất, lưu vào một file.</summary>
public sealed class AlertLog
{
    public const int Max = 500;

    private readonly object _gate = new();
    private readonly string _path;
    private readonly List<FileAlert> _alerts = [];

    public AlertLog(string path)
    {
        _path = path;
        try
        {
            if (File.Exists(path)) _alerts.AddRange(JsonSerializer.Deserialize<FileAlert[]>(File.ReadAllText(path)) ?? []);
        }
        catch (Exception e) when (e is IOException or JsonException) { } // File hỏng thì ghi lại từ đầu.
    }

    /// <summary>Mốc của cảnh báo mới nhất, 0 nếu chưa có. Dùng để báo cho bảng điều khiển biết có tin mới.</summary>
    public long Latest
    {
        get { lock (_gate) return _alerts.Count == 0 ? 0 : _alerts[^1].Time.Ticks; }
    }

    public void Add(FileAlert alert)
    {
        lock (_gate)
        {
            _alerts.Add(alert);
            if (_alerts.Count > Max) _alerts.RemoveRange(0, _alerts.Count - Max);
            Directory.CreateDirectory(Path.GetDirectoryName(_path)!);
            File.WriteAllText(_path, JsonSerializer.Serialize(_alerts));
        }
    }

    public FileAlert[] All()
    {
        lock (_gate) return [.. _alerts];
    }
}
