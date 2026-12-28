using LanAdmin.Core;

namespace LanAdmin.Console;

internal static class BlockForm
{
    /// <returns>Danh sách mới, hoặc null nếu bấm Hủy.</returns>
    public static BlockList? Edit(IWin32Window owner, BlockList current, int machines)
    {
        using var form = new Form
        {
            Text = "Chặn website và ứng dụng", ClientSize = new Size(640, 420), MinimizeBox = false,
            StartPosition = FormStartPosition.CenterParent, AutoScaleMode = AutoScaleMode.Dpi, Font = Theme.Font(9.5F),
        };
        var sites = ListBox(current.Sites);
        var apps = ListBox(current.Apps);
        var table = new TableLayoutPanel { Dock = DockStyle.Fill, ColumnCount = 2, RowCount = 2, Padding = new Padding(6) };
        table.ColumnStyles.Add(new ColumnStyle(SizeType.Percent, 50));
        table.ColumnStyles.Add(new ColumnStyle(SizeType.Percent, 50));
        table.RowStyles.Add(new RowStyle(SizeType.AutoSize));
        table.RowStyles.Add(new RowStyle(SizeType.Percent, 100));
        table.Controls.Add(new Label { Text = "Website (mỗi dòng một, vd: facebook.com)", AutoSize = true }, 0, 0);
        table.Controls.Add(new Label { Text = "Ứng dụng (vd: zalo.exe; tablet: com.zing.zalo)", AutoSize = true }, 1, 0);
        table.Controls.Add(sites, 0, 1);
        table.Controls.Add(apps, 1, 1);

        var apply = new Button { Text = $"Áp dụng cho {machines} máy", AutoSize = true };
        var cancel = new Button { Text = "Hủy", AutoSize = true, DialogResult = DialogResult.Cancel };
        var buttons = new FlowLayoutPanel { Dock = DockStyle.Bottom, AutoSize = true, FlowDirection = FlowDirection.RightToLeft, Padding = new Padding(6) };
        buttons.Controls.Add(cancel);
        buttons.Controls.Add(apply);
        var note = new Label { Dock = DockStyle.Bottom, AutoSize = true, Padding = new Padding(9, 0, 9, 0), Text = "Danh sách này thay thế danh sách cũ trên máy. Xóa hết để bỏ chặn." };

        BlockList? result = null;
        apply.Click += (_, _) =>
        {
            try
            {
                result = BlockList.Create(sites.Lines, apps.Lines);
                form.DialogResult = DialogResult.OK;
            }
            catch (ArgumentException e) { MessageBox.Show(form, e.Message, form.Text); }
        };

        form.Controls.Add(table);
        form.Controls.Add(note);
        form.Controls.Add(buttons);
        form.CancelButton = cancel;
        return form.ShowDialog(owner) == DialogResult.OK ? result : null;
    }

    private static TextBox ListBox(string[] lines) => new()
    {
        Multiline = true, Dock = DockStyle.Fill, AcceptsReturn = true, ScrollBars = ScrollBars.Vertical,
        Text = string.Join(Environment.NewLine, lines),
    };
}
