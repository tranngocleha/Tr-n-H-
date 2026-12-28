using System.Text.Json;
using LanAdmin.Core;

namespace LanAdmin.Console;

/// <summary>Khóa cài ứng dụng trên tablet và duyệt yêu cầu xin cài.</summary>
internal sealed class InstallPage : Panel
{
    private readonly ListView _table = Ui.Table(("Máy", 170), ("Khóa cài đặt", 110), ("Xin cài", 250), ("Gửi lúc", 130), ("Trạng thái", 240));
    private readonly Label _note = new() { Dock = DockStyle.Bottom, Height = 44, ForeColor = Theme.Muted, Padding = new Padding(8, 4, 8, 0) };
    private readonly Func<List<DiscoveredAgent>> _targets;
    private readonly Func<IEnumerable<DiscoveredAgent>> _waiting;
    private readonly Func<DiscoveredAgent, Command, string?, Task<byte[]?>> _send;
    private readonly Dictionary<string, (DiscoveredAgent Agent, InstallState? State, string Error)> _rows = [];
    private bool _busy;

    private const string Help = "Tablet xin cài sẽ tự hiện ở đây. Duyệt: tablet cài được 1 ứng dụng từ CH Play trong 10 phút. Muốn cập nhật LanAdmin Agent thì Mở khóa trước.";

    public InstallPage(Func<List<DiscoveredAgent>> targets, Func<IEnumerable<DiscoveredAgent>> waiting,
        Func<DiscoveredAgent, Command, string?, Task<byte[]?>> send)
    {
        (_targets, _waiting, _send) = (targets, waiting, send);
        BackColor = Theme.Surface;
        _note.Text = Help;
        var bar = Ui.Bar();
        bar.Controls.Add(Ui.Button("Làm mới", async () => await ReloadAsync(), width: 100));
        bar.Controls.Add(Ui.Button("Duyệt", async () => await DecideAsync(true), Theme.Kind.Primary, 100));
        bar.Controls.Add(Ui.Button("Từ chối", async () => await DecideAsync(false), Theme.Kind.Danger, 100));
        bar.Controls.Add(Ui.Button("Khóa cài đặt", async () => await LockAsync(true), width: 130));
        bar.Controls.Add(Ui.Button("Mở khóa", async () => await LockAsync(false), width: 100));
        Controls.Add(_table);
        Controls.Add(bar);
        Controls.Add(_note);
    }

    /// <summary>Đọc các máy đang chờ duyệt, các máy đã tick và các máy đã hiện trong bảng.</summary>
    public async Task ReloadAsync()
    {
        List<DiscoveredAgent> selected;
        try { selected = _targets(); }
        catch (InvalidOperationException) { selected = []; }
        var agents = _waiting().Concat(selected).Concat(_rows.Values.Select(r => r.Agent)).DistinctBy(a => a.Address).ToList();
        if (_busy || agents.Count == 0) return;
        _busy = true;
        try
        {
            var results = await Task.WhenAll(agents.Select(ReadAsync));
            foreach (var row in results) _rows[row.Agent.Address] = row;
            Fill();
        }
        finally { _busy = false; }
    }

    private async Task<(DiscoveredAgent Agent, InstallState? State, string Error)> ReadAsync(DiscoveredAgent agent)
    {
        try
        {
            var data = await _send(agent, Command.GetInstalls, null);
            return (agent, JsonSerializer.Deserialize<InstallState>(data ?? "null"u8), "");
        }
        catch (Exception e) { return (agent, null, e.Message); }
    }

    private void Fill()
    {
        var selected = _table.SelectedItems.Cast<ListViewItem>().Select(i => i.Name).ToHashSet();
        _table.BeginUpdate();
        _table.Items.Clear();
        foreach (var (agent, state, error) in _rows.Values.OrderByDescending(r => r.State?.Request?.Status == "pending").ThenBy(r => r.Agent.Name))
        {
            var request = state?.Request;
            var status = request?.Status switch
            {
                "pending" => "CHỜ DUYỆT",
                "approved" => "Đã duyệt, đang chờ cài",
                "denied" => "Đã từ chối",
                "installed" => $"Đã cài: {state!.Installed}",
                "expired" => "Hết thời gian duyệt",
                _ => error.Length > 0 ? error : "-",
            };
            var item = new ListViewItem([agent.Name, state == null ? "-" : state.Locked ? "Đang khóa" : "Không",
                request?.Text ?? "-", request?.Time.ToString("dd/MM HH:mm") ?? "-", status])
                { Name = agent.Address, Tag = request?.Id, ToolTipText = request?.Text };
            _table.Items.Add(item);
            item.Selected = selected.Contains(agent.Address);
        }
        _table.EndUpdate();
    }

    /// <summary>Duyệt đúng yêu cầu đang hiện trên dòng được chọn (kèm mã yêu cầu).</summary>
    private async Task DecideAsync(bool approve)
    {
        var chosen = _table.SelectedItems.Cast<ListViewItem>().Where(i => i.Tag != null)
            .Select(i => (_rows[i.Name].Agent, Id: (string)i.Tag!)).ToList();
        if (chosen.Count == 0) { _note.Text = "Hãy bấm chọn dòng có yêu cầu chờ duyệt."; return; }
        await ActAsync(chosen.Select(c => (c.Agent, Command.DecideInstall, $"{c.Id}|{(approve ? 1 : 0)}")));
    }

    private async Task LockAsync(bool on)
    {
        try { await ActAsync(_targets().Select(a => (a, Command.SetInstallLock, on ? "1" : "0"))); }
        catch (InvalidOperationException e) { _note.Text = e.Message; }
    }

    private async Task ActAsync(IEnumerable<(DiscoveredAgent Agent, Command Command, string Text)> actions)
    {
        var list = actions.ToList();
        var errors = await Task.WhenAll(list.Select(async a =>
        {
            try { await _send(a.Agent, a.Command, a.Text); return null; }
            catch (Exception e) { return $"{a.Agent.Name}: {e.Message}"; }
        }));
        _note.Text = errors.All(e => e == null) ? Help : string.Join("; ", errors.OfType<string>());
        foreach (var row in await Task.WhenAll(list.Select(a => ReadAsync(a.Agent)))) _rows[row.Agent.Address] = row;
        Fill();
    }
}
