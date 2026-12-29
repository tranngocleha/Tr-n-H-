using LanAdmin.Core;

namespace LanAdmin.Console;

/// <summary>Bố cục: thanh công cụ | danh sách máy | các thẻ.</summary>
internal sealed partial class MainForm
{
    private readonly MachinePanel _machines = new();
    private readonly Label _status = new() { Dock = DockStyle.Bottom, Height = 28, Text = "Sẵn sàng", TextAlign = ContentAlignment.MiddleLeft, ForeColor = Theme.Muted, BackColor = Theme.Surface, AutoEllipsis = true };
    private readonly List<(FlatButton Tab, Control Page)> _tabs = [];
    private ScreensPage _screens = null!;
    private ProcessesPage _processes = null!;
    private StatsPage _stats = null!;
    private InstallPage _installs = null!;
    private FlatButton _installTab = null!;
    private HashSet<string> _waiting = [];
    private AlertsPage _alerts = null!;
    private FlatButton _alertTab = null!;
    private readonly Dictionary<string, long> _alertStamps = [];
    private readonly HashSet<string> _newAlerts = [];

    public MainForm(string password)
    {
        _password = password;
        SuspendLayout();
        Text = "LanAdmin - Bảng điều khiển";
        Font = Theme.Font(9.5F);
        AutoScaleDimensions = new SizeF(96, 96);
        AutoScaleMode = AutoScaleMode.Dpi;
        ClientSize = new Size(1340, 780);
        MinimumSize = new Size(1100, 660);
        StartPosition = FormStartPosition.CenterScreen;
        BackColor = Theme.Window;
        ForeColor = Theme.Text;

        _screens = new ScreensPage(() => _password, () => _machines.VisibleMachines, Open, TileMenu);
        _processes = new ProcessesPage(() => _machines.Highlighted, RequestAsync);
        _stats = new StatsPage(() => _machines.Highlighted ?? _machines.Targets()[0], LoadActivityAsync);

        // Cửa sổ hẹp thì các thẻ tự xuống dòng.
        var tabBar = new FlowLayoutPanel { Dock = DockStyle.Top, AutoSize = true, MinimumSize = new Size(0, 40), BackColor = Theme.Surface, Padding = new Padding(6, 4, 6, 0) };
        var pages = new Panel { Dock = DockStyle.Fill };
        AddTab(tabBar, pages, "Màn hình", _screens);
        AddTab(tabBar, pages, "Tiến trình", _processes);
        AddTab(tabBar, pages, "Nhắn tin", BuildMessages());
        AddTab(tabBar, pages, "Công cụ", BuildTools());
        AddTab(tabBar, pages, "Thống kê", _stats);
        AddTab(tabBar, pages, "Báo cáo", new ReportPage(Selected, ConnectAsync));
        AddTab(tabBar, pages, "Vị trí", new LocationPage(Selected, agent => RequestAsync(agent, Command.GetLocations, null)));
        _installs = new InstallPage(Selected, () => _list.All.Select(m => m.Agent).Where(a => a.Waiting), RequestAsync);
        _installTab = AddTab(tabBar, pages, "Cài ứng dụng", _installs);
        _installTab.Width += 24; // Chừa chỗ cho số yêu cầu đang chờ.
        _alerts = new AlertsPage(Selected, () => _list.All.Select(m => m.Agent).Where(a => a.Alert > 0), RequestAsync);
        _alertTab = AddTab(tabBar, pages, "Cảnh báo file", _alerts);
        _alertTab.Width += 24;
        AddTab(tabBar, pages, "Quét IP / AD", new ScanPage(() => _network.Units.Select(u => u.Range), AddMachines));
        tabBar.Controls.Add(Ui.Button("Đổi mật khẩu", ChangePassword, width: 108));

        var center = new Panel { Dock = DockStyle.Fill };
        center.Controls.Add(pages);
        center.Controls.Add(tabBar);

        // Điều khiển thêm sau được neo trước.
        Controls.Add(center);
        Controls.Add(new Panel { Dock = DockStyle.Left, Width = 1, BackColor = Theme.Border });
        Controls.Add(_machines);
        Controls.Add(BuildToolbar());
        var footer = new Panel { Dock = DockStyle.Bottom, Height = 28, BackColor = Theme.Surface };
        _status.Dock = DockStyle.Fill;
        footer.Controls.Add(_status);
        footer.Controls.Add(new Label { Dock = DockStyle.Right, AutoSize = true, Text = Branding.Copyright, ForeColor = Theme.Muted, Padding = new Padding(8, 5, 10, 0) });
        Controls.Add(footer);
        ResumeLayout(false);

        _machines.Changed += _screens.Sync;
        _machines.ShowMoves += ShowMoves;
        _machines.RemoveRequested += () =>
        {
            try { RemoveMachines(Selected()); }
            catch (InvalidOperationException e) { _status.Text = e.Message; }
        };
        _machines.HighlightChanged += async () =>
        {
            if (_processes.Visible) await _processes.ReloadAsync();
            if (_stats.Visible) await _stats.ReloadAsync();
        };
        _autoScan.Tick += async (_, _) => await ScanAsync(report: false);
        Shown += async (_, _) => { UseNetwork(_network); _autoScan.Start(); await ScanAsync(report: false); };
        ShowTab(_screens);
    }

    private FlatButton AddTab(Control bar, Control pages, string title, Control page)
    {
        var tab = new FlatButton { Text = title, Look = ButtonLook.Outline, Size = new Size(TextRenderer.MeasureText(title, Font).Width + 22, 32), Margin = new Padding(2, 3, 2, 3) };
        tab.Click += (_, _) => ShowTab(page);
        bar.Controls.Add(tab);
        page.Dock = DockStyle.Fill;
        page.Visible = false;
        pages.Controls.Add(page);
        _tabs.Add((tab, page));
        return tab;
    }

    private void ShowTab(Control page)
    {
        foreach (var (tab, other) in _tabs)
        {
            other.Visible = other == page;
            tab.Checked = other == page;
        }
        if (page == _processes) _ = _processes.ReloadAsync();
        if (page == _installs) _ = _installs.ReloadAsync();
        if (page == _alerts)
        {
            _newAlerts.Clear();
            _alertTab.Text = "Cảnh báo file";
            _ = _alerts.ReloadAsync();
        }
        if (page == _stats && _machines.Highlighted != null) _ = _stats.ReloadAsync();
    }

    private Control BuildToolbar()
    {
        var bar = new FlowLayoutPanel { Dock = DockStyle.Top, Height = 76, BackColor = Theme.Surface, Padding = new Padding(6, 4, 6, 2), WrapContents = false, AutoScroll = true };
        var add = Tool(bar, "Thêm máy", Symbol.Plus, AddByAddress);
        Tool(bar, "Tìm máy", Symbol.Search, async () => await ScanAsync(report: true));
        Tool(bar, "Đơn vị", Symbol.Globe, EditUnits);
        Separator(bar);
        Tool(bar, "Khóa máy", Symbol.Lock, () => Run(() => SendAsync(Command.Lock)));
        Choice(bar, "USB", Symbol.Usb, "Khóa USB", "Mở USB", on => Restrict(r => r with { Usb = on }));
        Choice(bar, "CD/DVD", Symbol.Disc, "Khóa CD/DVD", "Mở CD/DVD", on => Restrict(r => r with { Cd = on }));
        Choice(bar, "Máy in", Symbol.Print, "Chặn in", "Cho phép in", on => Restrict(r => r with { Print = on }));
        Choice(bar, "Âm thanh", Symbol.Mute, "Tắt tiếng", "Bật tiếng", on => SendAsync(Command.SetMute, on ? "1" : "0"));
        Choice(bar, "Màn đen", Symbol.Screen, "Che đen màn hình", "Bỏ che", on => SendAsync(Command.SetBlank, on ? "1" : "0"));
        Separator(bar);
        Tool(bar, "Chặn app/web", Symbol.Shield, () => Run(() => BlockAsync()));
        Choice(bar, "Internet", Symbol.Globe, "Chặn Internet", "Mở Internet", on => Restrict(r => r with { Internet = on }));
        Separator(bar);
        Tool(bar, "Tin nhắn", Symbol.Message, () => Run(MessageAsync));
        Tool(bar, "Gửi file", Symbol.File, () => Run(SendFilesAsync));
        Tool(bar, "Khởi động lại", Symbol.Restart, () => Run(RestartAsync), Theme.Kind.Danger);
        Tool(bar, "Tắt máy", Symbol.Power, () => Run(() => ConfirmAndSendAsync(Command.Shutdown, "Tắt")), Theme.Kind.Danger);
        add.Margin = new Padding(1);
        return bar;
    }

    private static void Separator(Control bar) => bar.Controls.Add(new Panel { Size = new Size(1, 48), Margin = new Padding(6, 8, 6, 0), BackColor = Theme.Border });

    private static FlatButton Tool(Control bar, string text, Symbol symbol, Action click, Theme.Kind kind = Theme.Kind.Normal)
    {
        var tool = new FlatButton { Text = text, Glyph = symbol, Look = ButtonLook.Tile, Kind = kind, Size = new Size(80, 62), Margin = new Padding(1), Font = Theme.Font(8F) };
        tool.Click += (_, _) => click();
        bar.Controls.Add(tool);
        return tool;
    }

    /// <summary>Nút có hai lựa chọn bật/tắt.</summary>
    private void Choice(Control bar, string text, Symbol symbol, string onText, string offText, Func<bool, Task> apply)
    {
        var menu = new ContextMenuStrip();
        menu.Items.Add(onText, null, (_, _) => Run(() => apply(true)));
        menu.Items.Add(offText, null, (_, _) => Run(() => apply(false)));
        FlatButton tool = null!;
        tool = Tool(bar, text + "...", symbol, () => menu.Show(tool, new Point(0, tool.Height)));
    }

    private Control BuildMessages()
    {
        var page = new Panel { BackColor = Theme.Surface, Padding = new Padding(16) };
        var box = new TextBox { Multiline = true, Dock = DockStyle.Top, Height = 110, MaxLength = 1000, PlaceholderText = "Nội dung tin nhắn gửi tới các máy đã tick" };
        var bar = Ui.Bar();
        bar.Controls.Add(Ui.Button("Gửi tin nhắn", () => Run(async () =>
        {
            if (box.Text.Trim().Length == 0) throw new InvalidOperationException("Hãy nhập nội dung tin nhắn.");
            await SendAsync(Command.Message, box.Text);
        }), Theme.Kind.Primary, 150));
        bar.Controls.Add(Ui.Button("Gửi file...", () => Run(SendFilesAsync), width: 130));
        page.Controls.Add(bar);
        page.Controls.Add(box);
        return page;
    }

    private Control BuildTools()
    {
        var page = new FlowLayoutPanel { BackColor = Theme.Surface, Padding = new Padding(16), FlowDirection = FlowDirection.TopDown, WrapContents = false, AutoScroll = true };
        void Row(string title, string note, string onText, Action on, string? offText = null, Action? off = null)
        {
            var row = new FlowLayoutPanel { AutoSize = true, WrapContents = false, Margin = new Padding(0, 0, 0, 6) };
            var label = new Panel { Size = new Size(430, 40) };
            label.Controls.Add(new Label { Text = note, Dock = DockStyle.Fill, ForeColor = Theme.Muted, Font = Theme.Font(8.5F) });
            label.Controls.Add(new Label { Text = title, Dock = DockStyle.Top, Height = 20, Font = Theme.Font(10F, bold: true) });
            row.Controls.Add(label);
            row.Controls.Add(Ui.Button(onText, on, width: 140));
            if (off != null) row.Controls.Add(Ui.Button(offText!, off, width: 140));
            page.Controls.Add(row);
        }

        Row("Ổ USB", "Thiết bị cắm sau khi khóa sẽ không đọc, ghi được.", "Khóa", () => Run(() => Restrict(r => r with { Usb = true })), "Mở", () => Run(() => Restrict(r => r with { Usb = false })));
        Row("Ổ CD/DVD", "Không đọc, ghi được đĩa.", "Khóa", () => Run(() => Restrict(r => r with { Cd = true })), "Mở", () => Run(() => Restrict(r => r with { Cd = false })));
        Row("Máy in", "Dừng dịch vụ in của Windows.", "Chặn in", () => Run(() => Restrict(r => r with { Print = true })), "Cho phép", () => Run(() => Restrict(r => r with { Print = false })));
        Row("Internet", "Chặn ra ngoài bằng tường lửa; mạng nội bộ vẫn dùng được.", "Chặn", () => Run(() => Restrict(r => r with { Internet = true })), "Mở", () => Run(() => Restrict(r => r with { Internet = false })));
        Row("Âm thanh", "Tắt tiếng loa.", "Tắt tiếng", () => Run(() => SendAsync(Command.SetMute, "1")), "Bật tiếng", () => Run(() => SendAsync(Command.SetMute, "0")));
        Row("Màn hình đen", "Che màn hình kèm thông báo chờ.", "Che", () => Run(() => SendAsync(Command.SetBlank, "1")), "Bỏ che", () => Run(() => SendAsync(Command.SetBlank, "0")));
        Row("Trạng thái hạn chế", "Xem máy đang chọn bị khóa những gì.", "Xem", () => Run(ShowRestrictionsAsync));
        Row("Thông tin tablet", "Pin, bộ nhớ, ứng dụng đang mở.", "Xem", () => Run(InfoAsync));
        Row("Lịch tắt máy", "Hủy lệnh tắt hoặc khởi động lại đang chờ.", "Hủy tắt", () => Run(() => SendAsync(Command.CancelShutdown)));
        return page;
    }
}
