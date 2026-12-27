using LanAdmin.Core;

namespace LanAdmin.Agent;

internal static class SetupForm
{
    public static string? AskPassword()
    {
        using var form = new Form
        {
            Text = "Cài đặt LanAdmin Agent", ClientSize = new Size(420, 190), StartPosition = FormStartPosition.CenterScreen,
            FormBorderStyle = FormBorderStyle.FixedDialog, MaximizeBox = false, MinimizeBox = false, AutoScaleMode = AutoScaleMode.Dpi,
        };
        var label = new Label { Text = $"Đặt mật khẩu quản trị (ít nhất {Auth.MinPasswordLength} ký tự):", Bounds = new(16, 16, 390, 24) };
        var first = new TextBox { Bounds = new(16, 44, 388, 28), UseSystemPasswordChar = true };
        var second = new TextBox { Bounds = new(16, 80, 388, 28), UseSystemPasswordChar = true, PlaceholderText = "Nhập lại" };
        var ok = new Button { Text = "Lưu", Bounds = new(304, 136, 100, 34) };
        ok.Click += (_, _) =>
        {
            if (first.Text.Length < Auth.MinPasswordLength) MessageBox.Show("Mật khẩu quá ngắn.");
            else if (first.Text != second.Text) MessageBox.Show("Hai lần nhập không khớp.");
            else form.DialogResult = DialogResult.OK;
        };
        form.Controls.AddRange([label, first, second, ok]);
        form.AcceptButton = ok;
        return form.ShowDialog() == DialogResult.OK ? first.Text : null;
    }
}
