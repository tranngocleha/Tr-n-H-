using System.Net;
using System.Net.NetworkInformation;
using System.Net.Sockets;
using System.Text;

namespace LanAdmin.Core;

/// <param name="Agent">Cổng điều khiển của agent đang mở.</param>
/// <param name="Windows">Cổng chia sẻ file 445 đang mở.</param>
public sealed record ScanResult(string Address, string Name, bool Ping, bool Agent, bool Windows)
{
    public bool Alive => Ping || Agent || Windows;
}

/// <summary>Quét dải IP: nhiều máy Windows chặn ping nên còn thử cổng TCP.</summary>
public static class NetworkScan
{
    private const int Parallel = 64;

    public static IPAddress[] Addresses(string range)
    {
        var (first, last) = Unit.Parse(range);
        return [.. Enumerable.Range(0, (int)(last - first) + 1).Select(i => Unit.ToAddress(first + (uint)i))];
    }

    public static async Task<ScanResult[]> RunAsync(IPAddress[] targets, IProgress<int>? progress = null, int agentPort = Ports.Control)
    {
        using var slots = new SemaphoreSlim(Parallel);
        var done = 0;
        var results = await Task.WhenAll(targets.Select(async address =>
        {
            await slots.WaitAsync();
            try { return await CheckAsync(address, agentPort); }
            finally
            {
                slots.Release();
                progress?.Report(Interlocked.Increment(ref done));
            }
        }));
        return [.. results.Where(r => r.Alive)];
    }

    private static async Task<ScanResult> CheckAsync(IPAddress address, int agentPort)
    {
        var ping = PingAsync(address);
        var agent = OpenAsync(address, agentPort);
        var windows = OpenAsync(address, 445);
        await Task.WhenAll(ping, agent, windows);
        var result = new ScanResult(address.ToString(), "", ping.Result, agent.Result, windows.Result);
        return result.Alive ? result with { Name = await NameAsync(address) } : result;
    }

    private static async Task<bool> PingAsync(IPAddress address)
    {
        try
        {
            using var ping = new Ping();
            return (await ping.SendPingAsync(address, 800)).Status == IPStatus.Success;
        }
        catch (Exception e) when (e is PingException or PlatformNotSupportedException or SocketException) { return false; }
    }

    private static async Task<bool> OpenAsync(IPAddress address, int port)
    {
        using var client = new TcpClient();
        using var timeout = new CancellationTokenSource(800);
        try
        {
            await client.ConnectAsync(address, port, timeout.Token);
            return true;
        }
        catch (Exception e) when (e is SocketException or OperationCanceledException) { return false; }
    }

    private static async Task<string> NameAsync(IPAddress address)
    {
        try { return (await Dns.GetHostEntryAsync(address).WaitAsync(TimeSpan.FromSeconds(2))).HostName; }
        catch (Exception e) when (e is SocketException or TimeoutException or ArgumentException) { return ""; }
    }
}

/// <summary>Đọc tên đối tượng trong Active Directory.</summary>
public static class DirectoryNames
{
    /// <summary>"CN=PC1,OU=Kế toán,OU=Chi nhánh A,DC=x" thành "Chi nhánh A / Kế toán".</summary>
    public static string OuOf(string distinguishedName)
    {
        var parts = new List<string>();
        var part = new StringBuilder();
        for (var i = 0; i < distinguishedName.Length; i++)
        {
            var c = distinguishedName[i];
            if (c == '\\' && i + 1 < distinguishedName.Length) part.Append(distinguishedName[++i]); // "\," là dấu phẩy trong tên.
            else if (c == ',') { parts.Add(part.ToString()); part.Clear(); }
            else part.Append(c);
        }
        parts.Add(part.ToString());
        return string.Join(" / ", parts.Where(p => p.StartsWith("OU=", StringComparison.OrdinalIgnoreCase)).Select(p => p[3..]).Reverse());
    }
}
