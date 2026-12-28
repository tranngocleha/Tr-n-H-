using System.Text;
using System.Text.RegularExpressions;

namespace LanAdmin.Core;

/// <summary>Số giây của một máy (trong một ngày hoặc cả khoảng), chia theo trang.</summary>
public sealed record WebUsage(int Facebook, int YouTube, int TikTok, int Zalo, int OtherWeb, int Total)
{
    public static readonly WebUsage None = new(0, 0, 0, 0, 0, 0);

    public static WebUsage operator +(WebUsage a, WebUsage b) => new(a.Facebook + b.Facebook, a.YouTube + b.YouTube,
        a.TikTok + b.TikTok, a.Zalo + b.Zalo, a.OtherWeb + b.OtherWeb, a.Total + b.Total);
}

/// <summary>Phân loại nhật ký cửa sổ: trang nào được xem trong trình duyệt, bao lâu.</summary>
public static partial class WebReport
{
    private static readonly HashSet<string> Browsers = new(StringComparer.OrdinalIgnoreCase)
        { "com.android.chrome", "com.sec.android.app.sbrowser", "org.mozilla.firefox", "com.coccoc.trinhduyet", "chrome.exe", "msedge.exe", "firefox.exe", "browser.exe" /* Cốc Cốc */, "brave.exe", "opera.exe" };

    // Tên trang phải đứng thành một đoạn riêng trong tiêu đề, không phải chữ nằm giữa câu.
    [GeneratedRegex(@"(?:^|[-|–—)•]\s*)(Facebook|Messenger|YouTube|TikTok|Zalo(?: Web)?)(?=\s*$|\s+[-|–—]\s|\s+and \d|\s+và \d)", RegexOptions.IgnoreCase)]
    private static partial Regex Site();

    // Trang tìm kiếm chữ "facebook" không phải là đang vào Facebook.
    [GeneratedRegex(@"Google Search|Tìm trên Google|Tìm kiếm trên Google|Search - |Bing")]
    private static partial Regex SearchPage();

    // Ứng dụng trên tablet Android được nhận theo tên gói.
    private static readonly Dictionary<string, string> Apps = new(StringComparer.OrdinalIgnoreCase)
    {
        ["com.facebook.katana"] = "Facebook", ["com.facebook.lite"] = "Facebook", ["com.facebook.orca"] = "Facebook",
        ["com.google.android.youtube"] = "YouTube", ["com.zhiliaoapp.musically"] = "TikTok",
        ["com.ss.android.ugc.trill"] = "TikTok", ["com.zing.zalo"] = "Zalo", ["Zalo.exe"] = "Zalo",
    };

    /// <summary>"Facebook", "YouTube", "TikTok", "Zalo" hoặc null.</summary>
    public static string? Classify(string app, string title)
    {
        if (Apps.TryGetValue(app, out var site)) return site;
        if (!Browsers.Contains(app) || SearchPage().IsMatch(title)) return null;
        var match = Site().Match(title);
        if (!match.Success) return null;
        var name = match.Groups[1].Value.ToLowerInvariant();
        return name switch
        {
            "facebook" or "messenger" => "Facebook",
            "youtube" => "YouTube",
            "tiktok" => "TikTok",
            _ => "Zalo",
        };
    }

    public static WebUsage Summarize(IEnumerable<ActivityEntry> entries)
    {
        var usage = WebUsage.None;
        foreach (var e in entries)
        {
            var site = Classify(e.App, e.Title);
            usage += new WebUsage(
                site == "Facebook" ? e.Seconds : 0,
                site == "YouTube" ? e.Seconds : 0,
                site == "TikTok" ? e.Seconds : 0,
                site == "Zalo" ? e.Seconds : 0,
                site == null && Browsers.Contains(e.App) ? e.Seconds : 0,
                e.Seconds);
        }
        return usage;
    }

    /// <summary>Bảng CSV để mở bằng Excel. Thời gian tính bằng phút.</summary>
    public static string Csv(IEnumerable<(string Machine, string Day, WebUsage Usage)> rows, string separator)
    {
        var text = new StringBuilder();
        void Line(params string[] cells) => text.Append(string.Join(separator, cells.Select(c => Cell(c, separator)))).Append("\r\n");
        static string Minutes(int seconds) => ((seconds + 30) / 60).ToString();
        Line("Máy", "Ngày", "Facebook (phút)", "YouTube (phút)", "TikTok (phút)", "Zalo (phút)", "Web khác (phút)", "Tổng dùng máy (phút)");
        foreach (var (machine, day, u) in rows)
            Line(machine, day, Minutes(u.Facebook), Minutes(u.YouTube), Minutes(u.TikTok), Minutes(u.Zalo), Minutes(u.OtherWeb), Minutes(u.Total));
        return text.ToString();
    }

    private static string Cell(string value, string separator)
    {
        // Tên máy lấy từ mạng: không để Excel hiểu thành công thức.
        if (value.Length > 0 && "=+-@\t\r".Contains(value[0])) value = "'" + value;
        return value.Contains(separator) || value.Contains('"') || value.Contains('\n') || value.Contains('\r')
            ? $"\"{value.Replace("\"", "\"\"")}\""
            : value;
    }
}
