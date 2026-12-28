using LanAdmin.Core;

namespace LanAdmin.Console;

/// <summary>Biểu đồ báo cáo: thanh ngang chia theo trang cho từng máy; bấm một máy để xem cột theo ngày.</summary>
internal sealed class ReportChart : Panel
{
    private static readonly (string Name, Color Color, Func<WebUsage, int> Seconds)[] Series =
    [
        ("Facebook", Color.FromArgb(37, 99, 235), u => u.Facebook),
        ("YouTube", Color.FromArgb(220, 38, 38), u => u.YouTube),
        ("TikTok", Color.FromArgb(15, 23, 42), u => u.TikTok),
        ("Zalo", Color.FromArgb(14, 165, 233), u => u.Zalo),
        ("Web khác", Color.FromArgb(245, 158, 11), u => u.OtherWeb),
        ("Ứng dụng khác", Color.FromArgb(203, 213, 225), u => Math.Max(0, u.Total - u.Facebook - u.YouTube - u.TikTok - u.Zalo - u.OtherWeb)),
    ];

    private List<(string Machine, DateOnly Day, WebUsage Usage)> _data = [];
    private readonly List<(RectangleF Area, string Machine)> _hits = [];
    private readonly ToolTip _tip = new();
    private readonly List<(RectangleF Area, string Text)> _tips = [];
    private string? _selected;
    private string _shownTip = "";

    public ReportChart()
    {
        AutoScroll = true;
        DoubleBuffered = true;
        ResizeRedraw = true;
        BackColor = Theme.Surface;
    }

    public void Show(List<(string Machine, DateOnly Day, WebUsage Usage)> data)
    {
        _data = data;
        if (_selected != null && data.All(d => d.Machine != _selected)) _selected = null;
        Invalidate();
    }

    private static string Time(int seconds) =>
        seconds >= 3600 ? $"{seconds / 3600}g {seconds % 3600 / 60}p" : $"{seconds / 60}p";

    private static string Describe(string title, WebUsage usage) =>
        title + "\n" + string.Join("\n", Series.Where(s => s.Seconds(usage) > 0).Select(s => $"{s.Name}: {Time(s.Seconds(usage))}"));

    protected override void OnPaint(PaintEventArgs e)
    {
        base.OnPaint(e);
        var g = e.Graphics;
        var s = DeviceDpi / 96f;
        g.TranslateTransform(0, AutoScrollPosition.Y);
        using var font = Theme.Font(9F);
        using var heading = Theme.Font(10.5F, bold: true);
        _hits.Clear();
        _tips.Clear();

        var x = 16 * s;
        foreach (var (name, color, _) in Series)
        {
            Theme.Fill(g, new RectangleF(x, 12 * s, 12 * s, 12 * s), 3 * s, color);
            Draw(g, name, font, x + 16 * s, 10 * s, Theme.Muted);
            x += 30 * s + TextRenderer.MeasureText(name, font).Width;
        }
        if (_data.Count == 0)
        {
            Draw(g, "Tick máy, chọn ngày rồi bấm Lập báo cáo.", font, 16 * s, 44 * s, Theme.Muted);
            return;
        }

        var machines = _data.GroupBy(d => d.Machine)
            .Select(m => (Name: m.Key, Usage: m.Aggregate(WebUsage.None, (sum, d) => sum + d.Usage)))
            .OrderByDescending(m => m.Usage.Total).ToList();
        var max = Math.Max(1, machines.Max(m => m.Usage.Total));
        var left = 170 * s;
        var width = Math.Max(100 * s, ClientSize.Width - left - 90 * s);
        var y = 42 * s;
        foreach (var (name, usage) in machines)
        {
            var row = new RectangleF(0, y, ClientSize.Width, 30 * s);
            if (name == _selected) Theme.Fill(g, row, 6 * s, Theme.AccentSoft);
            TextRenderer.DrawText(g, name, font, new Rectangle((int)(16 * s), (int)(y + 6 * s + g.Transform.OffsetY), (int)(left - 24 * s), (int)(20 * s)),
                Theme.Text, TextFormatFlags.EndEllipsis | TextFormatFlags.NoPrefix);
            var at = left;
            foreach (var (_, color, seconds) in Series)
            {
                var part = width * seconds(usage) / max;
                if (part <= 0) continue;
                using var brush = new SolidBrush(color);
                g.FillRectangle(brush, at, y + 6 * s, part, 18 * s);
                at += part;
            }
            Draw(g, Time(usage.Total), font, at + 6 * s, y + 6 * s, Theme.Muted);
            _hits.Add((row, name));
            _tips.Add((row, Describe(name, usage)));
            y += 34 * s;
        }

        // Cột theo ngày của máy đang chọn (mặc định máy đầu).
        var chosen = _selected ?? machines[0].Name;
        var days = _data.Where(d => d.Machine == chosen).OrderBy(d => d.Day).ToList();
        y += 16 * s;
        Draw(g, $"Theo ngày: {chosen}  (bấm vào một máy ở trên để đổi)", heading, 16 * s, y, Theme.Text);
        y += 30 * s;
        var height = 180 * s;
        var top = Math.Max(1, days.Max(d => d.Usage.Total));
        var slot = Math.Min(70 * s, (ClientSize.Width - 70 * s) / Math.Max(1, days.Count));
        var bar = Math.Max(3 * s, slot * 0.65f);
        Draw(g, Time(top), font, 12 * s, y, Theme.Muted);
        for (var i = 0; i < days.Count; i++)
        {
            var (_, day, usage) = days[i];
            var bx = 60 * s + i * slot;
            var bottom = y + height;
            foreach (var (_, color, seconds) in Series)
            {
                var part = height * seconds(usage) / top;
                if (part <= 0) continue;
                using var brush = new SolidBrush(color);
                g.FillRectangle(brush, bx, bottom - part, bar, part);
                bottom -= part;
            }
            if (slot >= 34 * s || i % 3 == 0) Draw(g, day.ToString("dd/MM"), font, bx - 2 * s, y + height + 4 * s, Theme.Muted);
            _tips.Add((new RectangleF(bx, y, slot, height), Describe($"{chosen} - {day:dd/MM/yyyy}", usage)));
        }
        AutoScrollMinSize = new Size(0, (int)(y + height + 30 * s));
    }

    // TextRenderer vẽ bằng GDI nên không tự theo phép dịch của Graphics: cộng độ cuộn vào tọa độ.
    private static void Draw(Graphics g, string text, Font font, float x, float y, Color color) =>
        TextRenderer.DrawText(g, text, font, new Point((int)x, (int)(y + g.Transform.OffsetY)), color, TextFormatFlags.NoPrefix);

    private PointF ToContent(Point p) => new(p.X, p.Y - AutoScrollPosition.Y);

    protected override void OnMouseDown(MouseEventArgs e)
    {
        base.OnMouseDown(e);
        var point = ToContent(e.Location);
        foreach (var (area, machine) in _hits)
            if (area.Contains(point)) { _selected = machine; Invalidate(); return; }
    }

    protected override void OnMouseMove(MouseEventArgs e)
    {
        base.OnMouseMove(e);
        var point = ToContent(e.Location);
        var text = _tips.FirstOrDefault(t => t.Area.Contains(point)).Text ?? "";
        if (text == _shownTip) return;
        _shownTip = text;
        _tip.SetToolTip(this, text);
    }

    protected override void OnScroll(ScrollEventArgs se)
    {
        base.OnScroll(se);
        Invalidate();
    }

    protected override void Dispose(bool disposing)
    {
        if (disposing) _tip.Dispose();
        base.Dispose(disposing);
    }
}
