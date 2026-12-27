using LanAdmin.Core;

namespace LanAdmin.Console;

/// <summary>Lưới màn hình thu nhỏ của nhiều máy. Bấm đúp một ô để mở máy đó ở cửa sổ chính.</summary>
internal sealed class WallForm : Form
{
    public const int MaxMachines = 36;
    private const int ThumbnailWidth = 640;

    private readonly CancellationTokenSource _closed = new();

    public WallForm(IReadOnlyList<DiscoveredAgent> agents, string password, Action<DiscoveredAgent> open)
    {
        Text = $"LanAdmin - Xem {agents.Count} máy";
        Size = new Size(1200, 760);
        StartPosition = FormStartPosition.CenterParent;
        AutoScaleMode = AutoScaleMode.Dpi;

        var columns = (int)Math.Ceiling(Math.Sqrt(agents.Count));
        var rows = (int)Math.Ceiling(agents.Count / (double)columns);
        var grid = new TableLayoutPanel { Dock = DockStyle.Fill, ColumnCount = columns, RowCount = rows, BackColor = Color.DimGray };
        for (var i = 0; i < columns; i++) grid.ColumnStyles.Add(new ColumnStyle(SizeType.Percent, 100f / columns));
        for (var i = 0; i < rows; i++) grid.RowStyles.Add(new RowStyle(SizeType.Percent, 100f / rows));
        Controls.Add(grid);

        foreach (var agent in agents)
        {
            var tile = new Panel { Dock = DockStyle.Fill, Margin = new Padding(2), BackColor = Color.Black };
            var picture = new PictureBox { Dock = DockStyle.Fill, SizeMode = PictureBoxSizeMode.Zoom };
            var caption = new Label { Dock = DockStyle.Bottom, Height = 24, ForeColor = Color.White, TextAlign = ContentAlignment.MiddleCenter, AutoEllipsis = true };
            picture.DoubleClick += (_, _) => open(agent);
            caption.DoubleClick += (_, _) => open(agent);
            tile.Controls.Add(picture);
            tile.Controls.Add(caption);
            grid.Controls.Add(tile);
            Shown += async (_, _) => await WatchAsync(agent, password, picture, caption, _closed.Token);
        }
    }

    private static async Task WatchAsync(DiscoveredAgent agent, string password, PictureBox picture, Label caption, CancellationToken ct)
    {
        caption.Text = $"{agent.Name}: đang kết nối...";
        AgentClient? client = null;
        try
        {
            while (!ct.IsCancellationRequested)
            {
                var delay = TimeSpan.FromSeconds(2);
                try
                {
                    // Task.Run: tạo khóa từ mật khẩu tốn CPU, không để treo giao diện.
                    client ??= await Task.Run(() => AgentClient.ConnectAsync(agent.Address, agent.Port, password, ct), ct);
                    var data = await client.SendAsync(Command.Screenshot, ThumbnailWidth.ToString(), ct);
                    ct.ThrowIfCancellationRequested();
                    if (data != null)
                    {
                        using var stream = new MemoryStream(data);
                        using var image = Image.FromStream(stream);
                        picture.Image?.Dispose();
                        picture.Image = new Bitmap(image);
                        caption.Text = agent.Name;
                    }
                }
                catch (OperationCanceledException) when (ct.IsCancellationRequested) { return; }
                catch (UnauthorizedAccessException e)
                {
                    // Không thử lại: thử nhiều lần sẽ bị agent chặn 5 phút.
                    caption.Text = $"{agent.Name}: {e.Message}";
                    return;
                }
                catch (InvalidOperationException e) { caption.Text = $"{agent.Name}: {e.Message}"; }
                catch (Exception e)
                {
                    if (ct.IsCancellationRequested) return;
                    caption.Text = $"{agent.Name}: mất kết nối ({e.Message})";
                    picture.Image?.Dispose();
                    picture.Image = null;
                    client?.Dispose();
                    client = null;
                    delay = TimeSpan.FromSeconds(5);
                }
                await Task.Delay(delay, ct);
            }
        }
        catch (OperationCanceledException) { }
        finally { client?.Dispose(); }
    }

    protected override void OnFormClosed(FormClosedEventArgs e)
    {
        _closed.Cancel();
        base.OnFormClosed(e);
    }
}
