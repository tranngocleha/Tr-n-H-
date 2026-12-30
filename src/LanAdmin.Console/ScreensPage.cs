using LanAdmin.Core;

namespace LanAdmin.Console;

/// <summary>Lưới màn hình thu nhỏ của các máy, tự làm mới.</summary>
internal sealed class ScreensPage : Panel
{
    private const int MaxTiles = 48;

    private readonly FlowLayoutPanel _grid = new() { Dock = DockStyle.Fill, AutoScroll = true, Padding = new Padding(6), BackColor = Theme.Window };
    private readonly TrackBar _size = new() { Minimum = 160, Maximum = 480, Value = 220, TickStyle = TickStyle.None, Width = 130, AutoSize = false, Height = 28 };
    private readonly ComboBox _interval = new() { DropDownStyle = ComboBoxStyle.DropDownList, Width = 60 };
    private readonly CheckBox _pause = Option("Tạm dừng");
    private readonly CheckBox _connected = Option("Chỉ máy kết nối");
    private readonly CheckBox _aspect = Option("Giữ tỉ lệ", true);
    private readonly Label _note = new() { AutoSize = true, ForeColor = Theme.Muted, Margin = new Padding(12, 9, 0, 0) };
    private readonly Dictionary<string, ScreenTile> _tiles = [];
    private readonly SemaphoreSlim _slots = new(6); // Không mở quá nhiều kết nối cùng lúc.
    private readonly Func<string> _password;
    private readonly Func<IEnumerable<Machine>> _machines;
    private readonly Action<DiscoveredAgent> _open;
    private readonly Func<DiscoveredAgent, ContextMenuStrip> _menu;

    public ScreensPage(Func<string> password, Func<IEnumerable<Machine>> machines,
        Action<DiscoveredAgent> open, Func<DiscoveredAgent, ContextMenuStrip> menu)
    {
        (_password, _machines, _open, _menu) = (password, machines, open, menu);
        _interval.Items.AddRange(["2", "5", "10", "30"]);
        _interval.SelectedIndex = 1;

        var bar = Ui.Bar();
        bar.Controls.Add(Ui.Caption("Cỡ ảnh"));
        bar.Controls.Add(_size);
        bar.Controls.Add(Ui.Caption("Làm mới (giây)"));
        bar.Controls.Add(_interval);
        bar.Controls.Add(_pause);
        bar.Controls.Add(_connected);
        bar.Controls.Add(_aspect);
        bar.Controls.Add(_note);

        _size.ValueChanged += (_, _) => Resize_();
        _aspect.CheckedChanged += (_, _) => Resize_();
        _connected.CheckedChanged += (_, _) => Sync();
        Controls.Add(_grid);
        Controls.Add(bar);
    }

    private static CheckBox Option(string text, bool on = false) => new() { Text = text, AutoSize = true, Checked = on, Margin = new Padding(12, 7, 0, 0) };

    public int Interval => int.Parse((string)_interval.SelectedItem!);
    public bool Paused => _pause.Checked || !Visible || FindForm()?.WindowState == FormWindowState.Minimized;

    /// <summary>Ô có đang nằm trong phần nhìn thấy của lưới không.</summary>
    public bool InView(Control tile) => _grid.ClientRectangle.IntersectsWith(tile.Bounds);

    /// <summary>Thêm, bớt ô theo danh sách máy hiện tại.</summary>
    public void Sync()
    {
        var now = DateTime.UtcNow;
        var all = _machines().Where(m => !_connected.Checked || m.IsOnline(now) != false).ToList();
        var shown = all.Take(MaxTiles).ToDictionary(m => m.Agent.Address);
        _note.Text = all.Count > MaxTiles ? $"Chỉ hiện {MaxTiles}/{all.Count} máy, dùng ô tìm để lọc." : "";
        _grid.SuspendLayout();
        foreach (var (address, tile) in _tiles.Where(t => !shown.ContainsKey(t.Key)).ToList())
        {
            _tiles.Remove(address);
            tile.Dispose();
        }
        foreach (var machine in shown.Values)
        {
            if (!_tiles.TryGetValue(machine.Agent.Address, out var tile))
            {
                tile = new ScreenTile(machine.Agent, this, _slots, _password, _open, _menu);
                _tiles[machine.Agent.Address] = tile;
                _grid.Controls.Add(tile);
                Size_(tile);
                _ = tile.WatchAsync();
            }
            tile.SetState(machine.Agent, machine.IsOnline(now));
        }
        _grid.ResumeLayout();
    }

    /// <summary>Bỏ mọi ô rồi dựng lại, ví dụ sau khi đổi mật khẩu.</summary>
    public void Reset()
    {
        foreach (var tile in _tiles.Values) tile.Dispose();
        _tiles.Clear();
        Sync();
    }

    public int ThumbnailWidth => _size.Value * DeviceDpi / 96;

    private void Resize_()
    {
        foreach (var tile in _tiles.Values) Size_(tile);
    }

    private void Size_(ScreenTile tile)
    {
        var width = ThumbnailWidth;
        tile.Size = new Size(width, width * 9 / 16 + 34 * DeviceDpi / 96);
        tile.KeepAspect = _aspect.Checked;
    }
}
