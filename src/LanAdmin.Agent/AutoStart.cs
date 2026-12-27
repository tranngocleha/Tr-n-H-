using Microsoft.Win32;

namespace LanAdmin.Agent;

/// <summary>
/// Tự chạy khi người dùng đăng nhập Windows (khóa Run của người dùng hiện tại, không cần quyền admin).
/// Bật mặc định; người dùng tắt được ở menu khay hoặc trong Task Manager.
/// </summary>
internal static class AutoStart
{
    private const string RunKey = @"Software\Microsoft\Windows\CurrentVersion\Run";
    private const string ValueName = "LanAdmin Agent";

    private static readonly string OptOutFile = Path.Combine(
        Environment.GetFolderPath(Environment.SpecialFolder.LocalApplicationData), "LanAdmin", "no-autostart");

    public static bool Enabled => !File.Exists(OptOutFile);

    public static void Set(bool enabled)
    {
        Directory.CreateDirectory(Path.GetDirectoryName(OptOutFile)!);
        if (enabled) File.Delete(OptOutFile);
        else File.WriteAllText(OptOutFile, "");
        Apply();
    }

    /// <summary>Bỏ mục tự khởi động của bản chạy trực tiếp, khi đã có bản cài cố định.</summary>
    public static void Remove()
    {
        using var key = Registry.CurrentUser.CreateSubKey(RunKey);
        key.DeleteValue(ValueName, throwOnMissingValue: false);
    }

    /// <summary>Gọi mỗi lần khởi động để đường dẫn luôn đúng nếu file exe đã được chuyển chỗ.</summary>
    public static void Apply()
    {
        using var key = Registry.CurrentUser.CreateSubKey(RunKey);
        if (Enabled) key.SetValue(ValueName, $"\"{Environment.ProcessPath}\"");
        else key.DeleteValue(ValueName, throwOnMissingValue: false);
    }
}
