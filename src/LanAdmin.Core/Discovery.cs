using System.Net;
using System.Net.NetworkInformation;
using System.Net.Sockets;
using System.Text;

namespace LanAdmin.Core;

/// <param name="Waiting">Tablet đang có yêu cầu chờ duyệt. Chỉ là gợi ý: nội dung phải đọc qua kết nối có mật khẩu.</param>
public sealed record DiscoveredAgent(string Name, string Address, int Port, bool Waiting = false, long Alert = 0);

/// <summary>Tìm agent bằng UDP: quảng bá trong mạng con, và hỏi trực tiếp các địa chỉ ở mạng khác.</summary>
public static class Discovery
{
    private const string Query = "LANADMIN?";
    private const string AlertNotice = "LANADMIN!ALERT|"; // Kèm mốc cảnh báo mới nhất, không kèm nội dung.
    private const string Answer = "LANADMIN!";
    private const string WaitingNotice = "LANADMIN!REQ"; // Gói riêng, bảng điều khiển bản cũ bỏ qua.

    public static async Task RespondAsync(int controlPort, CancellationToken ct, int discoveryPort = Ports.Discovery,
        Func<long>? latestAlert = null)
    {
        using var udp = new UdpClient(discoveryPort);
        var reply = Encoding.UTF8.GetBytes($"{Answer}|{controlPort}|{Environment.MachineName}");
        while (!ct.IsCancellationRequested)
        {
            try
            {
                var request = await udp.ReceiveAsync(ct);
                if (Encoding.UTF8.GetString(request.Buffer) == Query)
                {
                    await udp.SendAsync(reply, request.RemoteEndPoint, ct);
                    if (latestAlert?.Invoke() is > 0 and var stamp)
                        await udp.SendAsync(Encoding.UTF8.GetBytes(AlertNotice + stamp), request.RemoteEndPoint, ct);
                }
            }
            catch (OperationCanceledException) { return; }
            catch (SocketException) { }
        }
    }

    public static async Task<IReadOnlyList<DiscoveredAgent>> ScanAsync(TimeSpan wait, int discoveryPort = Ports.Discovery,
        IReadOnlyList<IPAddress>? direct = null)
    {
        using var udp = new UdpClient(0) { EnableBroadcast = true };
        udp.Client.ReceiveBufferSize = 1 << 20; // Nhiều máy trả lời cùng lúc.
        var query = Encoding.UTF8.GetBytes(Query);
        foreach (var target in BroadcastAddresses())
        {
            try { await udp.SendAsync(query, new IPEndPoint(target, discoveryPort)); }
            catch (SocketException) { }
        }
        var sent = 0;
        foreach (var target in direct ?? [])
        {
            try { await udp.SendAsync(query, new IPEndPoint(target, discoveryPort)); }
            catch (SocketException) { } // Đơn vị đang mất VPN thì bỏ qua.
            if (++sent % 64 == 0) await Task.Delay(10); // Gửi thành đợt để không rớt gói.
        }

        var found = new Dictionary<string, DiscoveredAgent>();
        var waiting = new HashSet<string>();
        var alerts = new Dictionary<string, long>();
        using var timeout = new CancellationTokenSource(wait);
        while (!timeout.IsCancellationRequested)
        {
            try
            {
                var result = await udp.ReceiveAsync(timeout.Token);
                var text = Encoding.UTF8.GetString(result.Buffer);
                if (text == WaitingNotice) waiting.Add(result.RemoteEndPoint.Address.ToString());
                if (text.StartsWith(AlertNotice, StringComparison.Ordinal) && long.TryParse(text.AsSpan(AlertNotice.Length), out var stamp))
                    alerts[result.RemoteEndPoint.Address.ToString()] = stamp;
                var parts = text.Split('|', 3);
                if (parts.Length == 3 && parts[0] == Answer && int.TryParse(parts[1], out var port) && port is > 0 and < 65536)
                {
                    var address = result.RemoteEndPoint.Address.ToString();
                    found[address] = new DiscoveredAgent(parts[2], address, port);
                }
            }
            catch (OperationCanceledException) { break; }
            catch (SocketException) { }
        }
        return [.. found.Values.Select(a => a with { Waiting = waiting.Contains(a.Address), Alert = alerts.GetValueOrDefault(a.Address) }).OrderBy(a => a.Name)];
    }

    private static IEnumerable<IPAddress> BroadcastAddresses()
    {
        var addresses = new HashSet<IPAddress> { IPAddress.Broadcast };
        try { AddSubnets(addresses); }
        catch (NetworkInformationException) { } // Không đọc được card mạng: vẫn còn địa chỉ quảng bá chung.
        return addresses;
    }

    private static void AddSubnets(HashSet<IPAddress> addresses)
    {
        foreach (var nic in NetworkInterface.GetAllNetworkInterfaces())
        {
            if (nic.OperationalStatus != OperationalStatus.Up || nic.NetworkInterfaceType == NetworkInterfaceType.Loopback) continue;
            foreach (var ip in nic.GetIPProperties().UnicastAddresses)
            {
                if (ip.Address.AddressFamily != AddressFamily.InterNetwork) continue;
                var address = ip.Address.GetAddressBytes();
                var mask = ip.IPv4Mask.GetAddressBytes();
                addresses.Add(new IPAddress(address.Select((b, i) => (byte)(b | ~mask[i])).ToArray()));
            }
        }
    }
}
