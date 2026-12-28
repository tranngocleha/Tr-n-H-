using LanAdmin.Core;

namespace LanAdmin.Console;

/// <summary>Hộp thoại đăng nhập, đặt mật khẩu lần đầu và đổi mật khẩu.</summary>
internal static class LoginForm
{
    private const int MaxAttempts = 5;

    public static readonly string CredentialPath = Path.Combine(
        Environment.GetFolderPath(Environment.SpecialFolder.LocalApplicationData), "LanAdmin", "console.json");

    /// <summary>Gọi khi mở ứng dụng.</summary>
    /// <returns>Mật khẩu, hoặc null nếu người dùng đóng hộp thoại hay nhập sai quá nhiều lần.</returns>
    public static string? SignIn()
    {
        var saved = ConsoleLogin.Load(CredentialPath);
        if (saved == null) return SetNew(null, "Đặt mật khẩu quản trị");

        var attempts = 0;
        return Ask(null, "Đăng nhập LanAdmin", "Nhập mật khẩu để mở bảng điều khiển.", ["Mật khẩu"], (values, form) =>
        {
            if (saved.Verify(values[0])) return values[0];
            if (++attempts >= MaxAttempts) form.DialogResult = DialogResult.Cancel;
            else
            {
                Thread.Sleep(1000 * attempts); // Làm chậm việc đoán mật khẩu.
                MessageBox.Show(form, $"Sai mật khẩu. Còn {MaxAttempts - attempts} lần.", form.Text);
            }
            return null;
        });
    }

    /// <returns>Mật khẩu mới, hoặc null nếu bấm Hủy.</returns>
    public static string? Change(IWin32Window owner)
    {
        var saved = ConsoleLogin.Load(CredentialPath);
        string? old = null;
        if (saved != null)
        {
            old = Ask(owner, "Đổi mật khẩu", "Nhập mật khẩu hiện tại.", ["Mật khẩu hiện tại"], (values, form) =>
            {
                if (saved.Verify(values[0])) return values[0];
                Thread.Sleep(1000);
                MessageBox.Show(form, "Sai mật khẩu.", form.Text);
                return null;
            });
            if (old == null) return null;
        }
        return SetNew(owner, "Đổi mật khẩu");
    }

    private static string? SetNew(IWin32Window? owner, string title) => Ask(owner, title,
        $"Ít nhất {Auth.MinPasswordLength} ký tự. Phải trùng mật khẩu quản trị đã đặt trên các máy được quản lý.",
        ["Mật khẩu mới", "Nhập lại mật khẩu"], (values, form) =>
        {
            if (values[0] != values[1]) MessageBox.Show(form, "Hai lần nhập không giống nhau.", form.Text);
            else
            {
                try
                {
                    ConsoleLogin.Save(CredentialPath, values[0]);
                    return values[0];
                }
                catch (Exception e) when (e is ArgumentException or IOException or UnauthorizedAccessException)
                {
                    MessageBox.Show(form, e.Message, form.Text);
                }
            }
            return null;
        });

    private static string? Ask(IWin32Window? owner, string title, string message, string[] fields, Func<string[], Form, string?> accept)
    {
        using var form = new Form
        {
            Text = title, Font = new Font("Segoe UI", 10F), BackColor = Theme.Window, ForeColor = Theme.Text,
            AutoScaleDimensions = new SizeF(96, 96), AutoScaleMode = AutoScaleMode.Dpi,
            FormBorderStyle = FormBorderStyle.FixedDialog, MaximizeBox = false, MinimizeBox = false,
            ClientSize = new Size(380, 160 + fields.Length * 62),
            StartPosition = owner == null ? FormStartPosition.CenterScreen : FormStartPosition.CenterParent,
            ShowInTaskbar = owner == null,
        };
        var layout = new FlowLayoutPanel { Dock = DockStyle.Fill, FlowDirection = FlowDirection.TopDown, WrapContents = false, Padding = new Padding(18, 12, 18, 12) };
        layout.Controls.Add(new Label { Text = message, AutoSize = true, MaximumSize = new Size(340, 0), Margin = new Padding(3, 0, 3, 8) });
        var boxes = fields.Select(field =>
        {
            layout.Controls.Add(new Label { Text = field, AutoSize = true, ForeColor = Theme.Muted });
            var box = new TextBox { UseSystemPasswordChar = true, Width = 336 };
            layout.Controls.Add(box);
            return box;
        }).ToArray();
        var ok = new FlatButton { Text = "Đồng ý", Kind = Theme.Kind.Primary, Size = new Size(336, 36), Margin = new Padding(3, 12, 3, 3) };
        layout.Controls.Add(ok);
        layout.Controls.Add(new Label { Text = Branding.Copyright, Width = 336, Height = 22, TextAlign = ContentAlignment.BottomCenter, ForeColor = Theme.Muted, Font = new Font("Segoe UI", 8.5F) });

        string? result = null;
        ok.Click += (_, _) =>
        {
            result = accept([.. boxes.Select(b => b.Text)], form);
            if (result != null) form.DialogResult = DialogResult.OK;
        };
        form.Controls.Add(layout);
        form.AcceptButton = ok;
        form.Shown += (_, _) => { form.Activate(); boxes[0].Focus(); };
        return form.ShowDialog(owner) == DialogResult.OK ? result : null;
    }
}
