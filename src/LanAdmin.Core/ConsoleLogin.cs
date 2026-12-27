using System.Text.Json;

namespace LanAdmin.Core;

/// <summary>
/// Mật khẩu mở bảng điều khiển, cũng là mật khẩu quản trị dùng để kết nối agent.
/// File chỉ lưu muối và khóa suy ra, không lưu mật khẩu.
/// </summary>
public static class ConsoleLogin
{
    /// <returns>null nếu chưa đặt mật khẩu (hoặc file hỏng).</returns>
    public static AgentCredential? Load(string path)
    {
        try
        {
            if (!File.Exists(path)) return null;
            var saved = JsonSerializer.Deserialize<AgentCredential>(File.ReadAllText(path));
            return saved?.Salt == null || saved.Key == null ? null : saved;
        }
        catch (JsonException) { return null; }
    }

    public static void Save(string path, string password)
    {
        var credential = AgentCredential.Create(password);
        Directory.CreateDirectory(Path.GetDirectoryName(path)!);
        File.WriteAllText(path, JsonSerializer.Serialize(credential));
    }
}
