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

/// <summary>Máy đã lưu nay trả lời ở địa chỉ khác.</summary>
public sealed record Move(string Name, string Old, string New);

/// <summary>Đơn vị và máy thêm tay của bảng điều khiển, lưu vào một file.</summary>
public sealed record Network(Unit[] Units, string[] Machines)
{
    public const int MaxTotalHosts = 4096;
    public static readonly Network Empty = new([], []);

    /// <summary>Tên máy (hostname) đã biết của từng địa chỉ trong <see cref="Machines"/>.</summary>
    public Dictionary<string, string> Names { get; init; } = [];

    /// <summary>Tên máy hoặc địa chỉ đã xóa khỏi giám sát: không hiện lại khi quét.</summary>
    public string[] Ignored { get; init; } = [];

    public bool IsIgnored(DiscoveredAgent agent) =>
        Ignored.Contains(agent.Name, StringComparer.OrdinalIgnoreCase) || Ignored.Contains(agent.Address);

    /// <summary>Xóa các máy. Ghi theo tên để đổi IP vẫn ẩn, trừ khi còn máy khác trùng tên.</summary>
    public Network Remove(IReadOnlyCollection<DiscoveredAgent> removed, IReadOnlyCollection<DiscoveredAgent> all)
    {
        var addresses = removed.Select(a => a.Address).ToHashSet();
        var keys = removed.Select(a =>
            all.Any(o => !addresses.Contains(o.Address) && o.Name.Equals(a.Name, StringComparison.OrdinalIgnoreCase)) ? a.Address : a.Name);
        return Create(Units, Machines.Where(m => !addresses.Contains(m)), Names) with
        {
            Ignored = [.. Ignored.Concat(keys).Distinct(StringComparer.OrdinalIgnoreCase)],
        };
    }

    public static Network Create(IEnumerable<Unit> units, IEnumerable<string> machines,
        IReadOnlyDictionary<string, string>? names = null)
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
        string[] saved = [.. machines.Select(m => m.Trim()).Where(m => m.Length > 0).Distinct(StringComparer.OrdinalIgnoreCase)];
        return new Network(list, saved)
        {
            Names = saved.Where(m => names?.ContainsKey(m) == true).ToDictionary(m => m, m => names![m]),
        };
    }

    /// <summary>Ghi nhớ tên của máy đã lưu khi nó trả lời lần đầu. Tên đã có thì giữ: địa chỉ có thể đã cấp cho máy khác.</summary>
    /// <returns>Cấu hình mới, hoặc null nếu không có gì thay đổi.</returns>
    public Network? Learn(IEnumerable<DiscoveredAgent> found)
    {
        // Tên đang thuộc một địa chỉ đã vắng thì chưa ghi: đó là máy đổi IP, chờ người dùng xác nhận.
        var moving = Moves([.. found]).Select(m => m.New).ToHashSet();
        var fresh = found.Where(a => Machines.Contains(a.Address) && !Names.ContainsKey(a.Address) && !moving.Contains(a.Address)).ToList();
        if (fresh.Count == 0) return null;
        var names = new Dictionary<string, string>(Names);
        foreach (var agent in fresh) names[agent.Address] = agent.Name;
        return this with { Names = names };
    }

    /// <summary>Máy đã lưu không còn ở địa chỉ cũ nhưng cùng tên trả lời ở địa chỉ khác.</summary>
    public Move[] Moves(IReadOnlyCollection<DiscoveredAgent> found)
    {
        var moves = new List<Move>();
        foreach (var (old, name) in Names)
        {
            bool Same(string other) => other.Equals(name, StringComparison.OrdinalIgnoreCase);
            if (found.Any(a => a.Address == old && Same(a.Name))) continue;
            // Tên trùng (nhiều tablet cùng tên) thì không đoán được máy nào.
            if (Names.Values.Count(Same) == 1 && found.Where(a => Same(a.Name)).ToList() is [var agent])
                moves.Add(new Move(name, old, agent.Address));
        }
        return [.. moves];
    }

    /// <summary>Tên các máy đã lưu mà lần quét này không thấy, để hỏi DNS.</summary>
    public string[] Missing(IReadOnlyCollection<DiscoveredAgent> found) =>
        [.. Names.Values.Where(name => !found.Any(a => a.Name.Equals(name, StringComparison.OrdinalIgnoreCase))).Distinct()];

    public Network Apply(IReadOnlyCollection<Move> moves)
    {
        var target = moves.ToDictionary(m => m.Old, m => m.New);
        string To(string address) => target.GetValueOrDefault(address, address);
        var names = new Dictionary<string, string>();
        // Máy chuyển đi ghi sau, để thắng tên cũ của địa chỉ nó đến.
        foreach (var (address, name) in Names.OrderBy(n => target.ContainsKey(n.Key))) names[To(address)] = name;
        return Create(Units, Machines.Select(To), names) with { Ignored = Ignored };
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
            return saved?.Units == null || saved.Machines == null ? Empty
                : Create(saved.Units, saved.Machines, saved.Names) with { Ignored = saved.Ignored ?? [] };
        }
        catch (Exception e) when (e is IOException or JsonException or ArgumentException or NullReferenceException) { return Empty; }
    }

    public void Save(string path)
    {
        Directory.CreateDirectory(Path.GetDirectoryName(path)!);
        File.WriteAllText(path, JsonSerializer.Serialize(this, new JsonSerializerOptions { WriteIndented = true }));
    }
}
