using LanAdmin.Core;

namespace LanAdmin.Console;

internal sealed class MainForm : Form
{
    private string _password;
    private readonly TextBox _address = new() { Width = 150, PlaceholderText = "Địa chỉ IP" };
    private readonly ListView _machines = new()
    {
        Dock = DockStyle.Fill, View = View.Details, FullRowSelect = true, MultiSelect = true, HideSelection = false,
        BorderStyle = BorderStyle.None, HeaderStyle = ColumnHeaderStyle.Nonclickable,
    };
    private readonly Label _machinesTitle = new() { Dock = DockStyle.Top, Height = 40, TextAlign = ContentAlignment.MiddleLeft };
    private readonly PictureBox _screen = new() { Dock = DockStyle.Fill, SizeMode = PictureBoxSizeMode.Zoom, BackColor = Theme.Screen };
    private readonly ToolStripStatusLabel _status = new("Sẵn sàng.") { Spring = true, TextAlign = ContentAlignment.MiddleLeft };
    private readonly System.Windows.Forms.Timer _refresh = new() { Interval = 1000 };
    private readonly System.Windows.Forms.Timer _autoScan = new() { Interval = 5000 };
    private readonly MachineList _list = new();
    private bool _scanning;
    private AgentClient? _viewer;
    private readonly CheckBox _control = new() { Text = "Điều khiển chuột, phím", Appearance = Appearance.Button, TextAlign = ContentAlignment.MiddleCenter };
    private readonly RemoteControl _remote;
    private bool _busy;

    public MainForm(string password)
    {
        _password = password;
        SuspendLayout();
        Text = "LanAdmin - Bảng điều khiển";
        Font = new Font("Segoe UI", 10F);
        AutoScaleDimensions = new SizeF(96, 96);
        AutoScaleMode = AutoScaleMode.Dpi;
        ClientSize = new Size(1280, 760);
        MinimumSize = new Size(1000, 600);
        StartPosition = FormStartPosition.CenterScreen;
        BackColor = Theme.Window;
        ForeColor = Theme.Text;

        var center = new Panel { Dock = DockStyle.Fill, Padding = new Padding(10) };
        center.Controls.Add(_screen);
        var status = new StatusStrip { BackColor = Theme.Surface, SizingGrip = false };
        status.Items.Add(_status);

        // Điều khiển thêm sau được neo trước: thanh trạng thái và tiêu đề chiếm hết chiều ngang.
        Controls.Add(center);
        Controls.Add(BuildActions());
        Controls.Add(BuildSidebar());
        Controls.Add(BuildHeader());
        Controls.Add(status);
        ResumeLayout(false);

        _screen.Paint += PaintPlaceholder;
        _screen.Resize += (_, _) => _screen.Invalidate();
        _remote = new RemoteControl(this, _screen, () => _viewer, message => _status.Text = message);
        _control.CheckedChanged += (_, _) =>
        {
            _control.ForeColor = _control.Checked ? Color.White : Theme.Text;
            SetControl(_control.Checked);
        };
        _refresh.Tick += async (_, _) => await RefreshScreenAsync();
        _autoScan.Tick += async (_, _) => await ScanAsync(report: false);
        Shown += async (_, _) => { _autoScan.Start(); await ScanAsync(report: false); };
    }

    private Control BuildHeader()
    {
        var header = new TableLayoutPanel { Dock = DockStyle.Top, Height = 60, BackColor = Theme.Header, ColumnCount = 2, Padding = new Padding(14, 0, 8, 0) };
        header.ColumnStyles.Add(new ColumnStyle(SizeType.Percent, 100));
        header.ColumnStyles.Add(new ColumnStyle(SizeType.AutoSize));
        header.Controls.Add(new Label { Text = "LanAdmin", AutoSize = true, Anchor = AnchorStyles.Left, ForeColor = Color.White, Font = new Font("Segoe UI Semibold", 15F) }, 0, 0);

        var tools = new FlowLayoutPanel { AutoSize = true, WrapContents = false, Anchor = AnchorStyles.Right };
        _address.Margin = new Padding(12, 6, 3, 3);
        AddButton(tools, "Tìm máy", () => ScanAsync(report: true), Theme.Kind.Primary, 100);
        tools.Controls.Add(_address);
        AddButton(tools, "Thêm", () => { AddManual(_address.Text.Trim()); return Task.CompletedTask; }, width: 80);
        AddButton(tools, "Đổi mật khẩu", ChangePasswordAsync, width: 130);
        header.Controls.Add(tools, 1, 0);
        return header;
    }

    private Control BuildSidebar()
    {
        var sidebar = new Panel { Dock = DockStyle.Left, Width = 350, BackColor = Theme.Surface, Padding = new Padding(10, 4, 6, 6) };
        _machines.Columns.Add("Tên máy", 130);
        _machines.Columns.Add("Địa chỉ", 105);
        _machines.Columns.Add("Trạng thái", 95);
        _machines.SelectedIndexChanged += (_, _) => ShowCount();
        _machines.DoubleClick += async (_, _) =>
        {
            try { await ViewAsync(); }
            catch (Exception e) { _status.Text = e.Message; }
        };
        _machinesTitle.Font = new Font("Segoe UI Semibold", 11F);
        var hint = new Label { Dock = DockStyle.Bottom, Height = 44, ForeColor = Theme.Muted, Text = "Ctrl + bấm: chọn nhiều máy\nBấm đúp: xem màn hình" };
        sidebar.Controls.Add(_machines);
        sidebar.Controls.Add(_machinesTitle);
        sidebar.Controls.Add(hint);
        ShowCount();
        return sidebar;
    }

    private Control BuildActions()
    {
        var panel = new FlowLayoutPanel
        {
            Dock = DockStyle.Right, Width = 228, BackColor = Theme.Surface, Padding = new Padding(10, 4, 6, 6),
            FlowDirection = FlowDirection.TopDown, WrapContents = false, AutoScroll = true,
        };

        AddSection(panel, "Màn hình");
        AddButton(panel, "Xem màn hình", ViewAsync, Theme.Kind.Primary);
        AddButton(panel, "Xem nhiều máy", () => { ShowWall(); return Task.CompletedTask; });
        Theme.Style(_control);
        _control.FlatAppearance.CheckedBackColor = Theme.Accent;
        _control.Size = new Size(190, 34);
        panel.Controls.Add(_control);
        AddButton(panel, "Dừng xem", () => { StopViewing(); return Task.CompletedTask; });

        AddSection(panel, "Gửi tới máy");
        AddButton(panel, "Gửi tin nhắn", MessageAsync);
        AddButton(panel, "Gửi file", SendFilesAsync);

        AddSection(panel, "Quản lý");
        AddButton(panel, "Chặn web/ứng dụng", BlockAsync);
        AddButton(panel, "Khóa máy", () => SendAsync(Command.Lock));
        AddButton(panel, "Thông tin tablet", InfoAsync);

        AddSection(panel, "Nguồn");
        AddButton(panel, "Khởi động lại", RestartAsync, Theme.Kind.Danger);
        AddButton(panel, "Tắt máy", () => ConfirmAndSendAsync(Command.Shutdown, "Tắt"), Theme.Kind.Danger);
        AddButton(panel, "Hủy tắt", () => SendAsync(Command.CancelShutdown));
        return panel;
    }

    private static void AddSection(Control parent, string title) => parent.Controls.Add(new Label
    {
        Text = title.ToUpper(), AutoSize = true, ForeColor = Theme.Muted,
        Font = new Font("Segoe UI Semibold", 8.5F), Margin = new Padding(3, 10, 3, 2),
    });

    private void AddButton(Control parent, string text, Func<Task> action, Theme.Kind kind = Theme.Kind.Normal, int width = 190)
    {
        var button = new Button { Text = text, Size = new Size(width, 34) };
        Theme.Style(button, kind);
        button.Click += async (_, _) =>
        {
            button.Enabled = false;
            try { await action(); }
            catch (Exception e) { _status.Text = e.Message; }
            finally { button.Enabled = true; }
        };
        parent.Controls.Add(button);
    }

    private void ShowCount()
    {
        var selected = _machines.SelectedItems.Count;
        _machinesTitle.Text = $"Máy tính ({_machines.Items.Count})" + (selected > 0 ? $" - đã chọn {selected}" : "");
    }

    /// <summary>Hướng dẫn hiện ở giữa khi chưa xem máy nào.</summary>
    private void PaintPlaceholder(object? sender, PaintEventArgs e)
    {
        if (_screen.Image != null) return;
        var text = _machines.Items.Count == 0
            ? "Chưa thấy máy nào\n\nBấm \"Tìm máy\" hoặc nhập địa chỉ IP rồi bấm \"Thêm\""
            : "Chưa xem máy nào\n\nChọn một máy rồi bấm \"Xem màn hình\"";
        TextRenderer.DrawText(e.Graphics, text, Font, _screen.ClientRectangle, Color.FromArgb(170, 180, 196),
            TextFormatFlags.HorizontalCenter | TextFormatFlags.VerticalCenter | TextFormatFlags.WordBreak);
    }

    protected override void OnLoad(EventArgs e)
    {
        base.OnLoad(e);
        foreach (ColumnHeader column in _machines.Columns) column.Width = column.Width * DeviceDpi / 96; // Cột không tự co giãn theo DPI.
    }

    private void AddManual(string address)
    {
        if (address.Length == 0) return;
        _list.AddManual(address, Ports.Control);
        ShowMachines();
    }

    private async Task ScanAsync(bool report)
    {
        if (_scanning) return;
        _scanning = true;
        try
        {
            if (report) _status.Text = "Đang tìm...";
            var found = await Discovery.ScanAsync(TimeSpan.FromSeconds(2));
            if (IsDisposed) return;
            _list.Update(found, DateTime.UtcNow);
            ShowMachines();
            if (report) _status.Text = $"Tìm thấy {found.Count} máy.";
        }
        catch (System.Net.Sockets.SocketException e) { _status.Text = $"Không quét được mạng: {e.Message}"; }
        finally { _scanning = false; }
    }

    /// <summary>Cập nhật tại chỗ để không mất các dòng đang chọn.</summary>
    private void ShowMachines()
    {
        var now = DateTime.UtcNow;
        var current = _list.All.ToDictionary(m => m.Agent.Address);
        _machines.BeginUpdate();
        foreach (var item in _machines.Items.Cast<ListViewItem>().Where(i => !current.ContainsKey(i.Name)).ToList())
            item.Remove();
        foreach (var machine in current.Values.OrderBy(m => m.Agent.Name))
        {
            var (name, address, _) = machine.Agent;
            var item = _machines.Items[address]
                       ?? _machines.Items.Add(new ListViewItem([name, address, ""]) { Name = address });
            var online = machine.IsOnline(now);
            var state = online switch { true => "Trực tuyến", false => "Mất kết nối", null => "Thêm tay" };
            item.Tag = machine.Agent;
            if (item.Text != name) item.Text = name;
            if (item.SubItems[2].Text != state) item.SubItems[2].Text = state;
            item.UseItemStyleForSubItems = false;
            foreach (ListViewItem.ListViewSubItem part in item.SubItems) part.ForeColor = online == false ? Theme.Muted : Theme.Text;
            if (online == true) item.SubItems[2].ForeColor = Theme.Online;
        }
        _machines.EndUpdate();
        ShowCount();
        _screen.Invalidate();
    }

    private List<DiscoveredAgent> Selected() =>
        _machines.SelectedItems.Count > 0
            ? [.. _machines.SelectedItems.Cast<ListViewItem>().Select(i => (DiscoveredAgent)i.Tag!)]
            : throw new InvalidOperationException("Hãy chọn máy trong danh sách.");

    private Task<AgentClient> ConnectAsync(DiscoveredAgent agent)
    {
        var password = _password;
        return Task.Run(() => AgentClient.ConnectAsync(agent.Address, agent.Port, password));
    }

    private async Task ViewAsync()
    {
        var agent = Selected()[0];
        StopViewing();
        _status.Text = $"Đang kết nối {agent.Name}...";
        var client = await ConnectAsync(agent);
        StopViewing();
        _viewer = client;
        _status.Text = $"Đang xem {agent.Name}.";
        await RefreshScreenAsync();
        _refresh.Start();
    }

    /// <summary>Xem các máy đang chọn; chọn dưới 2 máy thì xem mọi máy không bị mất kết nối.</summary>
    private void ShowWall()
    {
        var now = DateTime.UtcNow;
        var targets = _machines.SelectedItems.Count > 1
            ? Selected()
            : [.. _list.All.Where(m => m.IsOnline(now) != false).Select(m => m.Agent).OrderBy(a => a.Name)];
        if (targets.Count == 0) throw new InvalidOperationException("Chưa có máy nào để xem.");
        if (targets.Count > WallForm.MaxMachines)
        {
            _status.Text = $"Chỉ hiện {WallForm.MaxMachines}/{targets.Count} máy đầu tiên.";
            targets = targets[..WallForm.MaxMachines];
        }

        StopViewing();
        WallForm? wall = null;
        wall = new WallForm(targets, _password, async agent =>
        {
            wall!.Close();
            try
            {
                _machines.SelectedItems.Clear();
                if (_machines.Items[agent.Address] is { } item) item.Selected = true;
                await ViewAsync();
            }
            catch (Exception e) { _status.Text = e.Message; }
        });
        wall.FormClosed += (_, _) => wall.Dispose();
        wall.Show(this);
    }

    private async Task RefreshScreenAsync()
    {
        var viewer = _viewer;
        if (_busy || viewer == null) return;
        _busy = true;
        try
        {
            var data = await viewer.SendAsync(Command.Screenshot);
            if (viewer != _viewer || data == null) return;
            using var stream = new MemoryStream(data);
            using var image = Image.FromStream(stream);
            _screen.Image?.Dispose();
            _screen.Image = new Bitmap(image);
        }
        catch (InvalidOperationException e) { _status.Text = e.Message; } // VD: máy đang khóa nên không chụp được.
        catch (Exception e)
        {
            if (viewer == _viewer) { StopViewing(); _status.Text = $"Mất kết nối: {e.Message}"; }
        }
        finally { _busy = false; }
    }

    private void SetControl(bool on)
    {
        if (on && _viewer == null)
        {
            _status.Text = "Hãy bấm Xem màn hình trước khi điều khiển.";
            _control.Checked = false;
            return;
        }
        _remote.Enabled = on;
        _refresh.Interval = on ? 200 : 1000; // Cập nhật nhanh hơn khi đang điều khiển.
        if (on) { _screen.Focus(); _status.Text = "Đang điều khiển. Bỏ nút Điều khiển để dừng."; }
    }

    private void StopViewing()
    {
        _refresh.Stop();
        _remote.Reset();
        _control.Checked = false;
        _viewer?.Dispose();
        _viewer = null;
        _screen.Image?.Dispose();
        _screen.Image = null;
        _screen.Invalidate();
    }

    private async Task SendAsync(Command command, string? text = null, List<DiscoveredAgent>? targets = null)
    {
        targets ??= Selected();
        _status.Text = "Đang gửi...";
        var results = await Task.WhenAll(targets.Select(async agent =>
        {
            try
            {
                using var client = await ConnectAsync(agent);
                await client.SendAsync(command, text);
                return null;
            }
            catch (Exception e) { return $"{agent.Name}: {e.Message}"; }
        }));
        var errors = results.OfType<string>().ToList();
        _status.Text = $"Thành công {targets.Count - errors.Count}/{targets.Count} máy.";
        if (errors.Count > 0) MessageBox.Show(string.Join(Environment.NewLine, errors), "Lỗi");
    }

    private Task RestartAsync()
    {
        var targets = Selected();
        return RestartForm.Ask(this, targets.Count) is { } seconds
            ? SendAsync(Command.Restart, seconds.ToString(), targets)
            : Task.CompletedTask;
    }

    private Task ChangePasswordAsync()
    {
        if (LoginForm.Change(this) is { } password)
        {
            StopViewing();
            _password = password;
            _status.Text = "Đã đổi mật khẩu bảng điều khiển. Mật khẩu trên các máy được quản lý không đổi.";
        }
        return Task.CompletedTask;
    }

    private Task ConfirmAndSendAsync(Command command, string verb)
    {
        var targets = Selected();
        var answer = MessageBox.Show($"{verb} {targets.Count} máy đã chọn?", "Xác nhận", MessageBoxButtons.YesNo, MessageBoxIcon.Warning);
        return answer == DialogResult.Yes ? SendAsync(command, targets: targets) : Task.CompletedTask;
    }

    private async Task SendFilesAsync()
    {
        var targets = Selected();
        using var dialog = new OpenFileDialog { Multiselect = true, Title = $"Chọn file gửi tới {targets.Count} máy" };
        if (dialog.ShowDialog(this) != DialogResult.OK) return;
        var files = dialog.FileNames;
        if (files.Any(f => new FileInfo(f).Length > FileTransfer.MaxSize))
            throw new InvalidOperationException("Mỗi file tối đa 2 GB.");

        var total = files.Sum(f => new FileInfo(f).Length) * targets.Count;
        var sent = new long[targets.Count];
        var done = 0;
        void Show() => _status.Text = $"Đang gửi: {(total == 0 ? 100 : sent.Sum() * 100 / total)}% ({done}/{targets.Count} máy xong)";
        Show();

        using var slots = new SemaphoreSlim(5); // Gửi song song vừa phải để không nghẽn mạng.
        var results = await Task.WhenAll(targets.Select(async (agent, index) =>
        {
            await slots.WaitAsync();
            try
            {
                using var client = await ConnectAsync(agent);
                long finished = 0;
                foreach (var file in files)
                {
                    var before = finished;
                    await client.SendFileAsync(file, new Progress<long>(bytes => { sent[index] = Math.Max(sent[index], before + bytes); Show(); }));
                    finished += new FileInfo(file).Length;
                }
                return null;
            }
            catch (Exception e) { return $"{agent.Name}: {e.Message}"; }
            finally { done++; slots.Release(); }
        }));

        var errors = results.OfType<string>().ToList();
        var summary = $"Đã gửi {files.Length} file tới {targets.Count - errors.Count}/{targets.Count} máy.";
        _status.Text = summary;
        // Progress<T> có thể báo muộn; đặt lại dòng trạng thái sau khi chúng chạy xong.
        BeginInvoke(() => _status.Text = summary);
        if (errors.Count > 0) MessageBox.Show(string.Join(Environment.NewLine, errors), "Lỗi");
    }

    private Task MessageAsync()
    {
        var targets = Selected();
        using var form = new Form { Text = "Gửi tin nhắn", ClientSize = new Size(420, 180), StartPosition = FormStartPosition.CenterParent };
        var box = new TextBox { Multiline = true, Dock = DockStyle.Fill, MaxLength = 1000 };
        var send = new Button { Text = "Gửi", Dock = DockStyle.Bottom, Height = 34, DialogResult = DialogResult.OK };
        form.Controls.Add(box);
        form.Controls.Add(send);
        return form.ShowDialog(this) == DialogResult.OK ? SendAsync(Command.Message, box.Text, targets) : Task.CompletedTask;
    }

    private async Task InfoAsync()
    {
        var agent = Selected()[0];
        using var client = await ConnectAsync(agent);
        var data = await client.SendAsync(Command.GetInfo);
        MessageBox.Show(System.Text.Encoding.UTF8.GetString(data ?? []), agent.Name);
    }

    /// <summary>Lấy danh sách của máy đầu tiên để sửa, rồi áp cho mọi máy đang chọn.</summary>
    private async Task BlockAsync()
    {
        var targets = Selected().Select(a => a with { Port = Ports.Blocker }).ToList();
        _status.Text = $"Đang đọc danh sách chặn của {targets[0].Name}...";
        BlockList current;
        try
        {
            using var client = await ConnectAsync(targets[0]);
            current = System.Text.Json.JsonSerializer.Deserialize<BlockList>(await client.SendAsync(Command.GetBlocks)) ?? BlockList.Empty;
        }
        catch (Exception e) when (e is System.Net.Sockets.SocketException or OperationCanceledException)
        {
            throw new InvalidOperationException($"{targets[0].Name}: chưa bật chức năng chặn. Máy Windows cần \"Cài cố định\" bằng bản agent mới; tablet cần mở LanAdmin Agent.");
        }
        _status.Text = "";
        if (BlockForm.Edit(this, current, targets.Count) is { } blocks)
            await SendAsync(Command.SetBlocks, System.Text.Json.JsonSerializer.Serialize(blocks), targets);
    }

    protected override void OnFormClosed(FormClosedEventArgs e)
    {
        _autoScan.Stop();
        StopViewing();
        _remote.Dispose();
        base.OnFormClosed(e);
    }
}
