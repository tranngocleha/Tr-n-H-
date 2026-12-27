using LanAdmin.Core;

namespace LanAdmin.Agent;

internal static class PasswordForm
{
    /// <summary>Đặt mật khẩu mới (nhập hai lần). Null nếu hủy.</summary>
    public static string? AskNew()
    {
        using var form = CreateForm("Cài đặt LanAdmin Agent", $"Đặt mật khẩu quản trị (ít nhất {Auth.MinPasswordLength} ký tự):", 190);
        var first = new TextBox { Bounds = new(16, 44, 388, 28), UseSystemPasswordChar = true };
        var second = new TextBox { Bounds = new(16, 80, 388, 28), UseSystemPasswordChar = true, PlaceholderText = "Nhập lại" };
        var ok = new Button { Text = "Lưu", Bounds = new(304, 136, 100, 34) };
        ok.Click += (_, _) =>
        {
            if (first.Text.Length < Auth.MinPasswordLength) MessageBox.Show("Mật khẩu quá ngắn.");
            else if (first.Text != second.Text) MessageBox.Show("Hai lần nhập không khớp.");
            else form.DialogResult = DialogResult.OK;
        };
        form.Controls.AddRange([first, second, ok]);
        form.AcceptButton = ok;
        return form.ShowDialog() == DialogResult.OK ? first.Text : null;
    }

    /// <summary>Hỏi mật khẩu trước một thao tác; true nếu nhập đúng.</summary>
    public static bool Confirm(AgentCredential credential, string action)
    {
        using var form = CreateForm("LanAdmin Agent", $"Nhập mật khẩu quản trị để {action}:", 140);
        var box = new TextBox { Bounds = new(16, 44, 388, 28), UseSystemPasswordChar = true };
        var ok = new Button { Text = "Đồng ý", Bounds = new(304, 88, 100, 34) };
        ok.Click += (_, _) =>
        {
            if (credential.Verify(box.Text)) form.DialogResult = DialogResult.OK;
            else { MessageBox.Show("Sai mật khẩu."); box.Clear(); box.Focus(); }
        };
        form.Controls.AddRange([box, ok]);
        form.AcceptButton = ok;
        return form.ShowDialog() == DialogResult.OK;
    }

    private static Form CreateForm(string title, string prompt, int height)
    {
        var form = new Form
        {
            Text = title, ClientSize = new Size(420, height), StartPosition = FormStartPosition.CenterScreen, TopMost = true,
            FormBorderStyle = FormBorderStyle.FixedDialog, MaximizeBox = false, MinimizeBox = false, AutoScaleMode = AutoScaleMode.Dpi,
        };
        form.Controls.Add(new Label { Text = prompt, Bounds = new(16, 16, 390, 24) });
        return form;
    }
}
