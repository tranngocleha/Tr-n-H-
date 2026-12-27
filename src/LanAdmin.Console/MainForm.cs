using LanAdmin.Core;

namespace LanAdmin.Console;

internal sealed partial class MainForm : Form
{
    private string _password;
    private readonly TextBox _address = new() { BorderStyle = BorderStyle.FixedSingle, PlaceholderText = "Thêm bằng địa chỉ IP", Dock = DockStyle.Fill };
    private readonly MachineListBox _machines = new() { Dock = DockStyle.Fill };
    private readonly Label _machinesTitle = new() { Dock = DockStyle.Fill, TextAlign = ContentAlignment.MiddleLeft, Font = Theme.Font(12F, bold: true) };
    private readonly PictureBox _screen = new() { Dock = DockStyle.Fill, SizeMode = PictureBoxSizeMode.Zoom, BackColor = Theme.Screen };
    private readonly Label _status = new() { Dock = DockStyle.Bottom, Height = 30, Text = "Sẵn sàng", TextAlign = ContentAlignment.MiddleLeft, ForeColor = Theme.Muted, AutoEllipsis = true };
    private readonly System.Windows.Forms.Timer _refresh = new() { Interval = 1000 };
    private readonly System.Windows.Forms.Timer _autoScan = new() { Interval = 5000 };
    private readonly MachineList _list = new();
    private bool _scanning;
    private AgentClient? _viewer;
    private readonly FlatButton _control = new() { Text = "Điều khiển", Look = ButtonLook.Tile, Glyph = Symbol.Mouse, Toggle = true };
    private readonly RemoteControl _remote;
    private bool _busy;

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
        foreach (var row in _machines.Items.Cast<MachineRow>().Where(r => !current.ContainsKey(r.Agent.Address)).ToList())
            _machines.Items.Remove(row);
        foreach (var machine in current.Values.OrderBy(m => m.Agent.Name))
        {
            var row = _machines.Find(machine.Agent.Address);
            if (row == null) _machines.Items.Add(row = new MachineRow(machine.Agent));
            row.Agent = machine.Agent;
            row.Online = machine.IsOnline(now);
        }
        _machines.EndUpdate();
        _machines.Invalidate();
        ShowCount();
        _screen.Invalidate();
    }

    private List<DiscoveredAgent> Selected() =>
        _machines.SelectedItems.Count > 0
            ? [.. _machines.SelectedItems.Cast<MachineRow>().Select(r => r.Agent)]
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
                _machines.ClearSelected();
                if (_machines.Find(agent.Address) is { } row) _machines.SelectedItem = row;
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
