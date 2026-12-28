using System.Text;
using System.Text.Json;
using LanAdmin.Core;

namespace LanAdmin.Console;

/// <summary>Báo cáo số giờ lên mạng của các máy trong một khoảng ngày.</summary>
internal sealed class ReportPage : Panel
{
    private readonly ListView _table = Ui.Table(("Máy", 170), ("Ngày", 130), ("Facebook", 115), ("YouTube", 115),
        ("TikTok", 100), ("Zalo", 100), ("Web khác", 115), ("Tổng dùng máy", 125));
    private readonly DateTimePicker _from = Day();
    private readonly DateTimePicker _to = Day();
    private readonly CheckBox _perDay = new() { Text = "Chia theo ngày", AutoSize = true, Margin = new Padding(12, 7, 8, 0) };
    private readonly Label _note = new() { Dock = DockStyle.Bottom, Height = 44, ForeColor = Theme.Muted, Padding = new Padding(8, 4, 8, 0) };
    private readonly FlatButton _run;
    private readonly ReportChart _chart = new() { Dock = DockStyle.Fill };
    private readonly CheckBox _asChart = new() { Text = "Biểu đồ", AutoSize = true, Checked = true, Margin = new Padding(8, 7, 8, 0) };
    private readonly Func<List<DiscoveredAgent>> _targets;
    private readonly Func<DiscoveredAgent, Task<AgentClient>> _connect;
    private List<(string Machine, DateOnly Day, WebUsage Usage)> _data = [];

    private const string Help = "Chỉ tính cửa sổ đang ở phía trước, nhận ra trang theo tiêu đề. Máy được quản lý giữ dữ liệu 30 ngày.";

    public ReportPage(Func<List<DiscoveredAgent>> targets, Func<DiscoveredAgent, Task<AgentClient>> connect)
    {
        (_targets, _connect) = (targets, connect);
        BackColor = Theme.Surface;
        var bar = Ui.Bar();
        bar.Controls.Add(Ui.Caption("Từ ngày"));
        bar.Controls.Add(_from);
        bar.Controls.Add(Ui.Caption("đến ngày"));
        bar.Controls.Add(_to);
        bar.Controls.Add(_perDay);
        bar.Controls.Add(_asChart);
        _run = Ui.Button("Lập báo cáo", async () => await BuildAsync(), Theme.Kind.Primary, 140);
        bar.Controls.Add(_run);
        bar.Controls.Add(Ui.Button("Xuất Excel (CSV)", Export, width: 160));
        _perDay.CheckedChanged += (_, _) => Fill();
        _asChart.CheckedChanged += (_, _) => SwitchView();
        _note.Text = "Tick các máy ở bên trái rồi bấm Lập báo cáo. " + Help;
        Controls.Add(_table);
        Controls.Add(_chart);
        SwitchView();
        Controls.Add(bar);
        Controls.Add(_note);
    }

    private void SwitchView()
    {
        _chart.Visible = _asChart.Checked;
        _table.Visible = !_asChart.Checked;
        _perDay.Enabled = !_asChart.Checked;
    }

    private static DateTimePicker Day() => new()
    {
        Format = DateTimePickerFormat.Custom, CustomFormat = "dd/MM/yyyy", Width = 120,
        MinDate = DateTime.Today.AddDays(-ActivityLog.KeepDays), MaxDate = DateTime.Today,
    };

    private async Task BuildAsync()
    {
        if (!_run.Enabled) return;
        try
        {
            var targets = _targets();
            var from = DateOnly.FromDateTime(_from.Value);
            var to = DateOnly.FromDateTime(_to.Value);
            if (from > to) throw new InvalidOperationException("Ngày bắt đầu phải trước ngày kết thúc.");
            var days = Enumerable.Range(0, to.DayNumber - from.DayNumber + 1).Select(from.AddDays).ToList();
            _run.Enabled = false;
            _data = [];
            Fill();
            var errors = new List<string>();
            var done = 0;
            using var slots = new SemaphoreSlim(5);
            _note.Text = $"Đang lấy dữ liệu 0/{targets.Count} máy...";
            await Task.WhenAll(targets.Select(async agent =>
            {
                await slots.WaitAsync();
                try
                {
                    using var client = await _connect(agent);
                    var rows = new List<(string, DateOnly, WebUsage)>();
                    foreach (var day in days)
                    {
                        var bytes = await client.SendAsync(Command.GetActivity, ActivityLog.Format(day));
                        var entries = JsonSerializer.Deserialize<ActivityEntry[]>(bytes ?? "[]"u8) ?? [];
                        rows.Add((agent.Name, day, WebReport.Summarize(entries)));
                    }
                    _data.AddRange(rows);
                }
                catch (Exception e) { errors.Add($"{agent.Name}: {e.Message}"); }
                finally
                {
                    slots.Release();
                    _note.Text = $"Đang lấy dữ liệu {++done}/{targets.Count} máy...";
                }
            }));
            Fill();
            _note.Text = (errors.Count == 0 ? $"Xong {targets.Count} máy. " : "Không lấy được: " + string.Join("; ", errors) + ". ") + Help;
        }
        catch (Exception e) { _note.Text = e.Message; }
        finally { _run.Enabled = true; }
    }

    /// <summary>Mỗi máy một dòng tổng, hoặc mỗi máy mỗi ngày một dòng.</summary>
    private List<(string Machine, string Day, WebUsage Usage)> Rows()
    {
        if (_perDay.Checked)
            return [.. _data.OrderBy(r => r.Machine).ThenBy(r => r.Day).Select(r => (r.Machine, r.Day.ToString("dd/MM/yyyy"), r.Usage))];
        return [.. _data.GroupBy(r => r.Machine)
            .Select(g =>
            {
                var from = g.Min(r => r.Day);
                var to = g.Max(r => r.Day);
                var range = from == to ? from.ToString("dd/MM/yyyy") : $"{from:dd/MM} - {to:dd/MM}";
                return (Machine: g.Key, Day: range, Usage: g.Aggregate(WebUsage.None, (sum, r) => sum + r.Usage));
            })
            .OrderByDescending(r => r.Usage.Facebook + r.Usage.YouTube)];
    }

    private void Fill()
    {
        static string Time(int seconds) => seconds == 0 ? "-"
            : seconds >= 3600 ? $"{seconds / 3600} giờ {seconds % 3600 / 60} phút"
            : $"{Math.Max(1, seconds / 60)} phút";
        _table.BeginUpdate();
        _table.Items.Clear();
        _table.Items.AddRange([.. Rows().Select(r => new ListViewItem(new[]
        {
            r.Machine, r.Day, Time(r.Usage.Facebook), Time(r.Usage.YouTube), Time(r.Usage.TikTok),
            Time(r.Usage.Zalo), Time(r.Usage.OtherWeb), Time(r.Usage.Total),
        }))]);
        _table.EndUpdate();
        _chart.Show([.. _data]);
    }

    private void Export()
    {
        var rows = Rows();
        if (rows.Count == 0) { _note.Text = "Chưa có dữ liệu để xuất, hãy bấm Lập báo cáo trước."; return; }
        using var dialog = new SaveFileDialog { Filter = "CSV|*.csv", FileName = $"bao-cao-{DateTime.Today:yyyy-MM-dd}.csv" };
        if (dialog.ShowDialog(this) != DialogResult.OK) return;
        try
        {
            var separator = System.Globalization.CultureInfo.CurrentCulture.TextInfo.ListSeparator;
            File.WriteAllText(dialog.FileName, WebReport.Csv(rows, separator), new UTF8Encoding(true));
            _note.Text = $"Đã lưu {dialog.FileName}";
        }
        catch (Exception e) when (e is IOException or UnauthorizedAccessException) { _note.Text = e.Message; }
    }
}
