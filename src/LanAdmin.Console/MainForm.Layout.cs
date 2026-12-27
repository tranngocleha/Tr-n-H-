using System.Text.Json;
using LanAdmin.Core;

namespace LanAdmin.Console;

/// <summary>Bố cục: điều hướng | danh sách máy | trang đang mở.</summary>
internal sealed partial class MainForm
{
    private readonly FlatButton _monitorNav = Nav("Giám sát", Symbol.Monitor);
    private readonly FlatButton _statsNav = Nav("Thống kê", Symbol.Chart);
    private Panel _monitorPage = null!;
    private StatsPage _statsPage = null!;

    public MainForm(string password)
    {
        _password = password;
        SuspendLayout();
        Text = "LanAdmin - Bảng điều khiển";
        Font = Theme.Font();
        AutoScaleDimensions = new SizeF(96, 96);
        AutoScaleMode = AutoScaleMode.Dpi;
        ClientSize = new Size(1320, 780);
        MinimumSize = new Size(1100, 680);
        StartPosition = FormStartPosition.CenterScreen;
        BackColor = Theme.Window;
        ForeColor = Theme.Text;

        _monitorPage = BuildMonitorPage();
        _statsPage = new StatsPage(() => Selected()[0], LoadActivityAsync) { Dock = DockStyle.Fill, Visible = false };
        var content = new Panel { Dock = DockStyle.Fill, Padding = new Padding(6, 10, 12, 0) };
        content.Controls.Add(_monitorPage);
        content.Controls.Add(_statsPage);
        content.Controls.Add(_status);

        // Điều khiển thêm sau được neo trước.
        Controls.Add(content);
        Controls.Add(BuildMachines());
        Controls.Add(BuildNav());
        ResumeLayout(false);

        _screen.Paint += PaintPlaceholder;
        _screen.Resize += (_, _) => _screen.Invalidate();
        _remote = new RemoteControl(this, _screen, () => _viewer, message => _status.Text = message);
        _control.CheckedChanged += (_, _) => SetControl(_control.Checked);
        _refresh.Tick += async (_, _) => await RefreshScreenAsync();
        _autoScan.Tick += async (_, _) => await ScanAsync(report: false);
        Shown += async (_, _) => { _autoScan.Start(); await ScanAsync(report: false); };
        ShowPage(stats: false);
    }

    private static FlatButton Nav(string text, Symbol icon) =>
        new() { Text = text, Glyph = icon, Look = ButtonLook.Nav, Size = new Size(172, 42), Margin = new Padding(0, 0, 0, 6) };

    private Control BuildNav()
    {
        var nav = new Panel { Dock = DockStyle.Left, Width = 196, BackColor = Theme.Nav, Padding = new Padding(12, 0, 12, 12) };
        var items = new FlowLayoutPanel { Dock = DockStyle.Fill, FlowDirection = FlowDirection.TopDown, WrapContents = false };
        _monitorNav.Click += (_, _) => ShowPage(stats: false);
        _statsNav.Click += (_, _) => ShowPage(stats: true);
        items.Controls.Add(_monitorNav);
        items.Controls.Add(_statsNav);
        var password = Nav("Đổi mật khẩu", Symbol.Key);
        password.Dock = DockStyle.Bottom;
        password.Click += async (_, _) => await ChangePasswordAsync();
        var brand = new Label { Dock = DockStyle.Top, Height = 72, Text = "LanAdmin", ForeColor = Color.White, Font = Theme.Font(17F, bold: true), TextAlign = ContentAlignment.MiddleCenter };
        nav.Controls.Add(items);
        nav.Controls.Add(password);
        nav.Controls.Add(brand);
        return nav;
    }

    private Control BuildMachines()
    {
        var host = new Panel { Dock = DockStyle.Left, Width = 292, Padding = new Padding(12, 10, 6, 12) };
        var card = new Card { Dock = DockStyle.Fill };

        var top = new TableLayoutPanel { Dock = DockStyle.Top, Height = 82, ColumnCount = 2, RowCount = 2, BackColor = Theme.Surface };
        top.ColumnStyles.Add(new ColumnStyle(SizeType.Percent, 100));
        top.ColumnStyles.Add(new ColumnStyle(SizeType.Absolute, 42));
        top.RowStyles.Add(new RowStyle(SizeType.Percent, 50));
        top.RowStyles.Add(new RowStyle(SizeType.Percent, 50));
        var scan = IconButton(Symbol.Search, "Tìm máy trong mạng");
        var add = IconButton(Symbol.Plus, "Thêm máy theo địa chỉ IP");
        Run(scan, () => ScanAsync(report: true));
        Run(add, () => { AddManual(_address.Text.Trim()); return Task.CompletedTask; });
        _address.Margin = new Padding(0, 8, 6, 0);
        top.Controls.Add(_machinesTitle, 0, 0);
        top.Controls.Add(scan, 1, 0);
        top.Controls.Add(_address, 0, 1);
        top.Controls.Add(add, 1, 1);

        _machines.SelectedIndexChanged += async (_, _) =>
        {
            ShowCount();
            if (_statsPage.Visible && _machines.SelectedItems.Count > 0) await _statsPage.ReloadAsync();
        };
        _machines.DoubleClick += async (_, _) =>
        {
            try
            {
                ShowPage(stats: false);
                await ViewAsync();
            }
            catch (Exception e) { _status.Text = e.Message; }
        };

        var hint = new Label { Dock = DockStyle.Bottom, Height = 36, ForeColor = Theme.Muted, BackColor = Theme.Surface, Font = Theme.Font(8.5F), Text = "Ctrl + bấm: chọn nhiều máy\nBấm đúp: xem màn hình" };
        card.Controls.Add(_machines);
        card.Controls.Add(top);
        card.Controls.Add(hint);
        host.Controls.Add(card);
        ShowCount();
        return host;
    }

    private Panel BuildMonitorPage()
    {
        var page = new Panel { Dock = DockStyle.Fill };
        var bar = new Card { Dock = DockStyle.Top, Padding = new Padding(8) };
        var tiles = new FlowLayoutPanel { Dock = DockStyle.Fill, BackColor = Theme.Surface };

        Tile(tiles, "Xem màn hình", Symbol.View, ViewAsync, Theme.Kind.Primary);
        Tile(tiles, "Nhiều máy", Symbol.Grid, () => { ShowWall(); return Task.CompletedTask; });
        Style(_control);
        tiles.Controls.Add(_control);
        Tile(tiles, "Dừng xem", Symbol.Stop, () => { StopViewing(); return Task.CompletedTask; });
        Tile(tiles, "Tin nhắn", Symbol.Message, MessageAsync);
        Tile(tiles, "Gửi file", Symbol.File, SendFilesAsync);
        Tile(tiles, "Chặn web/app", Symbol.Shield, BlockAsync);
        Tile(tiles, "Khóa máy", Symbol.Lock, () => SendAsync(Command.Lock));
        Tile(tiles, "TT tablet", Symbol.Info, InfoAsync);
        Tile(tiles, "Khởi động lại", Symbol.Restart, RestartAsync, Theme.Kind.Danger);
        Tile(tiles, "Tắt máy", Symbol.Power, () => ConfirmAndSendAsync(Command.Shutdown, "Tắt"), Theme.Kind.Danger);
        Tile(tiles, "Hủy tắt", Symbol.Cancel, () => SendAsync(Command.CancelShutdown));
        bar.Controls.Add(tiles);
        // Cửa sổ hẹp thì nút xuống hàng; khung cao theo số hàng.
        void Fit() => bar.Height = tiles.GetPreferredSize(new Size(bar.ClientSize.Width - bar.Padding.Horizontal, 0)).Height + bar.Padding.Vertical;
        bar.SizeChanged += (_, _) => Fit();
        bar.Layout += (_, _) => Fit();

        var view = new Card { Dock = DockStyle.Fill, Fill = Theme.Screen };
        view.Controls.Add(_screen);
        var gap = new Panel { Dock = DockStyle.Top, Height = 10 };
        page.Controls.Add(view);
        page.Controls.Add(gap);
        page.Controls.Add(bar);
        return page;
    }

    private static void Style(FlatButton tile)
    {
        tile.Size = new Size(102, 66);
        tile.Margin = new Padding(3);
        tile.Font = Theme.Font(8.5F);
    }

    private void Tile(Control parent, string text, Symbol icon, Func<Task> action, Theme.Kind kind = Theme.Kind.Normal)
    {
        var tile = new FlatButton { Text = text, Glyph = icon, Look = ButtonLook.Tile, Kind = kind };
        Style(tile);
        Run(tile, action);
        parent.Controls.Add(tile);
    }

    private readonly ToolTip _tips = new();

    private FlatButton IconButton(Symbol icon, string tip)
    {
        var button = new FlatButton { Glyph = icon, Look = ButtonLook.Outline, Size = new Size(36, 32), Anchor = AnchorStyles.Right };
        _tips.SetToolTip(button, tip);
        return button;
    }

    private void Run(Button button, Func<Task> action) => button.Click += async (_, _) =>
    {
        button.Enabled = false;
        try { await action(); }
        catch (Exception e) { _status.Text = e.Message; }
        finally { button.Enabled = true; }
    };

    private void ShowPage(bool stats)
    {
        if (stats && _viewer != null)
        {
            StopViewing(); // Không điều khiển máy khi màn hình của nó đang bị che.
            _status.Text = "Đã dừng xem màn hình.";
        }
        _monitorPage.Visible = !stats;
        _statsPage.Visible = stats;
        _monitorNav.Checked = !stats;
        _statsNav.Checked = stats;
        if (stats && _machines.SelectedItems.Count > 0) _ = _statsPage.ReloadAsync();
    }

    private async Task<ActivityEntry[]> LoadActivityAsync(DiscoveredAgent agent, DateOnly day)
    {
        using var client = await ConnectAsync(agent);
        var data = await client.SendAsync(Command.GetActivity, ActivityLog.Format(day));
        return JsonSerializer.Deserialize<ActivityEntry[]>(data ?? "[]"u8) ?? [];
    }

    private void ShowCount()
    {
        var selected = _machines.SelectedItems.Count;
        _machinesTitle.Text = selected > 1 ? $"Đã chọn {selected}/{_machines.Items.Count}" : $"Máy tính ({_machines.Items.Count})";
    }

    /// <summary>Hướng dẫn hiện ở giữa khi chưa xem máy nào.</summary>
    private void PaintPlaceholder(object? sender, PaintEventArgs e)
    {
        if (_screen.Image != null) return;
        var s = DeviceDpi / 96f;
        var middle = _screen.ClientSize.Height / 2f;
        Icons.Draw(e.Graphics, Symbol.Monitor, new RectangleF((_screen.Width - 72 * s) / 2, middle - 92 * s, 72 * s, 72 * s), Color.FromArgb(91, 103, 135));
        var text = _machines.Items.Count == 0
            ? "Chưa thấy máy nào\nBấm nút kính lúp để tìm, hoặc thêm máy theo địa chỉ IP"
            : "Chưa xem máy nào\nChọn một máy rồi bấm \"Xem màn hình\"";
        TextRenderer.DrawText(e.Graphics, text, Font, new Rectangle(0, (int)middle, _screen.Width, (int)(60 * s)), Color.FromArgb(170, 180, 204),
            TextFormatFlags.HorizontalCenter);
    }
}
