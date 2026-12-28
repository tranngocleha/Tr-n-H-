namespace LanAdmin.Agent;

/// <summary>Che đen mọi màn hình kèm thông báo, để người dùng tạm dừng làm việc và chú ý.</summary>
internal sealed class BlankScreen : IDisposable
{
    private readonly List<Form> _forms = [];
    private readonly System.Windows.Forms.Timer _keepOnTop = new() { Interval = 500 };

    public BlankScreen()
    {
        foreach (var screen in Screen.AllScreens)
        {
            var form = new CoverForm { Bounds = screen.Bounds };
            form.Controls.Add(new Label
            {
                Dock = DockStyle.Fill, TextAlign = ContentAlignment.MiddleCenter, ForeColor = Color.White,
                Font = new Font("Segoe UI", 22F), Text = "Quản trị viên đang tạm khóa màn hình.\nVui lòng chờ.",
            });
            _forms.Add(form);
            form.Show();
        }
        _keepOnTop.Tick += (_, _) => { foreach (var form in _forms) { form.TopMost = true; form.Activate(); } };
        _keepOnTop.Start();
    }

    public void Dispose()
    {
        _keepOnTop.Dispose();
        foreach (var form in _forms) form.Dispose(); // Dispose không đi qua FormClosing.
        _forms.Clear();
    }

    private sealed class CoverForm : Form
    {
        public CoverForm()
        {
            FormBorderStyle = FormBorderStyle.None;
            StartPosition = FormStartPosition.Manual;
            BackColor = Color.Black;
            ShowInTaskbar = false;
            TopMost = true;
        }

        // Chặn Alt+F4.
        protected override void OnFormClosing(FormClosingEventArgs e)
        {
            if (e.CloseReason == CloseReason.UserClosing) e.Cancel = true;
            base.OnFormClosing(e);
        }
    }
}
