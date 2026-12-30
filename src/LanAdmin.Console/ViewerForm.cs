using System.Drawing.Imaging;
using LanAdmin.Core;

namespace LanAdmin.Console;

/// <summary>Xem một máy ở cỡ lớn và điều khiển chuột, phím.</summary>
internal sealed class ViewerForm : Form
{
    private readonly PictureBox _screen = new() { Dock = DockStyle.Fill, SizeMode = PictureBoxSizeMode.Zoom, BackColor = Color.Black };
    private readonly Label _status = new() { Dock = DockStyle.Fill, TextAlign = ContentAlignment.MiddleLeft, ForeColor = Color.Gainsboro, AutoEllipsis = true };
    private readonly Label _info = new() { Dock = DockStyle.Right, Width = 320, TextAlign = ContentAlignment.MiddleRight, ForeColor = Color.Silver };
    private readonly System.Windows.Forms.Timer _refresh = new() { Interval = 1000 };
    private readonly FlatButton _control = new() { Text = "Điều khiển", Look = ButtonLook.Outline, Toggle = true, Size = new Size(150, 34) };
    private readonly FlatButton _full;
    private readonly DiscoveredAgent _agent;
    private readonly string _password;
    private readonly RemoteControl _remote;
    private AgentClient? _client;
    private FormWindowState _restore = FormWindowState.Maximized;
    private bool _busy;

    private const string ViewOnly = "Chỉ xem. Bấm \"Điều khiển\" để dùng chuột và bàn phím trên máy này.";

    public ViewerForm(DiscoveredAgent agent, string password)
    {
        (_agent, _password) = (agent, password);
        Text = $"LanAdmin - {agent.Name}";
        Font = Theme.Font(9.5F);
        AutoScaleDimensions = new SizeF(96, 96);
        AutoScaleMode = AutoScaleMode.Dpi;
        ClientSize = new Size(1200, 760);
        MinimumSize = new Size(1000, 560);
        WindowState = FormWindowState.Maximized;
        StartPosition = FormStartPosition.CenterScreen;
        BackColor = Color.Black;

        // Thanh trên: tên máy bên trái, lệnh bên phải.
        var bar = new Panel { Dock = DockStyle.Top, Height = 52, BackColor = Theme.Nav };
        var title = new Panel { Dock = DockStyle.Left, Width = 240, Padding = new Padding(14, 6, 0, 4) };
        title.Controls.Add(new Label { Dock = DockStyle.Fill, Text = agent.Address, ForeColor = Color.Silver, Font = Theme.Font(8.5F) });
        title.Controls.Add(new Label { Dock = DockStyle.Top, Height = 22, Text = agent.Name, ForeColor = Color.White, Font = Theme.Font(11F, bold: true), AutoEllipsis = true });
        var actions = new FlowLayoutPanel
        {
            Dock = DockStyle.Fill, FlowDirection = FlowDirection.RightToLeft, WrapContents = false,
            BackColor = Theme.Nav, Padding = new Padding(0, 6, 10, 0),
        };
        _full = Ui.Button("Toàn màn hình", ToggleFullScreen, width: 130);
        _full.Height = 34;
        FlatButton Action(string text, Action click, int width)
        {
            var button = Ui.Button(text, click, width: width);
            button.Height = 34;
            return button;
        }
        // Thêm từ phải sang trái.
        actions.Controls.Add(Action("Đóng", Close, 80));
        actions.Controls.Add(_full);
        actions.Controls.Add(Action("Lưu ảnh", SaveImage, 100));
        actions.Controls.Add(Action("Tin nhắn", async () => await MessageAsync(), 100));
        actions.Controls.Add(Action("Khóa máy", async () => await SendAsync(Command.Lock, null, "Đã khóa máy."), 100));
        actions.Controls.Add(_control);
        bar.Controls.Add(actions);
        bar.Controls.Add(title);

        var footer = new Panel { Dock = DockStyle.Bottom, Height = 28, BackColor = Theme.Nav, Padding = new Padding(14, 0, 14, 0) };
        footer.Controls.Add(_status);
        footer.Controls.Add(_info);

        Controls.Add(_screen);
        Controls.Add(bar);
        Controls.Add(footer);

        _remote = new RemoteControl(this, _screen, () => _client, message => _status.Text = message);
        _control.CheckedChanged += (_, _) =>
        {
            _remote.Enabled = _control.Checked;
            _control.Text = _control.Checked ? "Đang điều khiển" : "Điều khiển";
            _status.Text = _control.Checked ? "Đang điều khiển: chuột và phím được gửi sang máy kia." : ViewOnly;
            _refresh.Interval = _control.Checked ? 200 : 1000; // Cập nhật nhanh hơn khi đang điều khiển.
            if (_control.Checked) _screen.Focus();
        };
        _refresh.Tick += async (_, _) => await RefreshAsync();
        Shown += async (_, _) => await ConnectAsync();
    }

    private void ToggleFullScreen()
    {
        var full = FormBorderStyle != FormBorderStyle.None;
        if (full)
        {
            _restore = WindowState;
            WindowState = FormWindowState.Normal; // Đặt lại để phóng to che cả thanh tác vụ.
            FormBorderStyle = FormBorderStyle.None;
            WindowState = FormWindowState.Maximized;
        }
        else
        {
            FormBorderStyle = FormBorderStyle.Sizable;
            WindowState = _restore;
        }
        _full.Text = full ? "Thu nhỏ" : "Toàn màn hình";
        if (_control.Checked) _screen.Focus();
    }

    // Khi đang điều khiển, phím đã được RemoteControl giữ lại nên không tới đây.
    protected override bool ProcessCmdKey(ref Message msg, Keys keyData)
    {
        if (keyData == Keys.F11 || (keyData == Keys.Escape && FormBorderStyle == FormBorderStyle.None))
        {
            ToggleFullScreen();
            return true;
        }
        return base.ProcessCmdKey(ref msg, keyData);
    }

    private void SaveImage()
    {
        if (_screen.Image == null) return;
        using var copy = new Bitmap(_screen.Image); // Ảnh trên màn hình còn tiếp tục được thay.
        using var dialog = new SaveFileDialog
        {
            Filter = "Ảnh PNG (*.png)|*.png",
            FileName = $"{string.Concat(_agent.Name.Split(Path.GetInvalidFileNameChars()))}-{DateTime.Now:yyyyMMdd-HHmmss}.png",
        };
        if (dialog.ShowDialog(this) != DialogResult.OK) return;
        try
        {
            copy.Save(dialog.FileName, ImageFormat.Png);
            _status.Text = $"Đã lưu {dialog.FileName}";
        }
        catch (Exception e) when (e is IOException or UnauthorizedAccessException or System.Runtime.InteropServices.ExternalException)
        {
            _status.Text = $"Không lưu được ảnh: {e.Message}";
        }
    }

    private async Task MessageAsync()
    {
        using var form = new Form { Text = "Gửi tin nhắn", ClientSize = new Size(420, 180), StartPosition = FormStartPosition.CenterParent, Font = Font };
        var box = new TextBox { Multiline = true, Dock = DockStyle.Fill, MaxLength = 1000 };
        var send = new Button { Text = "Gửi", Dock = DockStyle.Bottom, Height = 34, DialogResult = DialogResult.OK };
        form.Controls.Add(box);
        form.Controls.Add(send);
        var control = _control.Checked;
        _control.Checked = false; // Để phím gõ vào hộp thoại không bị gửi sang máy kia.
        var ok = form.ShowDialog(this) == DialogResult.OK && box.Text.Trim().Length > 0;
        _control.Checked = control;
        if (ok) await SendAsync(Command.Message, box.Text, "Đã gửi tin nhắn.");
    }

    private async Task SendAsync(Command command, string? text, string done)
    {
        if (_client is not { } client) return;
        try
        {
            await client.SendAsync(command, text);
            _status.Text = done;
        }
        catch (Exception e) { _status.Text = e.Message; }
    }

    private async Task ConnectAsync()
    {
        _status.Text = "Đang kết nối...";
        try
        {
            var client = await Task.Run(() => AgentClient.ConnectAsync(_agent.Address, _agent.Port, _password));
            if (IsDisposed) { client.Dispose(); return; }
            _client = client;
            _status.Text = ViewOnly;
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
            if (client != _client) return;
            if (data == null)
            {
                _info.Text = $"Màn hình không đổi  ·  kiểm tra {DateTime.Now:HH:mm:ss}";
                return;
            }
            using var stream = new MemoryStream(data);
            using var image = Image.FromStream(stream);
            _screen.Image?.Dispose();
            _screen.Image = new Bitmap(image);
            _info.Text = $"{image.Width} x {image.Height}  ·  cập nhật {DateTime.Now:HH:mm:ss}";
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
