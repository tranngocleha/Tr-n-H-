using System.Security.Cryptography;

namespace LanAdmin.Core;

public sealed record FileOffer(string Name, long Size);

public static class FileTransfer
{
    public const int ChunkSize = 1024 * 1024;
    public const long MaxSize = 2L * 1024 * 1024 * 1024;

    private static readonly string[] Reserved =
        ["CON", "PRN", "AUX", "NUL", .. Enumerable.Range(1, 9).SelectMany(i => new[] { $"COM{i}", $"LPT{i}" })];

    /// <summary>Chỉ nhận tên file trần, hợp lệ trên Windows, để không ghi ra ngoài thư mục nhận.</summary>
    public static bool IsSafeName(string? name) =>
        !string.IsNullOrWhiteSpace(name) && name.Length <= 200
        && name.IndexOfAny(['\\', '/', ':', '*', '?', '"', '<', '>', '|']) < 0
        && !name.Any(char.IsControl)
        && !name.EndsWith('.') && !name.EndsWith(' ')
        && !Reserved.Contains(name.Split('.')[0].TrimEnd(), StringComparer.OrdinalIgnoreCase);
}

/// <summary>Nhận từng file của một phiên. Ghi vào file .part, chỉ đổi tên khi đủ và đúng mã băm.</summary>
public sealed class FileReceiver(string folder) : IDisposable
{
    private FileStream? _file;
    private IncrementalHash? _hash;
    private FileOffer? _offer;

    public void Start(FileOffer offer)
    {
        Abort();
        if (!FileTransfer.IsSafeName(offer.Name)) throw new InvalidDataException("Tên file không hợp lệ.");
        if (offer.Size is < 0 or > FileTransfer.MaxSize) throw new InvalidDataException("File vượt quá 2 GB.");
        Directory.CreateDirectory(folder);
        _file = new FileStream(Path.Combine(folder, $"{Guid.NewGuid():N}.part"), FileMode.CreateNew);
        _hash = IncrementalHash.CreateHash(HashAlgorithmName.SHA256);
        _offer = offer;
    }

    public void Append(byte[] data)
    {
        if (_file == null) throw new InvalidDataException("Chưa bắt đầu gửi file.");
        if (_file.Length + data.Length > _offer!.Size)
        {
            Abort();
            throw new InvalidDataException("Dữ liệu nhiều hơn kích thước đã báo.");
        }
        _file.Write(data);
        _hash!.AppendData(data);
    }

    /// <returns>Đường dẫn file đã lưu. Không ghi đè file cũ mà thêm số vào tên.</returns>
    public string Finish(byte[] expectedHash)
    {
        if (_file == null) throw new InvalidDataException("Chưa bắt đầu gửi file.");
        if (_file.Length != _offer!.Size || !_hash!.GetHashAndReset().SequenceEqual(expectedHash))
        {
            Abort();
            throw new InvalidDataException("File nhận bị thiếu hoặc sai.");
        }
        var part = _file.Name;
        _file.Dispose();
        var name = Path.GetFileNameWithoutExtension(_offer.Name);
        var extension = Path.GetExtension(_offer.Name);
        var target = Path.Combine(folder, _offer.Name);
        for (var i = 2; File.Exists(target) || Directory.Exists(target); i++)
            target = Path.Combine(folder, $"{name} ({i}){extension}");
        File.Move(part, target);
        _file = null;
        return target;
    }

    private void Abort()
    {
        if (_file == null) return;
        var part = _file.Name;
        _file.Dispose();
        _file = null;
        try { File.Delete(part); }
        catch (IOException) { }
    }

    public void Dispose()
    {
        Abort();
        _hash?.Dispose();
    }
}
