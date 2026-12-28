using System.Net;
using LanAdmin.Core;
using Xunit;

namespace LanAdmin.Tests;

public class UnitsTests
{
    [Theory]
    [InlineData("192.168.10.0/24", "192.168.10.1", "192.168.10.254")]
    [InlineData("192.168.10.5-20", "192.168.10.5", "192.168.10.20")]
    [InlineData("10.0.0.250-10.0.1.5", "10.0.0.250", "10.0.1.5")]
    [InlineData("10.0.0.7", "10.0.0.7", "10.0.0.7")]
    public void RangesAreParsed(string range, string first, string last)
    {
        var (a, b) = Unit.Parse(range);
        Assert.Equal(first, Unit.ToAddress(a).ToString());
        Assert.Equal(last, Unit.ToAddress(b).ToString());
    }

    [Theory]
    [InlineData("10.0.0.0/8")]
    [InlineData("10.1")]
    [InlineData("192.168.1.20-5")]
    [InlineData("abc")]
    public void BadRangesAreRefused(string range) => Assert.Throws<ArgumentException>(() => Unit.Parse(range));

    [Fact]
    public void NetworkIsSavedAndFindsUnits()
    {
        var path = Path.Combine(Path.GetTempPath(), Path.GetRandomFileName(), "units.json");
        var network = Network.Create(Network.ParseLines(["Chi nhánh A = 192.168.10.0/24", ""]), ["10.0.0.9", "10.0.0.9"]);
        network.Save(path);
        var saved = Network.Load(path);
        Assert.Equal("Chi nhánh A", saved.UnitOf("192.168.10.30"));
        Assert.Null(saved.UnitOf("192.168.11.30"));
        Assert.Equal(255, saved.Targets().Length);
        Directory.Delete(Path.GetDirectoryName(path)!, true);
    }

    [Fact]
    public async Task DirectlyAskedMachineIsFound()
    {
        // 127.0.0.2 không nhận gói quảng bá: chỉ tìm được khi hỏi trực tiếp.
        using var agent = new System.Net.Sockets.UdpClient(new IPEndPoint(IPAddress.Parse("127.0.0.2"), 0));
        var port = ((IPEndPoint)agent.Client.LocalEndPoint!).Port;
        var answer = Task.Run(async () =>
        {
            var query = await agent.ReceiveAsync();
            await agent.SendAsync(System.Text.Encoding.UTF8.GetBytes("LANADMIN!|47800|Xa"), query.RemoteEndPoint);
        });

        var found = await Discovery.ScanAsync(TimeSpan.FromSeconds(1), port, [IPAddress.Parse("127.0.0.2")]);

        Assert.Contains(found, a => a.Name == "Xa" && a.Address == "127.0.0.2");
        await answer;
    }
}
