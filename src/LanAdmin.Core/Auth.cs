using System.Security.Cryptography;
using System.Text;

namespace LanAdmin.Core;

/// <summary>
/// Xác thực hai chiều bằng mật khẩu chung. Chữ ký HMAC gắn với vân tay chứng chỉ TLS
/// của agent, nên kẻ đứng giữa (MITM) không chuyển tiếp được.
/// </summary>
public static class Auth
{
    public const int MinPasswordLength = 10;
    private const int Iterations = 600_000;

    public static byte[] NewRandom() => RandomNumberGenerator.GetBytes(32);

    public static byte[] DeriveKey(string password, byte[] salt) =>
        Rfc2898DeriveBytes.Pbkdf2(Encoding.UTF8.GetBytes(password), salt, Iterations, HashAlgorithmName.SHA256, 32);

    public static byte[] Proof(byte[] key, string role, byte[] agentNonce, byte[] adminNonce, byte[] certHash) =>
        HMACSHA256.HashData(key, (byte[])[.. Encoding.ASCII.GetBytes(role), .. agentNonce, .. adminNonce, .. certHash]);

    public static bool Matches(byte[] expected, ReadOnlySpan<byte> actual) =>
        CryptographicOperations.FixedTimeEquals(expected, actual);
}
