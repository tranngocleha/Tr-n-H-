using LanAdmin.Core;

namespace LanAdmin.Console;

/// <summary>Khai báo các đơn vị và máy thêm tay.</summary>
internal static class UnitsForm
{
    /// <returns>Cấu hình mới, hoặc null nếu bấm Hủy.</returns>
    public static Network? Edit(IWin32Window owner, Network current)
    {
        using var form = new Form
        {
            Text = "Đơn vị và máy ở mạng khác (qua VPN)", ClientSize = new Size(560, 540), MinimizeBox = false,
            StartPosition = FormStartPosition.CenterParent, AutoScaleMode = AutoScaleMode.Dpi, Font = Theme.Font(9.5F),
        };
        var units = Box(current.Units.Select(u => $"{u.Name} = {u.Range}"));
        units.PlaceholderText = "Chi nhánh A = 192.168.10.0/24";
        var machines = Box(current.Machines);
        var ignored = Box(current.Ignored);
        var table = new TableLayoutPanel { Dock = DockStyle.Fill, ColumnCount = 1, RowCount = 6, Padding = new Padding(8) };
        table.RowStyles.Add(new RowStyle(SizeType.AutoSize));
        table.RowStyles.Add(new RowStyle(SizeType.Percent, 45));
        table.RowStyles.Add(new RowStyle(SizeType.AutoSize));
        table.RowStyles.Add(new RowStyle(SizeType.Percent, 30));
        table.RowStyles.Add(new RowStyle(SizeType.AutoSize));
        table.RowStyles.Add(new RowStyle(SizeType.Percent, 25));
        table.Controls.Add(new Label { AutoSize = true, Text = "Mỗi dòng: Tên đơn vị = dải IP (192.168.10.0/24 hoặc 192.168.10.1-254)" }, 0, 0);
        table.Controls.Add(units, 0, 1);
        table.Controls.Add(new Label { AutoSize = true, Text = "Máy thêm tay (mỗi dòng một địa chỉ IP)" }, 0, 2);
        table.Controls.Add(machines, 0, 3);
        table.Controls.Add(new Label { AutoSize = true, Text = "Máy đã xóa khỏi giám sát (xóa dòng để khôi phục)" }, 0, 4);
        table.Controls.Add(ignored, 0, 5);
        var save = new Button { Text = "Lưu", Dock = DockStyle.Bottom, Height = 34 };
        Network? result = null;
        save.Click += (_, _) =>
        {
            try
            {
                result = Network.Create(Network.ParseLines(units.Lines), machines.Lines, current.Names) with
                {
                    Ignored = [.. ignored.Lines.Select(l => l.Trim()).Where(l => l.Length > 0)],
                };
                form.DialogResult = DialogResult.OK;
            }
            catch (ArgumentException e) { MessageBox.Show(form, e.Message, form.Text); }
        };
        form.Controls.Add(table);
        form.Controls.Add(save);
        return form.ShowDialog(owner) == DialogResult.OK ? result : null;
    }

    private static TextBox Box(IEnumerable<string> lines) => new()
    {
        Multiline = true, Dock = DockStyle.Fill, AcceptsReturn = true, ScrollBars = ScrollBars.Vertical,
        Text = string.Join(Environment.NewLine, lines),
    };
}
