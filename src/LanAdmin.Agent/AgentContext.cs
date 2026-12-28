using System.Diagnostics;
using System.Drawing.Imaging;
using System.Net;
using System.Runtime.InteropServices;
using LanAdmin.Core;

namespace LanAdmin.Agent;

/// <summary>Biểu tượng khay hệ thống + dải cảnh báo hiện suốt thời gian quản trị viên đang kết nối.</summary>
internal sealed class AgentContext : ApplicationContext, IAgentActions
{
    [DllImport("user32.dll", SetLastError = true)]
    private static extern bool LockWorkStation();

    private readonly AgentCredential _credential;
    private bool _asking;
    private BlankScreen? _blank;
    private readonly Control _ui = new();
    private readonly NotifyIcon _tray;
    private readonly Form _banner;
    private readonly Label _bannerText;
    private readonly List<string> _admins = [];
    private readonly AgentServer _server;
    private readonly CancellationTokenSource _stop = new();
    private readonly ActivityRecorder _activity = new();
    private readonly FileWatcher _files;

    public AgentContext(AgentCredential credential, IPAddress address)
    {
        _credential = credential;
        _ = _ui.Handle; // Tạo handle trên luồng giao diện để BeginInvoke dùng được.
        var menu = new ContextMenuStrip();
        if (Installation.IsCurrentProcess)
        {
            menu.Items.Add("Gỡ agent...", null, (_, _) => Installation.RunElevated("--uninstall"));
        }
        else
        {
            var autoStart = new ToolStripMenuItem("Tự khởi động cùng Windows") { Checked = AutoStart.Enabled };
            autoStart.Click += (_, _) => WithPassword("đổi tự khởi động", () =>
            {
                try
                {
                    AutoStart.Set(!autoStart.Checked);
                    autoStart.Checked = !autoStart.Checked;
                }
                catch (Exception e) when (e is IOException or UnauthorizedAccessException or System.Security.SecurityException)
                {
                    MessageBox.Show($"Không đổi được cài đặt: {e.Message}", "LanAdmin Agent");
                }
            });
            menu.Items.Add(autoStart);
            menu.Items.Add("Cài cố định, chặn gỡ (cần Administrator)...", null,
                (_, _) => WithPassword("cài cố định", () => Installation.RunElevated("--install")));
        }
        menu.Items.Add("Thoát agent...", null, (_, _) => WithPassword("thoát agent", ExitThread));
        menu.Items.Add(new ToolStripMenuItem(Branding.Copyright) { Enabled = false });
        _tray = new NotifyIcon { Icon = SystemIcons.Shield, Text = "LanAdmin: máy được quản lý, có ghi lại hoạt động", ContextMenuStrip = menu, Visible = true };

        _bannerText = new Label { Dock = DockStyle.Fill, TextAlign = ContentAlignment.MiddleCenter, ForeColor = Color.White };
        _banner = new BannerForm { BackColor = Color.Firebrick, Size = new Size(520, 34) };
        _banner.Controls.Add(_bannerText);

        _files = new FileWatcher(text => _tray.ShowBalloonTip(5000, "LanAdmin", text, ToolTipIcon.Warning));
        _server = new AgentServer(credential, this, address, Ports.Control);
        _server.Start();
        _ = RunDiscoveryAsync();

        try
        {
            if (Installation.IsCurrentProcess) AutoStart.Remove();
            else AutoStart.Apply();
        }
        catch (Exception e) when (e is IOException or UnauthorizedAccessException or System.Security.SecurityException)
        {
            _tray.ShowBalloonTip(5000, "LanAdmin", $"Không bật được tự khởi động: {e.Message}", ToolTipIcon.Warning);
        }
    }

    private void WithPassword(string action, Action then)
    {
        if (_asking) return; // Đang có một hộp thoại mật khẩu.
        _asking = true;
        try { if (PasswordForm.Confirm(_credential, action)) then(); }
        finally { _asking = false; }
    }

    private async Task RunDiscoveryAsync()
    {
        try { await Discovery.RespondAsync(Ports.Control, _stop.Token, latestAlert: () => _files.Alerts.Latest); }
        catch (System.Net.Sockets.SocketException e)
        {
            _tray.ShowBalloonTip(5000, "LanAdmin", $"Không bật được chức năng tìm máy: {e.Message}", ToolTipIcon.Warning);
        }
    }

    public byte[] CaptureScreen(int maxWidth)
    {
        var bounds = SystemInformation.VirtualScreen;
        using var full = new Bitmap(bounds.Width, bounds.Height);
        using (var g = Graphics.FromImage(full)) g.CopyFromScreen(bounds.Location, Point.Empty, bounds.Size);
        var scale = Math.Min(1.0, (double)maxWidth / bounds.Width);
        using var scaled = new Bitmap(full, (int)(bounds.Width * scale), (int)(bounds.Height * scale));
        using var buffer = new MemoryStream();
        var encoder = ImageCodecInfo.GetImageEncoders().First(c => c.FormatID == ImageFormat.Jpeg.Guid);
        using var options = new EncoderParameters(1);
        options.Param[0] = new EncoderParameter(Encoder.Quality, 60L);
        scaled.Save(buffer, encoder, options);
        return buffer.ToArray();
    }

    public void SetMute(bool on) => SystemSound.Mute(on);

    public FileAlert[] GetAlerts() => _files.Alerts.All();

    public ChatOnly GetChatOnly() => _files.ChatOnly;

    public void SetChatOnly(ChatOnly apps) => _files.ChatOnly = apps;

    public void SetBlank(bool on) => _ui.BeginInvoke(() =>
    {
        _blank?.Dispose();
        _blank = on ? new BlankScreen() : null;
    });

    /// <summary>Chỉ liệt kê tiến trình trong phiên đăng nhập này.</summary>
    public ProcessEntry[] GetProcesses()
    {
        using var self = Process.GetCurrentProcess();
        var list = new List<ProcessEntry>();
        foreach (var process in Process.GetProcesses())
            using (process)
            {
                try
                {
                    if (process.SessionId != self.SessionId) continue;
                    list.Add(new ProcessEntry(process.Id, process.ProcessName + ".exe", process.MainWindowTitle, process.WorkingSet64 >> 20));
                }
                catch (InvalidOperationException) { } // Vừa thoát.
            }
        return [.. list];
    }

    public void KillProcess(int id)
    {
        using var process = Process.GetProcessById(id);
        using var self = Process.GetCurrentProcess();
        if (process.Id == self.Id || process.SessionId != self.SessionId || BlockList.IsProtected(process.ProcessName + ".exe"))
            throw new InvalidOperationException("Không được tắt tiến trình hệ thống.");
        process.Kill();
    }

    public ActivityEntry[] GetActivity(DateOnly day) => _activity.Log.Get(day);

    public string ReceiveFolder => Path.Combine(Environment.GetFolderPath(Environment.SpecialFolder.DesktopDirectory), "LanAdmin nhận");

    public void FileReceived(string path) => _ui.BeginInvoke(() =>
        _tray.ShowBalloonTip(5000, "Đã nhận file từ quản trị viên", path, ToolTipIcon.Info));

    public void SendInput(IReadOnlyList<InputEvent> events) => InputSender.Send(events);

    public void Lock()
    {
        if (!LockWorkStation()) throw new InvalidOperationException("Không khóa được máy.");
    }

    public void ShowMessage(string text) => _ui.BeginInvoke(() =>
    {
        var form = new Form
        {
            Text = "Tin nhắn từ quản trị viên", ClientSize = new Size(420, 180), TopMost = true,
            StartPosition = FormStartPosition.CenterScreen,
        };
        form.Controls.Add(new TextBox { Multiline = true, ReadOnly = true, Dock = DockStyle.Fill, Text = text, ScrollBars = ScrollBars.Vertical });
        form.FormClosed += (_, _) => form.Dispose();
        form.Show();
    });

    public void Shutdown(bool restart, int delaySeconds)
    {
        var verb = restart ? "khởi động lại" : "tắt";
        // Chờ lớn hơn 0 thì Windows tự ép đóng ứng dụng khi hết giờ; "ngay" thì cần /f.
        if (delaySeconds == 0) RunShutdown(restart ? "/r" : "/s", "/t", "0", "/f");
        else RunShutdown(restart ? "/r" : "/s", "/t", delaySeconds.ToString(),
            "/c", $"Quản trị viên sẽ {verb} máy sau {delaySeconds} giây. Hãy lưu công việc.");
    }

    public void CancelShutdown() => RunShutdown("/a");

    private static void RunShutdown(params string[] args)
    {
        var info = new ProcessStartInfo(Path.Combine(Environment.SystemDirectory, "shutdown.exe")) { CreateNoWindow = true, UseShellExecute = false };
        foreach (var a in args) info.ArgumentList.Add(a);
        using var process = Process.Start(info)!;
        process.WaitForExit(5000);
        if (process.HasExited && process.ExitCode != 0) throw new InvalidOperationException($"shutdown.exe trả mã lỗi {process.ExitCode}.");
    }

    public void SessionChanged(string adminAddress, bool connected) => _ui.BeginInvoke(() =>
    {
        if (connected) _admins.Add(adminAddress);
        else _admins.Remove(adminAddress);

        if (_admins.Count == 0) { _banner.Hide(); return; }
        _bannerText.Text = $"Quản trị viên ({string.Join(", ", _admins.Distinct())}) đang xem/điều khiển máy này";
        var area = Screen.PrimaryScreen!.WorkingArea;
        _banner.Location = new Point(area.Left + (area.Width - _banner.Width) / 2, area.Top);
        _banner.Show();
    });

    protected override void ExitThreadCore()
    {
        _stop.Cancel();
        _server.Dispose();
        _activity.Dispose();
        _files.Dispose();
        _blank?.Dispose();
        _tray.Visible = false;
        _tray.Dispose();
        _banner.Dispose();
        base.ExitThreadCore();
    }

    private sealed class BannerForm : Form
    {
        public BannerForm()
        {
            FormBorderStyle = FormBorderStyle.None;
            ShowInTaskbar = false;
            TopMost = true;
            StartPosition = FormStartPosition.Manual;
        }

        protected override bool ShowWithoutActivation => true;
    }
}
