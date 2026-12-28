using System.Text.Json;
using LanAdmin.Core;

namespace LanAdmin.Console;

/// <summary>Ứng dụng và tiến trình đang chạy trên một máy.</summary>
internal sealed class ProcessesPage : Panel
{
    private readonly ListView _list = Ui.Table(("Tên tiến trình", 220), ("Cửa sổ đang mở", 420), ("Bộ nhớ", 90));
    private readonly Label _title = new() { AutoSize = true, ForeColor = Theme.Muted, Margin = new Padding(12, 9, 0, 0), Text = "Bấm chọn một máy ở bên trái" };
    private readonly CheckBox _onlyWindows = new() { Text = "Chỉ ứng dụng có cửa sổ", AutoSize = true, Margin = new Padding(12, 7, 0, 0) };
    private readonly Func<DiscoveredAgent?> _machine;
    private readonly Func<DiscoveredAgent, Command, string?, Task<byte[]?>> _send;
    private DiscoveredAgent? _shown;
    private ProcessEntry[] _entries = [];
    private int _request;

    public ProcessesPage(Func<DiscoveredAgent?> machine, Func<DiscoveredAgent, Command, string?, Task<byte[]?>> send)
    {
        (_machine, _send) = (machine, send);
        var bar = Ui.Bar();
        bar.Controls.Add(Ui.Button("Tải lại", async () => await ReloadAsync(), Theme.Kind.Primary));
        bar.Controls.Add(Ui.Button("Tắt tiến trình", async () => await KillAsync(), Theme.Kind.Danger, 150));
        bar.Controls.Add(_onlyWindows);
        bar.Controls.Add(_title);
        _onlyWindows.CheckedChanged += (_, _) => Fill();
        BackColor = Theme.Surface;
        Controls.Add(_list);
        Controls.Add(bar);
    }

    public async Task ReloadAsync()
    {
        var request = ++_request;
        if (_machine() is not { } machine) return;
        _title.Text = $"{machine.Name}: đang tải...";
        try
        {
            var data = await _send(machine, Command.GetProcesses, null);
            if (request != _request) return;
            _shown = machine;
            _entries = JsonSerializer.Deserialize<ProcessEntry[]>(data ?? "[]"u8) ?? [];
            _title.Text = $"{machine.Name}: {_entries.Length} tiến trình";
        }
        catch (Exception e)
        {
            if (request != _request) return;
            (_shown, _entries) = (null, []);
            _title.Text = $"{machine.Name}: {e.Message}";
        }
        Fill();
    }

    private void Fill()
    {
        _list.BeginUpdate();
        _list.Items.Clear();
        _list.Items.AddRange([.. _entries.Where(p => !_onlyWindows.Checked || p.Title.Length > 0)
            .OrderByDescending(p => p.Title.Length > 0).ThenBy(p => p.Name, StringComparer.OrdinalIgnoreCase)
            .Select(p => new ListViewItem([p.Name, p.Title, $"{p.MemoryMb} MB"]) { Tag = p })]);
        _list.EndUpdate();
    }

    private async Task KillAsync()
    {
        // Luôn tắt trên đúng máy mà danh sách đang hiện.
        if (_shown is not { } machine || _list.SelectedItems.Count == 0) return;
        var chosen = _list.SelectedItems.Cast<ListViewItem>().Select(i => (ProcessEntry)i.Tag!).ToList();
        var names = string.Join(", ", chosen.Select(p => p.Name).Distinct());
        if (MessageBox.Show($"Tắt {names} trên {machine.Name}? Dữ liệu chưa lưu sẽ mất.", "Xác nhận",
                MessageBoxButtons.YesNo, MessageBoxIcon.Warning) != DialogResult.Yes) return;
        try
        {
            foreach (var process in chosen) await _send(machine, Command.KillProcess, process.Id.ToString());
            await ReloadAsync();
        }
        catch (Exception e) { _title.Text = e.Message; }
    }
}
