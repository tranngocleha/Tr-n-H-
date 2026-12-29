using LanAdmin.Core;

namespace LanAdmin.Console;

/// <summary>Danh sách máy bên trái: tick để chọn nhiều máy, ô tìm lọc theo tên hoặc IP.</summary>
internal sealed class MachinePanel : Panel
{
    private readonly ListView _list = new()
    {
        Dock = DockStyle.Fill, View = View.Details, CheckBoxes = true, FullRowSelect = true, HideSelection = false,
        MultiSelect = false, HeaderStyle = ColumnHeaderStyle.None, BorderStyle = BorderStyle.None,
    };
    private readonly TextBox _search = new() { Dock = DockStyle.Fill, PlaceholderText = "Tìm theo tên, IP", BorderStyle = BorderStyle.FixedSingle };
    private readonly Label _count = new() { Dock = DockStyle.Bottom, Height = 26, ForeColor = Theme.Muted, TextAlign = ContentAlignment.MiddleLeft };
    private readonly ComboBox _unit = new() { Dock = DockStyle.Top, DropDownStyle = ComboBoxStyle.DropDownList, Visible = false };
    private Network _network = Network.Empty;
    private readonly Button _moved = new() { Dock = DockStyle.Bottom, Height = 34, Visible = false, FlatStyle = FlatStyle.Flat, ForeColor = Theme.Text, BackColor = Theme.AccentSoft };
    public event Action? ShowMoves;
    public event Action? RemoveRequested;
    private const string AllUnits = "Tất cả đơn vị";
    private const string OtherUnit = "Mạng nội bộ / khác";
    private readonly HashSet<string> _checked = [];
    private List<Machine> _machines = [];
    private bool _filling;

    /// <summary>Danh sách, bộ lọc hoặc lựa chọn thay đổi.</summary>
    public event Action? Changed;
    public event Action? HighlightChanged;

    public MachinePanel()
    {
        Dock = DockStyle.Left;
        Width = 260;
        BackColor = Theme.Surface;
        Padding = new Padding(8, 8, 4, 4);
        _list.Columns.Add("Máy", 230);

        var top = new TableLayoutPanel { Dock = DockStyle.Top, Height = 40, ColumnCount = 3 };
        top.ColumnStyles.Add(new ColumnStyle(SizeType.Absolute, 40));
        top.ColumnStyles.Add(new ColumnStyle(SizeType.Absolute, 40));
        top.ColumnStyles.Add(new ColumnStyle(SizeType.Percent, 100));
        top.Controls.Add(Toggle(Symbol.Check, "Chọn tất cả", true), 0, 0);
        top.Controls.Add(Toggle(Symbol.Cancel, "Bỏ chọn tất cả", false), 1, 0);
        _search.Margin = new Padding(3, 6, 0, 0);
        top.Controls.Add(_search, 2, 0);

        _search.TextChanged += (_, _) => Fill();
        _list.ItemChecked += (_, e) =>
        {
            if (_filling) return;
            if (e.Item.Checked) _checked.Add(e.Item.Name);
            else _checked.Remove(e.Item.Name);
            Count();
            Changed?.Invoke();
        };
        _list.SelectedIndexChanged += (_, _) =>
        {
            if (!_filling && _list.SelectedItems.Count > 0) HighlightChanged?.Invoke();
        };
        Controls.Add(_list);
        Controls.Add(_unit);
        Controls.Add(top);
        Controls.Add(_count);
        var remove = Ui.Button("Xóa máy đã tick", () => RemoveRequested?.Invoke(), Theme.Kind.Danger);
        remove.Dock = DockStyle.Bottom;
        Controls.Add(remove);
        Controls.Add(_moved);
        _moved.Click += (_, _) => ShowMoves?.Invoke();
        _unit.SelectedIndexChanged += (_, _) => { if (!_filling) Fill(); };
    }

    private Control Toggle(Symbol symbol, string tip, bool check)
    {
        var button = new FlatButton { Glyph = symbol, Look = ButtonLook.Outline, Size = new Size(34, 32) };
        new ToolTip().SetToolTip(button, tip);
        button.Click += (_, _) =>
        {
            foreach (ListViewItem item in _list.Items) item.Checked = check;
        };
        return button;
    }

    public void SetMoves(int count)
    {
        _moved.Text = $"{count} máy đổi IP - bấm để xem";
        _moved.Visible = count > 0;
    }

    public void Forget(string address) => _checked.Remove(address);

    /// <summary>Máy đổi địa chỉ vẫn giữ dấu tick.</summary>
    public void Retick(string old, string now)
    {
        if (_checked.Remove(old)) _checked.Add(now);
    }

    /// <summary>Đổi danh sách đơn vị: hiện ô lọc và chia nhóm khi có đơn vị.</summary>
    public void SetNetwork(Network network)
    {
        _network = network;
        var names = network.Units.Select(u => u.Name).Distinct().ToArray();
        _filling = true;
        var selected = _unit.SelectedItem as string;
        _unit.Items.Clear();
        _unit.Items.AddRange([AllUnits, .. names, OtherUnit]);
        _unit.SelectedIndex = Math.Max(0, _unit.Items.IndexOf(selected ?? AllUnits));
        _unit.Visible = names.Length > 0;
        _list.Items.Clear();
        _list.Groups.Clear();
        foreach (var name in (string[])[.. names, OtherUnit]) _list.Groups.Add(new ListViewGroup(name, name));
        _list.ShowGroups = names.Length > 0;
        _filling = false;
        Fill();
    }

    private string UnitOf(Machine machine) => _network.UnitOf(machine.Agent.Address) ?? OtherUnit;

    public void Update(IEnumerable<Machine> machines)
    {
        _machines = [.. machines.OrderBy(m => m.Agent.Name)];
        Fill();
    }

    /// <summary>Các máy khớp ô tìm.</summary>
    public IEnumerable<Machine> VisibleMachines => _machines.Where(Matches);

    public DiscoveredAgent? Highlighted =>
        _list.SelectedItems.Count > 0 ? (DiscoveredAgent)_list.SelectedItems[0].Tag! : null;

    /// <summary>Máy đã tick; nếu không tick máy nào thì máy đang bôi sáng.</summary>
    public List<DiscoveredAgent> Targets()
    {
        // Chỉ máy đang hiện: không để lệnh chạy lên máy của đơn vị khác đang bị ẩn.
        var checkedAgents = VisibleMachines.Where(m => _checked.Contains(m.Agent.Address)).Select(m => m.Agent).ToList();
        if (checkedAgents.Count > 0) return checkedAgents;
        return Highlighted is { } agent ? [agent] : throw new InvalidOperationException("Hãy tick hoặc bấm chọn máy trong danh sách.");
    }

    private bool Matches(Machine machine)
    {
        if (_network.Units.Length > 0 && _unit.SelectedItem is string unit && unit != AllUnits && UnitOf(machine) != unit) return false;
        var text = _search.Text.Trim();
        return text.Length == 0 || machine.Agent.Name.Contains(text, StringComparison.OrdinalIgnoreCase) || machine.Agent.Address.Contains(text);
    }

    /// <summary>Cập nhật tại chỗ để không mất dấu tick.</summary>
    private void Fill()
    {
        var now = DateTime.UtcNow;
        var shown = VisibleMachines.ToList();
        var keep = shown.Select(m => m.Agent.Address).ToHashSet();
        _filling = true;
        _list.BeginUpdate();
        foreach (var item in _list.Items.Cast<ListViewItem>().Where(i => !keep.Contains(i.Name)).ToList()) item.Remove();
        foreach (var machine in shown)
        {
            var agent = machine.Agent;
            var item = _list.Items[agent.Address] ?? _list.Items.Add(new ListViewItem(agent.Name) { Name = agent.Address });
            var online = machine.IsOnline(now);
            var text = agent.Name == agent.Address ? agent.Address : $"{agent.Name}  [{agent.Address}]";
            if (online == false) text += " - mất kết nối";
            if (item.Text != text) item.Text = text;
            item.Tag = agent;
            if (_list.ShowGroups) item.Group = _list.Groups[UnitOf(machine)];
            item.Checked = _checked.Contains(agent.Address);
            item.ForeColor = online == false ? Theme.Muted : Theme.Text;
        }
        _list.EndUpdate();
        _filling = false;
        Count();
        Changed?.Invoke();
    }

    private void Count() => _count.Text = $"{VisibleMachines.Count()} máy · đã tick {VisibleMachines.Count(m => _checked.Contains(m.Agent.Address))}";

    protected override void OnLayout(LayoutEventArgs e)
    {
        base.OnLayout(e);
        if (_list.Columns.Count > 0) _list.Columns[0].Width = Math.Max(100, _list.ClientSize.Width - 4);
    }
}
