using LanAdmin.Core;

namespace LanAdmin.Console;

internal sealed class MainForm : Form
{
    private readonly TextBox _password = new() { UseSystemPasswordChar = true, Width = 180, PlaceholderText = "Mật khẩu quản trị" };
    private readonly TextBox _address = new() { Width = 130, PlaceholderText = "Địa chỉ IP" };
    private readonly ListView _machines = new() { Dock = DockStyle.Left, Width = 280, View = View.Details, FullRowSelect = true, MultiSelect = true, HideSelection = false };
    private readonly PictureBox _screen = new() { Dock = DockStyle.Fill, SizeMode = PictureBoxSizeMode.Zoom, BackColor = Color.Black };
    private readonly ToolStripStatusLabel _status = new();
    private readonly System.Windows.Forms.Timer _refresh = new() { Interval = 1000 };
    private AgentClient? _viewer;
    private bool _busy;

    public MainForm()
    {
        Text = "LanAdmin - Bảng điều khiển";
        Size = new Size(1200, 720);
        AutoScaleMode = AutoScaleMode.Dpi;
        _machines.Columns.Add("Tên máy", 140);
        _machines.Columns.Add("Địa chỉ", 120);

        var bar = new FlowLayoutPanel { Dock = DockStyle.Top, AutoSize = true, Padding = new Padding(6) };
        bar.Controls.Add(_password);
        AddButton(bar, "Tìm máy", ScanAsync);
        bar.Controls.Add(_address);
        AddButton(bar, "Thêm", () => { AddMachine(_address.Text.Trim(), _address.Text.Trim(), Ports.Control); return Task.CompletedTask; });
        AddButton(bar, "Xem màn hình", ViewAsync);
        AddButton(bar, "Dừng xem", () => { StopViewing(); return Task.CompletedTask; });
        AddButton(bar, "Khóa máy", () => SendAsync(Command.Lock));
        AddButton(bar, "Gửi tin nhắn", MessageAsync);
        AddButton(bar, "Tắt máy", () => ConfirmAndSendAsync(Command.Shutdown, "Tắt"));
        AddButton(bar, "Khởi động lại", () => ConfirmAndSendAsync(Command.Restart, "Khởi động lại"));
        AddButton(bar, "Hủy tắt", () => SendAsync(Command.CancelShutdown));

        var status = new StatusStrip();
        status.Items.Add(_status);
        Controls.Add(_screen);
        Controls.Add(_machines);
        Controls.Add(bar);
        Controls.Add(status);
        _refresh.Tick += async (_, _) => await RefreshScreenAsync();
    }

    private void AddButton(Control parent, string text, Func<Task> action)
    {
        var button = new Button { Text = text, AutoSize = true };
        button.Click += async (_, _) =>
        {
            button.Enabled = false;
            try { await action(); }
            catch (Exception e) { _status.Text = e.Message; }
            finally { button.Enabled = true; }
        };
        parent.Controls.Add(button);
    }

    private void AddMachine(string name, string address, int port)
    {
        if (address.Length == 0 || _machines.Items.ContainsKey(address)) return;
        var item = new ListViewItem([name, address]) { Name = address, Tag = new DiscoveredAgent(name, address, port) };
        _machines.Items.Add(item);
    }

    private async Task ScanAsync()
    {
        _status.Text = "Đang tìm...";
        var found = await Discovery.ScanAsync(TimeSpan.FromSeconds(2));
        foreach (var agent in found) AddMachine(agent.Name, agent.Address, agent.Port);
        _status.Text = $"Tìm thấy {found.Count} máy.";
    }

    private List<DiscoveredAgent> Selected() =>
        _machines.SelectedItems.Count > 0
            ? [.. _machines.SelectedItems.Cast<ListViewItem>().Select(i => (DiscoveredAgent)i.Tag!)]
            : throw new InvalidOperationException("Hãy chọn máy trong danh sách.");

    private Task<AgentClient> ConnectAsync(DiscoveredAgent agent) =>
        AgentClient.ConnectAsync(agent.Address, agent.Port, _password.Text);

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

    private void StopViewing()
    {
        _refresh.Stop();
        _viewer?.Dispose();
        _viewer = null;
        _screen.Image?.Dispose();
        _screen.Image = null;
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

    private Task ConfirmAndSendAsync(Command command, string verb)
    {
        var targets = Selected();
        var answer = MessageBox.Show($"{verb} {targets.Count} máy đã chọn?", "Xác nhận", MessageBoxButtons.YesNo, MessageBoxIcon.Warning);
        return answer == DialogResult.Yes ? SendAsync(command, targets: targets) : Task.CompletedTask;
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

    protected override void OnFormClosed(FormClosedEventArgs e)
    {
        StopViewing();
        base.OnFormClosed(e);
    }
}
