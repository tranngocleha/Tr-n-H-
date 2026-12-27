using System.Text.Json;
using LanAdmin.Core;

namespace LanAdmin.Console;

/// <summary>Thống kê một ngày: máy đã dùng ứng dụng, cửa sổ, trang web nào và bao lâu.</summary>
internal sealed class StatsPage : Panel
{
    private const int TopApps = 6;

    private readonly Func<DiscoveredAgent> _machine;
    private readonly Func<DiscoveredAgent, DateOnly, Task<ActivityEntry[]>> _load;
    private readonly DateTimePicker _day = new() { Format = DateTimePickerFormat.Custom, CustomFormat = "dd/MM/yyyy", Width = 130 };
    private readonly Label _title = new() { AutoSize = true, Text = "Chọn một máy ở danh sách bên trái" };
    private readonly Label _total = Value();
    private readonly Label _count = Value();
    private readonly Label _top = Value();
    private readonly Card _chart = new() { Dock = DockStyle.Fill };
    private readonly ListView _details = new()
    {
        Dock = DockStyle.Fill, View = View.Details, FullRowSelect = true, BorderStyle = BorderStyle.None,
        HeaderStyle = ColumnHeaderStyle.Nonclickable, ShowItemToolTips = true,
    };
    private (string App, int Seconds)[] _apps = [];
    private int _request;

    public StatsPage(Func<DiscoveredAgent> machine, Func<DiscoveredAgent, DateOnly, Task<ActivityEntry[]>> load)
    {
        (_machine, _load) = (machine, load);
        BackColor = Theme.Window;
        _title.Font = Theme.Font(13F, bold: true);
        _title.Anchor = AnchorStyles.Left;
        _day.Anchor = AnchorStyles.Right;
        _day.MaxDate = DateTime.Today;
        _day.MinDate = DateTime.Today.AddDays(-ActivityLog.KeepDays);
        _day.ValueChanged += async (_, _) => await ReloadAsync();
        var reload = new FlatButton { Text = "Tải lại", Size = new Size(96, 32), Kind = Theme.Kind.Primary, Anchor = AnchorStyles.Right };
        reload.Click += async (_, _) => await ReloadAsync();

        var header = new TableLayoutPanel { Dock = DockStyle.Top, Height = 48, ColumnCount = 3 };
        header.ColumnStyles.Add(new ColumnStyle(SizeType.Percent, 100));
        header.ColumnStyles.Add(new ColumnStyle(SizeType.AutoSize));
        header.ColumnStyles.Add(new ColumnStyle(SizeType.AutoSize));
        header.Controls.Add(_title, 0, 0);
        header.Controls.Add(_day, 1, 0);
        header.Controls.Add(reload, 2, 0);

        var summary = Columns(96, 30, 25, 45);
        summary.Controls.Add(Summary("Thời gian sử dụng", _total), 0, 0);
        summary.Controls.Add(Summary("Số ứng dụng", _count), 1, 0);
        summary.Controls.Add(Summary("Dùng nhiều nhất", _top), 2, 0);

        _chart.Paint += PaintChart;
        _details.Columns.Add("Thời gian", 90);
        _details.Columns.Add("Ứng dụng", 120);
        _details.Columns.Add("Cửa sổ / trang web", 300);
        _details.Columns.Add("Lần cuối", 70);
        var detailsCard = new Card { Dock = DockStyle.Fill };
        detailsCard.Controls.Add(_details);
        detailsCard.Controls.Add(Heading("Chi tiết cửa sổ và trang web"));

        var body = Columns(0, 34, 66);
        body.Dock = DockStyle.Fill;
        body.Controls.Add(_chart, 0, 0);
        body.Controls.Add(detailsCard, 1, 0);

        Controls.Add(body);
        Controls.Add(summary);
        Controls.Add(header);
    }

    public async Task ReloadAsync()
    {
        var request = ++_request;
        try
        {
            var machine = _machine();
            var day = DateOnly.FromDateTime(_day.Value);
            _title.Text = $"{machine.Name}: đang tải...";
            var entries = await _load(machine, day);
            if (request != _request) return; // Đã chọn máy hoặc ngày khác.
            Show(entries);
            _title.Text = entries.Length == 0 ? $"{machine.Name}: không có dữ liệu ngày này" : machine.Name;
        }
        catch (Exception e)
        {
            if (request != _request) return;
            Show([]);
            _title.Text = e.Message;
        }
    }

    private void Show(ActivityEntry[] entries)
    {
        _apps = [.. entries.GroupBy(e => e.App).Select(g => (App: g.Key, Seconds: g.Sum(e => e.Seconds))).OrderByDescending(a => a.Seconds)];
        _total.Text = entries.Length == 0 ? "-" : Duration(entries.Sum(e => e.Seconds));
        _count.Text = entries.Length == 0 ? "-" : _apps.Length.ToString();
        _top.Text = entries.Length == 0 ? "-" : _apps[0].App;
        _details.BeginUpdate();
        _details.Items.Clear();
        _details.Items.AddRange([.. entries.Select(e => new ListViewItem([Duration(e.Seconds), e.App, e.Title, e.Last.ToString("HH:mm")]) { ToolTipText = e.Title })]);
        _details.EndUpdate();
        FitColumns();
        _chart.Invalidate();
    }

    private void FitColumns()
    {
        var s = DeviceDpi / 96f;
        _details.Columns[0].Width = (int)(90 * s);
        _details.Columns[1].Width = (int)(120 * s);
        _details.Columns[3].Width = (int)(70 * s);
        _details.Columns[2].Width = Math.Max((int)(160 * s), _details.ClientSize.Width - (int)(284 * s));
    }

    protected override void OnLayout(LayoutEventArgs e)
    {
        base.OnLayout(e);
        if (_details.Columns.Count == 4) FitColumns();
    }

    /// <summary>Thanh ngang: các ứng dụng dùng lâu nhất.</summary>
    private void PaintChart(object? sender, PaintEventArgs e)
    {
        var g = e.Graphics;
        var s = DeviceDpi / 96f;
        using var heading = Theme.Font(10.5F, bold: true);
        using var font = Theme.Font(9F);
        TextRenderer.DrawText(g, "Ứng dụng dùng nhiều", heading, new Point((int)(14 * s), (int)(14 * s)), Theme.Text);
        if (_apps.Length == 0) return;
        var width = _chart.Width - 32 * s;
        var y = 50 * s;
        foreach (var (app, seconds) in _apps.Take(TopApps))
        {
            var time = Duration(seconds);
            var timeWidth = TextRenderer.MeasureText(time, font).Width;
            TextRenderer.DrawText(g, app, font, new Rectangle((int)(14 * s), (int)y, (int)width - timeWidth, (int)(18 * s)), Theme.Text,
                TextFormatFlags.Left | TextFormatFlags.EndEllipsis | TextFormatFlags.NoPrefix);
            TextRenderer.DrawText(g, time, font, new Point((int)(18 * s + width) - timeWidth, (int)y), Theme.Muted);
            var bar = new RectangleF(16 * s, y + 22 * s, width, 8 * s);
            Theme.Fill(g, bar, 4 * s, Theme.AccentSoft);
            bar.Width = Math.Max(8 * s, width * seconds / _apps[0].Seconds);
            Theme.Fill(g, bar, 4 * s, Theme.Accent);
            y += 46 * s;
        }
    }

    private static string Duration(int seconds) => seconds switch
    {
        >= 3600 => $"{seconds / 3600} giờ {seconds % 3600 / 60} phút",
        >= 60 => $"{seconds / 60} phút",
        _ => $"{seconds} giây",
    };

    private static Label Value() => new() { Dock = DockStyle.Fill, Text = "-", Font = Theme.Font(16F, bold: true), AutoEllipsis = true, BackColor = Theme.Surface };

    private static Label Heading(string text) => new() { Dock = DockStyle.Top, Height = 32, Text = text, Font = Theme.Font(10.5F, bold: true), BackColor = Theme.Surface };

    private static Card Summary(string caption, Label value)
    {
        var card = new Card { Dock = DockStyle.Fill };
        card.Controls.Add(value);
        card.Controls.Add(new Label { Dock = DockStyle.Top, Height = 22, Text = caption, ForeColor = Theme.Muted, BackColor = Theme.Surface });
        return card;
    }

    private static TableLayoutPanel Columns(int height, params int[] percents)
    {
        var table = new TableLayoutPanel { Dock = DockStyle.Top, Height = height, ColumnCount = percents.Length, RowCount = 1 };
        foreach (var percent in percents) table.ColumnStyles.Add(new ColumnStyle(SizeType.Percent, percent));
        table.RowStyles.Add(new RowStyle(SizeType.Percent, 100));
        return table;
    }
}
