namespace LanAdmin.Core;

/// <summary>Null ở <see cref="LastSeen"/>: máy thêm tay, chưa từng được quét thấy.</summary>
public sealed record Machine(DiscoveredAgent Agent, DateTime? LastSeen)
{
    public bool? IsOnline(DateTime now) => LastSeen is { } seen ? now - seen <= MachineList.OfflineAfter : null;
}

/// <summary>Danh sách máy, gộp kết quả của các lần quét.</summary>
public sealed class MachineList
{
    /// <summary>UDP có thể rớt gói, nên chỉ coi là mất sau vài lần quét liên tiếp không thấy.</summary>
    public static readonly TimeSpan OfflineAfter = TimeSpan.FromSeconds(20);

    private readonly Dictionary<string, Machine> _machines = [];

    public IReadOnlyCollection<Machine> All => _machines.Values;

    public void AddManual(string address, int port) =>
        _machines.TryAdd(address, new Machine(new DiscoveredAgent(address, address, port), null));

    /// <summary>Bỏ một máy thêm tay. Nếu máy còn trả lời thì lần quét sau thấy lại.</summary>
    public void Remove(string address) => _machines.Remove(address);

    public void Update(IEnumerable<DiscoveredAgent> found, DateTime now)
    {
        foreach (var agent in found)
        {
            // Máy đổi IP (DHCP): bỏ dòng cũ cùng tên đã mất kết nối.
            foreach (var old in _machines.Values
                         .Where(m => m.Agent.Name == agent.Name && m.Agent.Address != agent.Address && m.IsOnline(now) == false)
                         .ToList())
                _machines.Remove(old.Agent.Address);
            _machines[agent.Address] = new Machine(agent, now);
        }
    }
}
