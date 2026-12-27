using System.Globalization;
using System.Text.Json;

namespace LanAdmin.Core;

/// <param name="Seconds">Tổng thời gian cửa sổ này ở phía trước trong ngày.</param>
public sealed record ActivityEntry(string App, string Title, int Seconds, DateTime First, DateTime Last);

/// <summary>Nhật ký sử dụng theo ngày: mỗi ngày một file JSON, giữ 30 ngày.</summary>
public sealed class ActivityLog
{
    public const int KeepDays = 30;
    public const int MaxEntries = 3000;
    private const int MaxTitle = 200;
    private const string DayFormat = "yyyy-MM-dd";

    private readonly object _gate = new();
    private readonly string _folder;
    private DateOnly _day;
    private Dictionary<(string, string), ActivityEntry> _entries = [];
    private bool _changed;

    public ActivityLog(string folder) => _folder = folder;

    public static string Format(DateOnly day) => day.ToString(DayFormat, CultureInfo.InvariantCulture);

    public static bool TryParse(string? text, out DateOnly day) =>
        DateOnly.TryParseExact(text, DayFormat, CultureInfo.InvariantCulture, DateTimeStyles.None, out day);

    public void Add(string app, string title, int seconds, DateTime now)
    {
        if (title.Length > MaxTitle) title = title[..MaxTitle];
        lock (_gate)
        {
            var day = DateOnly.FromDateTime(now);
            if (day != _day)
            {
                Save();
                _day = day;
                _entries = Read(day).ToDictionary(e => (e.App, e.Title));
                DeleteOld(day);
            }
            // Trang web đổi tiêu đề liên tục không được làm file phình mãi.
            if (!_entries.ContainsKey((app, title)) && _entries.Count >= MaxEntries) title = "(khác)";
            _entries[(app, title)] = _entries.TryGetValue((app, title), out var old)
                ? old with { Seconds = old.Seconds + seconds, Last = now }
                : new ActivityEntry(app, title, seconds, now, now);
            _changed = true;
        }
    }

    /// <summary>Các mục của một ngày, dùng nhiều nhất trước.</summary>
    public ActivityEntry[] Get(DateOnly day)
    {
        lock (_gate)
        {
            var entries = day == _day ? _entries.Values.AsEnumerable() : Read(day);
            return [.. entries.OrderByDescending(e => e.Seconds)];
        }
    }

    public void Save()
    {
        lock (_gate)
        {
            if (!_changed) return;
            Directory.CreateDirectory(_folder);
            File.WriteAllText(PathFor(_day), JsonSerializer.Serialize(_entries.Values));
            _changed = false;
        }
    }

    private string PathFor(DateOnly day) => Path.Combine(_folder, Format(day) + ".json");

    private ActivityEntry[] Read(DateOnly day)
    {
        try
        {
            return File.Exists(PathFor(day))
                ? JsonSerializer.Deserialize<ActivityEntry[]>(File.ReadAllText(PathFor(day))) ?? []
                : [];
        }
        catch (JsonException) { return []; }
    }

    private void DeleteOld(DateOnly today)
    {
        if (!Directory.Exists(_folder)) return;
        foreach (var file in Directory.GetFiles(_folder, "*.json"))
            if (TryParse(Path.GetFileNameWithoutExtension(file), out var day) && day < today.AddDays(-KeepDays))
                File.Delete(file);
    }
}
