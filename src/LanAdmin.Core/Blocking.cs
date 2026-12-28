using System.Globalization;
using System.Text.RegularExpressions;

namespace LanAdmin.Core;

/// <summary>Danh sách website và ứng dụng bị chặn trên một máy.</summary>
public sealed record BlockList(string[] Sites, string[] Apps)
{
    public const int MaxEntries = 500;
    public static BlockList Empty => new([], []);

    // Tắt một trong các tiến trình này thì Windows hỏng hoặc mất quyền quản lý máy.
    private static readonly HashSet<string> Protected = new(StringComparer.OrdinalIgnoreCase)
    {
        "system.exe", "registry.exe", "smss.exe", "csrss.exe", "wininit.exe", "winlogon.exe", "services.exe",
        "lsass.exe", "svchost.exe", "dwm.exe", "explorer.exe", "fontdrvhost.exe", "LanAdmin.Agent.exe",
    };

    /// <summary>Tiến trình hệ thống, không được tắt từ xa.</summary>
    public static bool IsProtected(string fileName) => Protected.Contains(fileName);

    /// <summary>Chuẩn hóa và kiểm tra. Ném <see cref="ArgumentException"/> nếu có dòng không hợp lệ.</summary>
    public static BlockList Create(IEnumerable<string?> sites, IEnumerable<string?> apps)
    {
        var cleanSites = Clean(sites).Select(NormalizeSite).Distinct().ToArray();
        var cleanApps = Clean(apps).Select(NormalizeApp).Distinct(StringComparer.OrdinalIgnoreCase).ToArray();
        if (cleanSites.Length > MaxEntries || cleanApps.Length > MaxEntries)
            throw new ArgumentException($"Mỗi danh sách tối đa {MaxEntries} dòng.");
        return new BlockList(cleanSites, cleanApps);
    }

    private static IEnumerable<string> Clean(IEnumerable<string?> lines) =>
        lines.Select(l => l?.Trim() ?? "").Where(l => l.Length > 0);

    /// <summary>"https://www.Facebook.com/abc" thành "facebook.com".</summary>
    private static string NormalizeSite(string input)
    {
        var text = input.Contains("://") ? input : "http://" + input;
        if (Uri.TryCreate(text, UriKind.Absolute, out var uri) && uri.HostNameType == UriHostNameType.Dns)
        {
            try
            {
                var host = new IdnMapping().GetAscii(uri.Host.TrimEnd('.')).ToLowerInvariant();
                if (host.StartsWith("www.")) host = host[4..];
                if (host.Length <= 253 && Regex.IsMatch(host, @"\A([a-z0-9_-]{1,63}\.)+[a-z0-9-]{2,63}\z")) return host;
            }
            catch (ArgumentException) { }
        }
        throw new ArgumentException($"Website không hợp lệ: {input}");
    }

    private static string NormalizeApp(string input)
    {
        var name = input.Trim('"');
        // Tên gói Android (vd com.zing.zalo) giữ nguyên, không thêm .exe.
        if (!name.EndsWith(".exe", StringComparison.OrdinalIgnoreCase)
            && Regex.IsMatch(name, @"\A[a-z][a-z0-9_]*(\.[A-Za-z][A-Za-z0-9_]*){2,}\z")) return name;
        if (!name.EndsWith(".exe", StringComparison.OrdinalIgnoreCase)) name += ".exe";
        if (name.Length is <= 4 or > 120 || name.IndexOfAny(['\\', '/', ':', '*', '?', '"', '<', '>', '|']) >= 0 || name.Any(char.IsControl))
            throw new ArgumentException($"Chỉ nhập tên file ứng dụng, ví dụ zalo.exe: {input}");
        if (Protected.Contains(name)) throw new ArgumentException($"Không được chặn tiến trình hệ thống: {name}");
        return name;
    }

    /// <param name="processName">Tên tiến trình, không có đuôi .exe.</param>
    public bool BlocksProcess(string processName) => Apps.Contains(processName + ".exe", StringComparer.OrdinalIgnoreCase);
}

/// <summary>Phần do LanAdmin quản lý trong file hosts; các dòng khác được giữ nguyên.</summary>
public static class HostsFile
{
    private const string Begin = "# >>> LanAdmin";
    private const string End = "# <<< LanAdmin";

    public static string Apply(string content, IReadOnlyCollection<string> sites)
    {
        var lines = content.ReplaceLineEndings("\n").Split('\n').ToList();
        var begin = lines.IndexOf(Begin);
        var end = begin < 0 ? -1 : lines.IndexOf(End, begin);
        if (end >= 0) lines.RemoveRange(begin, end - begin + 1);
        else if (sites.Count == 0) return content; // Không có gì của mình: để nguyên file.
        while (lines.Count > 0 && lines[^1].Length == 0) lines.RemoveAt(lines.Count - 1);

        if (sites.Count > 0)
        {
            lines.Add(Begin);
            foreach (var site in sites)
                foreach (var host in new[] { site, "www." + site })
                {
                    lines.Add($"0.0.0.0 {host}");
                    lines.Add($":: {host}");
                }
            lines.Add(End);
        }
        return string.Concat(lines.Select(l => l + "\r\n"));
    }
}
