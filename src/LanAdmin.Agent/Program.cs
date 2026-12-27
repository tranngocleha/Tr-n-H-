using System.Net;
using LanAdmin.Core;

namespace LanAdmin.Agent;

internal static class Program
{
    [STAThread]
    private static void Main(string[] args)
    {
        if (args is ["--blocker"])
        {
            // Chỉ bản cài cố định: mật khẩu và danh sách chặn phải nằm nơi người dùng không sửa được.
            if (Installation.IsCurrentProcess && Installation.Load(Installation.ConfigPath) is { } saved)
                Blocker.Run(saved, Installation.BlockListPath);
            return;
        }

        ApplicationConfiguration.Initialize();

        if (args is ["--install"] or ["--uninstall"])
        {
            try
            {
                if (args[0] == "--install") Installation.Install();
                else Installation.Uninstall();
            }
            catch (Exception e) when (e is IOException or UnauthorizedAccessException or System.ComponentModel.Win32Exception)
            {
                MessageBox.Show($"Không thực hiện được: {e.Message}", "LanAdmin Agent");
            }
            return;
        }

        using var mutex = new Mutex(true, "LanAdmin.Agent", out var isFirst);
        if (!isFirst) return;

        if (Installation.Exists && !Installation.IsCurrentProcess)
        {
            MessageBox.Show("Máy này đã cài agent cố định trong Program Files. Hãy đăng xuất rồi đăng nhập lại.", "LanAdmin Agent");
            return;
        }

        var configPath = Installation.ConfigPath;
        var credential = Installation.Load(configPath);
        if (credential == null)
        {
            // Bản cố định chỉ được đặt lại mật khẩu bằng cách cài đè (cần Administrator).
            if (Installation.IsCurrentProcess) return;
            var password = PasswordForm.AskNew();
            if (password == null) return;
            credential = AgentCredential.Create(password);
            Installation.Save(configPath, credential);
        }

        try
        {
            Application.Run(new AgentContext(credential, IPAddress.Any));
        }
        catch (System.Net.Sockets.SocketException e)
        {
            MessageBox.Show($"Không mở được cổng {Ports.Control}: {e.Message}", "LanAdmin Agent");
        }
    }
}
