using LanAdmin.Core;

namespace LanAdmin.Console;

/// <summary>Một ô trong lưới: nút Menu, tên máy và ảnh màn hình.</summary>
internal sealed class ScreenTile : Panel
{
    private readonly ScreensPage _page;
    private readonly SemaphoreSlim _slots;
    private readonly Func<string> _password;
    private readonly PictureBox _picture = new() { Dock = DockStyle.Fill, BackColor = Theme.Screen, SizeMode = PictureBoxSizeMode.Zoom };
    private readonly Label _name = new() { Dock = DockStyle.Fill, ForeColor = Color.White, TextAlign = ContentAlignment.MiddleLeft, AutoEllipsis = true };
    private readonly Label _state = new() { Dock = DockStyle.Fill, ForeColor = Color.FromArgb(170, 180, 204), BackColor = Color.Transparent, TextAlign = ContentAlignment.MiddleCenter };
    private readonly CancellationTokenSource _closed = new();
    private DiscoveredAgent _agent;
    private bool? _online;
    private bool _needFrame; // Ảnh đã bị xóa: phải mở phiên mới để agent gửi lại đủ.

    public ScreenTile(DiscoveredAgent agent, ScreensPage page, SemaphoreSlim slots, Func<string> password,
        Action<DiscoveredAgent> open, Func<DiscoveredAgent, ContextMenuStrip> menu)
    {
        (_agent, _page, _slots, _password) = (agent, page, slots, password);
        Margin = new Padding(5);
        BackColor = Theme.Nav;
        Padding = new Padding(2);

        var header = new Panel { Dock = DockStyle.Top, Height = 28 };
        var button = new Button
        {
            Text = "Menu", Dock = DockStyle.Left, Width = 54, FlatStyle = FlatStyle.Flat, BackColor = Theme.Accent,
            ForeColor = Color.White, Font = Theme.Font(8.5F), Cursor = Cursors.Hand,
        };
        button.FlatAppearance.BorderSize = 0;
        button.Click += (_, _) => menu(_agent).Show(button, new Point(0, button.Height));
        header.Controls.Add(_name);
        header.Controls.Add(button);
        _picture.Controls.Add(_state);
        _picture.DoubleClick += (_, _) => open(_agent);
        _state.DoubleClick += (_, _) => open(_agent);
        Controls.Add(_picture);
        Controls.Add(header);
    }

    public bool KeepAspect
    {
        set => _picture.SizeMode = value ? PictureBoxSizeMode.Zoom : PictureBoxSizeMode.StretchImage;
    }

    public void SetState(DiscoveredAgent agent, bool? online)
    {
        _agent = agent;
        _online = online;
        _name.Text = "  " + agent.Name;
        if (online == false) Clear("Mất kết nối");
    }

    private void Clear(string text)
    {
        _picture.Image?.Dispose();
        _picture.Image = null;
        _state.Text = text;
        _needFrame = true;
    }

    public async Task WatchAsync()
    {
        var ct = _closed.Token;
        AgentClient? client = null;
        _state.Text = "Đang kết nối...";
        try
        {
            while (!ct.IsCancellationRequested)
            {
                var delay = TimeSpan.FromSeconds(_page.Interval);
                if (!_page.Paused && _online != false && !_page.InView(this))
                {
                    await Task.Delay(TimeSpan.FromSeconds(1), ct); // Ô bị cuộn khuất: chưa cần chụp.
                    continue;
                }
                if (_page.Paused || _online == false)
                {
                    client?.Dispose(); // Không giữ phiên khi không xem, để máy kia tắt dải báo.
                    client = null;
                    await Task.Delay(TimeSpan.FromSeconds(1), ct);
                    continue;
                }
                await _slots.WaitAsync(ct);
                try
                {
                    var agent = _agent;
                    var password = _password();
                    if (_needFrame)
                    {
                        client?.Dispose();
                        client = null;
                        _needFrame = false;
                    }
                    // Task.Run: tạo khóa từ mật khẩu tốn CPU, không để treo giao diện.
                    client ??= await Task.Run(() => AgentClient.ConnectAsync(agent.Address, agent.Port, password, ct), ct);
                    var data = await client.SendAsync(Command.Screenshot, _page.ThumbnailWidth.ToString(), ct);
                    ct.ThrowIfCancellationRequested();
                    if (data != null)
                    {
                        using var stream = new MemoryStream(data);
                        using var image = Image.FromStream(stream);
                        _picture.Image?.Dispose();
                        _picture.Image = new Bitmap(image);
                        _state.Text = "";
                    }
                }
                catch (OperationCanceledException) when (ct.IsCancellationRequested) { return; }
                catch (UnauthorizedAccessException e)
                {
                    // Không thử lại: thử nhiều lần sẽ bị agent chặn 5 phút.
                    Clear(e.Message);
                    return;
                }
                catch (InvalidOperationException e) { Clear(e.Message); }
                catch (Exception)
                {
                    if (ct.IsCancellationRequested) return;
                    Clear("Không kết nối được");
                    client?.Dispose();
                    client = null;
                    delay = TimeSpan.FromSeconds(Math.Max(10, _page.Interval));
                }
                finally { _slots.Release(); }
                await Task.Delay(delay, ct);
            }
        }
        catch (OperationCanceledException) { }
        finally { client?.Dispose(); }
    }

    protected override void Dispose(bool disposing)
    {
        if (disposing)
        {
            _closed.Cancel();
            _picture.Image?.Dispose();
        }
        base.Dispose(disposing);
    }
}
