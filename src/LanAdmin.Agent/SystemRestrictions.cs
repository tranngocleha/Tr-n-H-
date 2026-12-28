using System.Diagnostics;
using LanAdmin.Core;
using Microsoft.Win32;

namespace LanAdmin.Agent;

/// <summary>Khóa USB, CD/DVD, máy in và Internet. Cần quyền SYSTEM hoặc Administrator.</summary>
internal static class SystemRestrictions
{
    private const string StoragePolicy = @"SOFTWARE\Policies\Microsoft\Windows\RemovableStorageDevices";
    private const string UsbClass = "{53f5630d-b6bf-11d0-94f2-00a0c91efb8b}"; // Ổ đĩa di động.
    private const string CdClass = "{53f56308-b6bf-11d0-94f2-00a0c91efb8b}";
    private const string FirewallRule = "LanAdmin chan Internet";

    // Mọi địa chỉ công cộng; chừa lại mạng nội bộ để bảng điều khiển vẫn kết nối được.
    private const string PublicAddresses =
        "1.0.0.0-9.255.255.255,11.0.0.0-100.63.255.255,100.128.0.0-126.255.255.255,128.0.0.0-169.253.255.255," +
        "169.255.0.0-172.15.255.255,172.32.0.0-192.167.255.255,192.169.0.0-223.255.255.255,2000::/3";

    /// <summary>Chỉ đụng tới những mục thay đổi, để không ghi đè cài đặt có sẵn của máy.</summary>
    public static void Apply(Restrictions old, Restrictions wanted)
    {
        if (old.Usb || wanted.Usb) Storage(UsbClass, wanted.Usb);
        if (old.Cd || wanted.Cd) Storage(CdClass, wanted.Cd);
        if (old.Print || wanted.Print) Printing(wanted.Print);
        if (old.Internet || wanted.Internet) Internet(wanted.Internet);
    }

    private static void Storage(string deviceClass, bool blocked)
    {
        var path = $@"{StoragePolicy}\{deviceClass}";
        if (!blocked)
        {
            Registry.LocalMachine.DeleteSubKeyTree(path, throwOnMissingSubKey: false);
            return;
        }
        using var key = Registry.LocalMachine.CreateSubKey(path);
        foreach (var name in new[] { "Deny_Read", "Deny_Write", "Deny_Execute" }) key.SetValue(name, 1, RegistryValueKind.DWord);
    }

    private static void Printing(bool blocked)
    {
        if (blocked)
        {
            Run("sc.exe", "config", "Spooler", "start=", "disabled");
            Run("sc.exe", "stop", "Spooler");
        }
        else
        {
            Run("sc.exe", "config", "Spooler", "start=", "auto");
            Run("sc.exe", "start", "Spooler");
        }
    }

    private static void Internet(bool blocked)
    {
        Run("netsh.exe", "advfirewall", "firewall", "delete", "rule", $"name={FirewallRule}");
        if (blocked && !Run("netsh.exe", "advfirewall", "firewall", "add", "rule", $"name={FirewallRule}",
                "dir=out", "action=block", $"remoteip={PublicAddresses}"))
            throw new InvalidOperationException("Không tạo được luật tường lửa để chặn Internet.");
    }

    private static bool Run(string exe, params string[] args)
    {
        var info = new ProcessStartInfo(Path.Combine(Environment.SystemDirectory, exe)) { CreateNoWindow = true, UseShellExecute = false };
        foreach (var a in args) info.ArgumentList.Add(a);
        using var process = Process.Start(info)!;
        return process.WaitForExit(15000) && process.ExitCode == 0;
    }
}
