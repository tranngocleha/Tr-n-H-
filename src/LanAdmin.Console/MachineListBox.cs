using LanAdmin.Core;

namespace LanAdmin.Console;

internal sealed class MachineRow(DiscoveredAgent agent)
{
    public DiscoveredAgent Agent { get; set; } = agent;
    public bool? Online { get; set; }
    public override string ToString() => Agent.Name;
}

/// <summary>Danh sách máy, mỗi máy là một thẻ. Chọn nhiều bằng Ctrl hoặc Shift.</summary>
internal sealed class MachineListBox : ListBox
{
    private const int RowHeight = 64;

    public MachineListBox()
    {
        DrawMode = DrawMode.OwnerDrawFixed;
        SelectionMode = SelectionMode.MultiExtended;
        BorderStyle = BorderStyle.None;
        IntegralHeight = false;
        BackColor = Theme.Surface;
        ItemHeight = RowHeight;
    }

    protected override void OnHandleCreated(EventArgs e)
    {
        base.OnHandleCreated(e);
        ItemHeight = Math.Min(255, RowHeight * DeviceDpi / 96);
    }

    public MachineRow? Find(string address) => Items.Cast<MachineRow>().FirstOrDefault(r => r.Agent.Address == address);

    protected override void OnDrawItem(DrawItemEventArgs e)
    {
        using (var clear = new SolidBrush(BackColor)) e.Graphics.FillRectangle(clear, e.Bounds);
        if (e.Index < 0 || e.Index >= Items.Count) return;
        var row = (MachineRow)Items[e.Index];
        var s = DeviceDpi / 96f;
        var selected = (e.State & DrawItemState.Selected) != 0;
        var card = new RectangleF(e.Bounds.X + 1, e.Bounds.Y + 3 * s, e.Bounds.Width - 3, e.Bounds.Height - 6 * s);
        Theme.Fill(e.Graphics, card, 10 * s, selected ? Theme.AccentSoft : Theme.Surface, selected ? Theme.Accent : Theme.Border);

        var color = row.Online == false ? Theme.Muted : Theme.Accent;
        var avatar = new RectangleF(card.X + 10 * s, card.Y + (card.Height - 36 * s) / 2, 36 * s, 36 * s);
        Theme.Fill(e.Graphics, avatar, 9 * s, selected ? Theme.Surface : Theme.AccentSoft);
        Icons.Draw(e.Graphics, Symbol.Monitor, RectangleF.Inflate(avatar, -8 * s, -8 * s), color);

        var left = (int)(card.X + 56 * s);
        var width = (int)(card.Right - left - 8 * s);
        using var name = Theme.Font(10.5F, bold: true);
        using var small = Theme.Font(8.5F);
        var flags = TextFormatFlags.Left | TextFormatFlags.EndEllipsis | TextFormatFlags.NoPrefix;
        TextRenderer.DrawText(e.Graphics, row.Agent.Name, name, new Rectangle(left, (int)(card.Y + 9 * s), width, (int)(20 * s)), Theme.Text, flags);
        var (state, dot) = row.Online switch
        {
            true => ("Trực tuyến", Theme.Online),
            false => ("Mất kết nối", Theme.Muted),
            null => ("Thêm tay", Color.FromArgb(217, 119, 6)),
        };
        using (var brush = new SolidBrush(dot)) e.Graphics.FillEllipse(brush, left + 3 * s, card.Y + 36 * s, 7 * s, 7 * s);
        TextRenderer.DrawText(e.Graphics, $"{state}  ·  {row.Agent.Address}", small,
            new Rectangle(left + (int)(13 * s), (int)(card.Y + 31 * s), width - (int)(13 * s), (int)(18 * s)), Theme.Muted, flags);
    }
}
