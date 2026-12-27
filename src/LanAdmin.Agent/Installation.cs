using System.ComponentModel;
using System.Diagnostics;
using System.Security.Principal;
using System.Text.Json;
using LanAdmin.Core;
using Microsoft.Win32;

namespace LanAdmin.Agent;

/// <summary>
/// Cài cố định cho cả máy: exe và mật khẩu nằm trong Program Files, tự chạy qua HKLM.
/// Người dùng thường không xóa hay tắt tự khởi động được vì cần quyền Administrator.
/// </summary>
internal static class Installation
{
    private const string RunKey = @"Software\Microsoft\Windows\CurrentVersion\Run";
    private const string Name = "LanAdmin Agent";

    private static readonly string Folder = Path.Combine(Environment.GetFolderPath(Environment.SpecialFolder.ProgramFiles), "LanAdmin");
    private static readonly string ExePath = Path.Combine(Folder, "LanAdmin.Agent.exe");
    private static readonly string PortableConfig = Path.Combine(
        Environment.GetFolderPath(Environment.SpecialFolder.LocalApplicationData), "LanAdmin", "agent.json");

    public static bool Exists => File.Exists(ExePath);
    public static bool IsCurrentProcess => string.Equals(Environment.ProcessPath, ExePath, StringComparison.OrdinalIgnoreCase);
    public static string ConfigPath => IsCurrentProcess ? Path.Combine(Folder, "agent.json") : PortableConfig;

    public static AgentCredential? Load(string path)
    {
        try { return File.Exists(path) ? JsonSerializer.Deserialize<AgentCredential>(File.ReadAllText(path)) : null; }
        catch (JsonException) { return null; }
    }

    public static void Save(string path, AgentCredential credential)
    {
        Directory.CreateDirectory(Path.GetDirectoryName(path)!);
        File.WriteAllText(path, JsonSerializer.Serialize(credential));
    }

    /// <summary>Chạy lại chính mình với quyền Administrator (Windows sẽ hỏi).</summary>
    public static bool RunElevated(string argument)
    {
        try
        {
            Process.Start(new ProcessStartInfo(Environment.ProcessPath!, argument) { UseShellExecute = true, Verb = "runas" })?.Dispose();
            return true;
        }
        catch (Win32Exception) { return false; } // Người dùng bấm Không ở hộp thoại UAC.
    }

    public static void Install()
    {
        if (!IsAdministrator()) { RunElevated("--install"); return; }

        // Đã cài rồi: phải biết mật khẩu cũ mới được cài đè.
        var current = Load(Path.Combine(Folder, "agent.json"));
        if (current != null && !PasswordForm.Confirm(current, "cài đè agent")) return;

        var password = PasswordForm.AskNew();
        if (password == null) return;

        StopRunningAgents();
        Directory.CreateDirectory(Folder);
        if (!IsCurrentProcess) File.Copy(Environment.ProcessPath!, ExePath, overwrite: true);
        Save(Path.Combine(Folder, "agent.json"), AgentCredential.Create(password));
        using (var key = Registry.LocalMachine.CreateSubKey(RunKey)) key.SetValue(Name, $"\"{ExePath}\"");
        DeleteFirewallRule();
        Netsh("advfirewall", "firewall", "add", "rule", $"name={Name}", "dir=in", "action=allow", $"program={ExePath}", "profile=private,domain");

        // Mở qua Explorer để agent chạy với quyền thường của người đang đăng nhập.
        Process.Start("explorer.exe", $"\"{ExePath}\"").Dispose();
        MessageBox.Show("Đã cài cố định. Gỡ agent cần quyền Administrator và mật khẩu.\nNếu không thấy biểu tượng khiên, hãy đăng xuất rồi đăng nhập lại.", Name);
    }

    public static void Uninstall()
    {
        if (!IsAdministrator()) { RunElevated("--uninstall"); return; }

        var credential = Load(Path.Combine(Folder, "agent.json"));
        // Mất file mật khẩu thì quyền Administrator là đủ.
        if (credential != null && !PasswordForm.Confirm(credential, "gỡ agent")) return;

        StopRunningAgents();
        using (var key = Registry.LocalMachine.CreateSubKey(RunKey)) key.DeleteValue(Name, throwOnMissingValue: false);
        DeleteFirewallRule();
        File.Delete(Path.Combine(Folder, "agent.json"));
        if (!IsCurrentProcess)
        {
            File.Delete(ExePath);
            MessageBox.Show("Đã gỡ agent.", Name);
        }
        else
        {
            // File đang chạy không tự xóa được: nhờ cmd xóa sau khi tiến trình này thoát.
            // Hiện thông báo trước, vì hộp thoại đang mở sẽ giữ tiến trình (và khóa file).
            MessageBox.Show("Đã gỡ agent.", Name);
            Process.Start(new ProcessStartInfo("cmd.exe", $"/c ping -n 3 127.0.0.1 >nul & rmdir /s /q \"{Folder}\"")
            {
                CreateNoWindow = true, UseShellExecute = false, WorkingDirectory = Environment.SystemDirectory,
            })?.Dispose();
        }
    }

    private static bool IsAdministrator()
    {
        using var identity = WindowsIdentity.GetCurrent();
        return new WindowsPrincipal(identity).IsInRole(WindowsBuiltInRole.Administrator);
    }

    private static void StopRunningAgents()
    {
        using var self = Process.GetCurrentProcess();
        // Gồm cả trường hợp file tải về đã bị đổi tên, ví dụ "LanAdmin.Agent (1).exe".
        string[] names = [self.ProcessName, Path.GetFileNameWithoutExtension(ExePath)];
        foreach (var process in names.Distinct(StringComparer.OrdinalIgnoreCase).SelectMany(Process.GetProcessesByName))
            using (process)
            {
                if (process.Id == self.Id) continue;
                try { process.Kill(); process.WaitForExit(5000); }
                catch (Exception e) when (e is Win32Exception or InvalidOperationException) { }
            }
    }

    private static void DeleteFirewallRule() => Netsh("advfirewall", "firewall", "delete", "rule", $"name={Name}");

    private static void Netsh(params string[] args)
    {
        var info = new ProcessStartInfo(Path.Combine(Environment.SystemDirectory, "netsh.exe")) { CreateNoWindow = true, UseShellExecute = false };
        foreach (var a in args) info.ArgumentList.Add(a);
        using var process = Process.Start(info)!;
        process.WaitForExit(10000);
    }
}
