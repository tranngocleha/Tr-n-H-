using System.Text.Json;
using LanAdmin.Core;

namespace LanAdmin.Console;

/// <summary>Cảnh báo gửi file và cài đặt ứng dụng chỉ được chat.</summary>
internal sealed class AlertsPage : Panel
{
    private readonly ListView _table = Ui.Table(("Máy", 160), ("Thời điểm", 130), ("Cảnh báo", 170), ("Ứng dụng", 120), ("Chi tiết", 420));
    private readonly Label _note = new() { Dock = DockStyle.Bottom, Height = 44, ForeColor = Theme.Muted, Padding = new Padding(8, 4, 8, 0) };
    private readonly Func<List<DiscoveredAgent>> _targets;
    private readonly Func<IEnumerable<DiscoveredAgent>> _alerting;
    private readonly Func<DiscoveredAgent, Command, string?, Task<byte[]?>> _send;
    private readonly Dictionary<string, (DiscoveredAgent Agent, FileAlert[] Alerts, string Error)> _rows = [];
    private bool _busy;

    private const string Help = "Nhận biết: mở hộp chọn file trong ứng dụng chat/trình duyệt, chép file ra USB. Không bắt được kéo thả file vào cửa sổ. Chỉ máy Windows.";

    public AlertsPage(Func<List<DiscoveredAgent>> targets, Func<IEnumerable<DiscoveredAgent>> alerting,
        Func<DiscoveredAgent, Command, string?, Task<byte[]?>> send)
    {
        (_targets, _alerting, _send) = (targets, alerting, send);
        BackColor = Theme.Surface;
        _note.Text = Help;
        var bar = Ui.Bar();
        bar.Controls.Add(Ui.Button("Làm mới", async () => await ReloadAsync(), Theme.Kind.Primary, 100));
        bar.Controls.Add(Ui.Button("Ứng dụng chỉ cho chat...", async () => await EditChatOnlyAsync(), width: 210));
        Controls.Add(_table);
        Controls.Add(bar);
        Controls.Add(_note);
    }

    /// <summary>Đọc các máy có cảnh báo, các máy đã tick và các máy đã hiện trong bảng.</summary>
    public async Task ReloadAsync()
    {
        List<DiscoveredAgent> selected;
        try { selected = _targets(); }
        catch (InvalidOperationException) { selected = []; }
        var agents = _alerting().Concat(selected).Concat(_rows.Values.Select(r => r.Agent)).DistinctBy(a => a.Address).ToList();
        if (_busy || agents.Count == 0) return;
        _busy = true;
        try
        {
            var results = await Task.WhenAll(agents.Select(async agent =>
            {
                try
                {
                    var data = await _send(agent, Command.GetAlerts, null);
                    return (Agent: agent, Alerts: JsonSerializer.Deserialize<FileAlert[]>(data ?? "[]"u8) ?? [], Error: "");
                }
                catch (Exception e) { return (Agent: agent, Alerts: Array.Empty<FileAlert>(), Error: e.Message); }
            }));
            foreach (var row in results) _rows[row.Agent.Address] = row;
            Fill();
        }
        finally { _busy = false; }
    }

    private void Fill()
    {
        _table.BeginUpdate();
        _table.Items.Clear();
        _table.Items.AddRange([.. _rows.Values.SelectMany(r => r.Alerts.Select(a => (r.Agent.Name, Alert: a)))
            .OrderByDescending(r => r.Alert.Time).Take(2000)
            .Select(r => new ListViewItem([r.Name, r.Alert.Time.ToString("dd/MM HH:mm:ss"), r.Alert.Kind, r.Alert.App, r.Alert.Detail])
                { ToolTipText = r.Alert.Detail })]);
        _table.EndUpdate();
        var errors = _rows.Values.Where(r => r.Error.Length > 0).Select(r => $"{r.Agent.Name}: {r.Error}").ToList();
        _note.Text = errors.Count == 0 ? Help : string.Join("; ", errors);
    }

    /// <summary>Lấy danh sách của máy đầu tiên để sửa, rồi áp cho mọi máy đang chọn.</summary>
    private async Task EditChatOnlyAsync()
    {
        try
        {
            var targets = _targets();
            var current = JsonSerializer.Deserialize<ChatOnly>(await _send(targets[0], Command.GetChatOnly, null) ?? "null"u8) ?? ChatOnly.None;
            if (Edit(current, targets.Count) is not { } wanted) return;
            var errors = await Task.WhenAll(targets.Select(async agent =>
            {
                try { await _send(agent, Command.SetChatOnly, JsonSerializer.Serialize(wanted)); return null; }
                catch (Exception e) { return $"{agent.Name}: {e.Message}"; }
            }));
            _note.Text = errors.All(e => e == null) ? $"Đã áp dụng cho {targets.Count} máy." : string.Join("; ", errors.OfType<string>());
        }
        catch (Exception e) { _note.Text = e.Message; }
    }

    private ChatOnly? Edit(ChatOnly current, int machines)
    {
        using var form = new Form
        {
            Text = "Ứng dụng chỉ cho chat, không cho gửi file", ClientSize = new Size(480, 340), MinimizeBox = false,
            StartPosition = FormStartPosition.CenterParent, AutoScaleMode = AutoScaleMode.Dpi, Font = Theme.Font(9.5F),
        };
        var apps = new TextBox
        {
            Multiline = true, Dock = DockStyle.Fill, AcceptsReturn = true, ScrollBars = ScrollBars.Vertical,
            Text = string.Join(Environment.NewLine, current.Apps), PlaceholderText = "Zalo.exe",
        };
        var note = new Label
        {
            Dock = DockStyle.Top, Height = 84, Padding = new Padding(8),
            Text = "Mỗi dòng một tên tiến trình, ví dụ Zalo.exe, Telegram.exe. Nút đính kèm và dán file sẽ bị chặn; kéo thả file thì không chặn được. Thêm chrome.exe sẽ chặn mọi lần chọn file trong Chrome.",
        };
        var apply = new Button { Text = $"Áp dụng cho {machines} máy", Dock = DockStyle.Bottom, Height = 34 };
        ChatOnly? result = null;
        apply.Click += (_, _) =>
        {
            try
            {
                result = ChatOnly.Create(apps.Lines);
                form.DialogResult = DialogResult.OK;
            }
            catch (ArgumentException e) { MessageBox.Show(form, e.Message, form.Text); }
        };
        form.Controls.Add(apps);
        form.Controls.Add(note);
        form.Controls.Add(apply);
        return form.ShowDialog(FindForm()) == DialogResult.OK ? result : null;
    }
}
