using LanAdmin.Core;

namespace LanAdmin.Console;

/// <summary>Xem một máy ở cỡ lớn và điều khiển chuột, phím.</summary>
internal sealed class ViewerForm : Form
{
    private readonly PictureBox _screen = new() { Dock = DockStyle.Fill, SizeMode = PictureBoxSizeMode.Zoom, BackColor = Theme.Screen };
    private readonly Label _status = new() { AutoSize = true, ForeColor = Theme.Muted, Margin = new Padding(12, 9, 0, 0) };
    private readonly System.Windows.Forms.Timer _refresh = new() { Interval = 1000 };
    private readonly FlatButton _control = new() { Text = "Điều khiển chuột, phím", Look = ButtonLook.Outline, Toggle = true, Size = new Size(200, 32) };
    private readonly DiscoveredAgent _agent;
    private readonly string _password;
    private readonly RemoteControl _remote;
    private AgentClient? _client;
    private bool _busy;

    public ViewerForm(DiscoveredAgent agent, string password)
    {
        (_agent, _password) = (agent, password);
        Text = $"LanAdmin - {agent.Name}";
        Font = Theme.Font();
        AutoScaleDimensions = new SizeF(96, 96);
        AutoScaleMode = AutoScaleMode.Dpi;
        ClientSize = new Size(1100, 700);
        StartPosition = FormStartPosition.CenterScreen;

        var bar = Ui.Bar();
        bar.Controls.Add(_control);
        bar.Controls.Add(_status);
        Controls.Add(_screen);
        Controls.Add(bar);

        _remote = new RemoteControl(this, _screen, () => _client, message => _status.Text = message);
        _control.CheckedChanged += (_, _) =>
        {
            _remote.Enabled = _control.Checked;
            _refresh.Interval = _control.Checked ? 200 : 1000; // Cập nhật nhanh hơn khi đang điều khiển.
            if (_control.Checked) _screen.Focus();
        };
        _refresh.Tick += async (_, _) => await RefreshAsync();
        Shown += async (_, _) => await ConnectAsync();
    }

    private async Task ConnectAsync()
    {
        _status.Text = "Đang kết nối...";
        try
        {
            var client = await Task.Run(() => AgentClient.ConnectAsync(_agent.Address, _agent.Port, _password));
            if (IsDisposed) { client.Dispose(); return; }
            _client = client;
            _status.Text = "";
            await RefreshAsync();
            _refresh.Start();
        }
        catch (Exception e) { _status.Text = e.Message; }
    }

    private async Task RefreshAsync()
    {
        var client = _client;
        if (_busy || client == null) return;
        _busy = true;
        try
        {
            var data = await client.SendAsync(Command.Screenshot);
            if (client != _client || data == null) return;
            using var stream = new MemoryStream(data);
            using var image = Image.FromStream(stream);
            _screen.Image?.Dispose();
            _screen.Image = new Bitmap(image);
        }
        catch (InvalidOperationException e) { _status.Text = e.Message; } // VD: máy đang khóa nên không chụp được.
        catch (Exception e)
        {
            if (client != _client) return;
            _refresh.Stop();
            _status.Text = $"Mất kết nối: {e.Message}";
        }
        finally { _busy = false; }
    }

    protected override void OnFormClosed(FormClosedEventArgs e)
    {
        _refresh.Dispose();
        _remote.Reset();
        _remote.Dispose();
        var client = _client;
        _client = null;
        client?.Dispose();
        _screen.Image?.Dispose();
        base.OnFormClosed(e);
    }
}
