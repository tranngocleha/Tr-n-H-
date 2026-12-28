using System.Diagnostics;
using System.Text.Json;
using LanAdmin.Core;

namespace LanAdmin.Console;

/// <summary>Vị trí của các tablet: mới nhất hoặc cả lịch sử, mở được trên bản đồ.</summary>
internal sealed class LocationPage : Panel
{
    private readonly ListView _table = Ui.Table(("Máy", 190), ("Thời điểm", 170), ("Vĩ độ, kinh độ", 210), ("Sai số", 90), ("Ghi chú", 340));
    private readonly CheckBox _all = new() { Text = "Xem lịch sử 7 ngày", AutoSize = true, Margin = new Padding(12, 7, 0, 0) };
    private readonly CheckBox _auto = new() { Text = "Tự làm mới mỗi 5 phút", AutoSize = true, Margin = new Padding(12, 7, 0, 0) };
    private readonly System.Windows.Forms.Timer _timer = new() { Interval = 5 * 60_000 };
    private readonly Func<List<DiscoveredAgent>> _targets;
    private readonly Func<DiscoveredAgent, Task<byte[]?>> _load;
    private readonly List<(string Machine, LocationFix[] Fixes, string Error)> _data = [];
    private bool _busy;

    public LocationPage(Func<List<DiscoveredAgent>> targets, Func<DiscoveredAgent, Task<byte[]?>> load)
    {
        (_targets, _load) = (targets, load);
        BackColor = Theme.Surface;
        var bar = Ui.Bar();
        bar.Controls.Add(Ui.Button("Lấy vị trí", async () => await ReloadAsync(), Theme.Kind.Primary));
        bar.Controls.Add(Ui.Button("Mở bản đồ", OpenMap, width: 130));
        bar.Controls.Add(_all);
        bar.Controls.Add(_auto);
        _all.CheckedChanged += (_, _) => Fill();
        _auto.CheckedChanged += (_, _) => _timer.Enabled = _auto.Checked;
        _timer.Tick += async (_, _) => await ReloadAsync();
        _table.DoubleClick += (_, _) => OpenMap();
        Controls.Add(_table);
        Controls.Add(bar);
        Controls.Add(new Label
        {
            Dock = DockStyle.Bottom, Height = 44, ForeColor = Theme.Muted, Padding = new Padding(8, 4, 8, 0),
            Text = "Tick các tablet rồi bấm Lấy vị trí; bấm đúp một dòng để mở bản đồ. Tablet tự ghi 10 phút một lần, kể cả khi ra ngoài mạng, và gửi về khi kết nối lại. Máy Windows không có chức năng này.",
        });
    }

    private async Task ReloadAsync()
    {
        if (_busy) return;
        _busy = true;
        try
        {
            var targets = _targets();
            var results = await Task.WhenAll(targets.Select(async agent =>
            {
                try
                {
                    var fixes = JsonSerializer.Deserialize<LocationFix[]>(await _load(agent) ?? "[]"u8) ?? [];
                    return (agent.Name, Fixes: fixes.Where(f => f.IsValid).OrderByDescending(f => f.Time).ToArray(), Error: "");
                }
                catch (Exception e) { return (agent.Name, Fixes: Array.Empty<LocationFix>(), Error: e.Message); }
            }));
            _data.Clear();
            _data.AddRange(results);
            Fill();
        }
        catch (InvalidOperationException e)
        {
            _data.Clear();
            _data.Add(("", [], e.Message));
            Fill();
        }
        finally { _busy = false; }
    }

    private void Fill()
    {
        _table.BeginUpdate();
        _table.Items.Clear();
        foreach (var (machine, fixes, error) in _data)
        {
            if (fixes.Length == 0)
                _table.Items.Add(new ListViewItem([machine, "-", "-", "-", error.Length > 0 ? error : "Chưa ghi được vị trí nào"]));
            foreach (var fix in fixes.Take(_all.Checked ? int.MaxValue : 1))
                _table.Items.Add(new ListViewItem([machine, fix.Time.ToString("dd/MM/yyyy HH:mm"), fix.Coordinates, $"{fix.AccuracyMeters} m", ""]) { Tag = fix });
        }
        _table.EndUpdate();
    }

    private void OpenMap()
    {
        var fix = _table.SelectedItems.Count > 0 ? _table.SelectedItems[0].Tag as LocationFix
            : _table.Items.Count == 1 ? _table.Items[0].Tag as LocationFix : null;
        if (fix == null) return;
        try { Process.Start(new ProcessStartInfo(fix.MapUrl) { UseShellExecute = true })?.Dispose(); }
        catch (System.ComponentModel.Win32Exception e) { MessageBox.Show(e.Message, "Không mở được trình duyệt"); }
    }

    protected override void Dispose(bool disposing)
    {
        if (disposing) _timer.Dispose();
        base.Dispose(disposing);
    }
}
