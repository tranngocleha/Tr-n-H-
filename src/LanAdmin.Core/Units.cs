using System.Net;
using System.Net.Sockets;
using System.Text.Json;

namespace LanAdmin.Core;

/// <summary>Một đơn vị và dải địa chỉ IPv4 của nó (một IP, a.b.c.1-254 hoặc a.b.c.0/24).</summary>
public sealed record Unit(string Name, string Range)
{
    public const int MaxHosts = 1024;

    /// <exception cref="ArgumentException">Dải địa chỉ sai hoặc quá lớn.</exception>
    public static (uint First, uint Last) Parse(string range)
    {
        var text = range.Trim();
        var bad = new ArgumentException($"Dải địa chỉ không hợp lệ: \"{range}\". Ví dụ 192.168.10.0/24 hoặc 192.168.10.1-254.");
        uint first, last;
        if (text.Split('/') is [var network, var bits])
        {
            if (!int.TryParse(bits, out var prefix) || prefix is < 22 or > 32 || !TryNumber(network, out var address)) throw bad;
            var size = 1u << (32 - prefix);
            first = address & ~(size - 1);
            last = first + size - 1;
            if (size > 2) (first, last) = (first + 1, last - 1); // Bỏ địa chỉ mạng và địa chỉ quảng bá.
        }
        else if (text.Split('-') is [var from, var to])
        {
            if (!TryNumber(from, out first)) throw bad;
            to = to.Trim();
            if (byte.TryParse(to, out var end)) last = (first & 0xFFFFFF00) | end;
            else if (!TryNumber(to, out last)) throw bad;
        }
        else
        {
            if (!TryNumber(text, out first)) throw bad;
            last = first;
        }
        if (last < first || last - first >= MaxHosts) throw bad;
        return (first, last);
    }

    private static bool TryNumber(string text, out uint number)
    {
        number = 0;
        text = text.Trim();
        // IPAddress.TryParse nhận cả "10.1", nên đòi đủ bốn phần.
        if (text.Count(c => c == '.') != 3 || !IPAddress.TryParse(text, out var address)
            || address.AddressFamily != AddressFamily.InterNetwork) return false;
        var bytes = address.GetAddressBytes();
        number = (uint)(bytes[0] << 24 | bytes[1] << 16 | bytes[2] << 8 | bytes[3]);
        return true;
    }

    public static IPAddress ToAddress(uint number) =>
        new([(byte)(number >> 24), (byte)(number >> 16), (byte)(number >> 8), (byte)number]);

    public bool Contains(string address)
    {
        if (!TryNumber(address, out var number)) return false;
        var (first, last) = Parse(Range);
        return number >= first && number <= last;
    }
}

/// <summary>Đơn vị và máy thêm tay của bảng điều khiển, lưu vào một file.</summary>
public sealed record Network(Unit[] Units, string[] Machines)
{
    public const int MaxTotalHosts = 4096;
    public static readonly Network Empty = new([], []);

    public static Network Create(IEnumerable<Unit> units, IEnumerable<string> machines)
    {
        var list = units.Select(u => new Unit(u.Name.Trim(), u.Range.Trim())).ToArray();
        long total = 0;
        foreach (var unit in list)
        {
            if (unit.Name.Length is 0 or > 60) throw new ArgumentException($"Thiếu tên đơn vị cho dải {unit.Range}.");
            var (first, last) = Unit.Parse(unit.Range);
            total += last - first + 1;
        }
        if (total > MaxTotalHosts) throw new ArgumentException($"Tổng các dải tối đa {MaxTotalHosts} địa chỉ.");
        return new Network(list, [.. machines.Select(m => m.Trim()).Where(m => m.Length > 0).Distinct(StringComparer.OrdinalIgnoreCase)]);
    }

    /// <summary>Mỗi dòng "Tên đơn vị = dải IP".</summary>
    public static Unit[] ParseLines(IEnumerable<string> lines) =>
    [
        .. lines.Where(l => l.Trim().Length > 0).Select(line => line.Split('=', 2) is [var name, var range]
            ? new Unit(name, range)
            : throw new ArgumentException($"Thiếu dấu \"=\" ở dòng: {line}")),
    ];

    public string? UnitOf(string address) => Units.FirstOrDefault(u => u.Contains(address))?.Name;

    /// <summary>Các địa chỉ cần hỏi trực tiếp, vì gói quảng bá không đi qua VPN.</summary>
    public IPAddress[] Targets()
    {
        var targets = new HashSet<IPAddress>();
        foreach (var unit in Units)
        {
            var (first, last) = Unit.Parse(unit.Range);
            for (var n = 0u; n <= last - first; n++) targets.Add(Unit.ToAddress(first + n));
        }
        foreach (var machine in Machines)
            if (IPAddress.TryParse(machine, out var address) && address.AddressFamily == AddressFamily.InterNetwork)
                targets.Add(address);
        return [.. targets];
    }

    public static Network Load(string path)
    {
        try
        {
            if (!File.Exists(path)) return Empty;
            var saved = JsonSerializer.Deserialize<Network>(File.ReadAllText(path));
            return saved?.Units == null || saved.Machines == null ? Empty : Create(saved.Units, saved.Machines);
        }
        catch (Exception e) when (e is IOException or JsonException or ArgumentException or NullReferenceException) { return Empty; }
    }

    public void Save(string path)
    {
        Directory.CreateDirectory(Path.GetDirectoryName(path)!);
        File.WriteAllText(path, JsonSerializer.Serialize(this, new JsonSerializerOptions { WriteIndented = true }));
    }
}
