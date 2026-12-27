namespace LanAdmin.Console;

/// <summary>Chọn chế độ khởi động lại; cũng là bước xác nhận.</summary>
internal static class RestartForm
{
    private static readonly (string Text, int Seconds)[] Modes =
    [
        ("Sau 30 giây (khuyên dùng)", 30),
        ("Sau 1 phút", 60),
        ("Sau 5 phút", 300),
        ("Ngay lập tức - mất việc chưa lưu", 0),
    ];

    /// <returns>Số giây chờ, hoặc null nếu bấm Hủy.</returns>
    public static int? Ask(IWin32Window owner, int machines)
    {
        using var form = new Form
        {
            Text = "Khởi động lại từ xa", Font = new Font("Segoe UI", 10F),
            AutoScaleDimensions = new SizeF(96, 96), AutoScaleMode = AutoScaleMode.Dpi,
            FormBorderStyle = FormBorderStyle.FixedDialog, MaximizeBox = false, MinimizeBox = false,
            ClientSize = new Size(360, 170), StartPosition = FormStartPosition.CenterParent,
        };
        var mode = new ComboBox { DropDownStyle = ComboBoxStyle.DropDownList, Width = 320 };
        mode.Items.AddRange([.. Modes.Select(m => (object)m.Text)]);
        mode.SelectedIndex = 0;
        var ok = new FlatButton { Text = "Khởi động lại", Kind = Theme.Kind.Danger, Look = ButtonLook.Outline, Size = new Size(160, 34), DialogResult = DialogResult.OK };
        var cancel = new FlatButton { Text = "Hủy", Look = ButtonLook.Outline, Size = new Size(100, 34), DialogResult = DialogResult.Cancel };
        var buttons = new FlowLayoutPanel { AutoSize = true, Margin = new Padding(0, 18, 0, 0) };
        buttons.Controls.Add(ok);
        buttons.Controls.Add(cancel);
        var layout = new FlowLayoutPanel { Dock = DockStyle.Fill, FlowDirection = FlowDirection.TopDown, Padding = new Padding(18, 14, 18, 14) };
        layout.Controls.Add(new Label { Text = $"Khởi động lại {machines} máy đã chọn:", AutoSize = true, Margin = new Padding(3, 0, 3, 8) });
        layout.Controls.Add(mode);
        layout.Controls.Add(buttons);
        form.Controls.Add(layout);
        form.CancelButton = cancel; // Không đặt AcceptButton: tránh lỡ bấm Enter.
        return form.ShowDialog(owner) == DialogResult.OK ? Modes[mode.SelectedIndex].Seconds : null;
    }
}
