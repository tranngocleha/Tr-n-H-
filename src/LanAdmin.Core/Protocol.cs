using System.Buffers.Binary;
using System.Text.Json;

namespace LanAdmin.Core;

public static class Ports
{
    public const int Control = 47800;
    public const int Discovery = 47801;
    /// <summary>Tiến trình chặn web/ứng dụng (chạy quyền SYSTEM).</summary>
    public const int Blocker = 47802;
}

public enum Command { Hello, Auth, Screenshot, Lock, Message, Shutdown, Restart, CancelShutdown, Ok, Error, Input, FileStart, FileChunk, FileEnd, SetBlocks, GetBlocks, GetInfo, GetActivity,
    SetRestrictions, GetRestrictions, SetMute, SetBlank, GetProcesses, KillProcess, GetLocations,
    GetInstalls, SetInstallLock, DecideInstall,
    GetAlerts, GetChatOnly, SetChatOnly }

public sealed record Packet(Command Command, string? Text = null, byte[]? Data = null);

/// <summary>Khung: 4 byte độ dài (big-endian) + JSON.</summary>
public static class Wire
{
    public const int MaxFrame = 16 * 1024 * 1024;
    /// <summary>Giới hạn trước khi xác thực, để máy lạ không ép agent cấp phát bộ nhớ lớn.</summary>
    public const int MaxHandshakeFrame = 4096;

    public static async Task WriteAsync(Stream stream, Packet packet, CancellationToken ct = default)
    {
        var body = JsonSerializer.SerializeToUtf8Bytes(packet);
        if (body.Length > MaxFrame) throw new InvalidDataException("Gói tin quá lớn.");
        var header = new byte[4];
        BinaryPrimitives.WriteInt32BigEndian(header, body.Length);
        await stream.WriteAsync(header, ct);
        await stream.WriteAsync(body, ct);
        await stream.FlushAsync(ct);
    }

    public static async Task<Packet> ReadAsync(Stream stream, int maxFrame = MaxFrame, CancellationToken ct = default)
    {
        var header = new byte[4];
        await stream.ReadExactlyAsync(header, ct);
        int length = BinaryPrimitives.ReadInt32BigEndian(header);
        if (length <= 0 || length > maxFrame) throw new InvalidDataException("Độ dài gói tin không hợp lệ.");
        var body = new byte[length];
        await stream.ReadExactlyAsync(body, ct);
        return JsonSerializer.Deserialize<Packet>(body) ?? throw new InvalidDataException("Gói tin rỗng.");
    }
}
