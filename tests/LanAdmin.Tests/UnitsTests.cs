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

public class MovedMachineTests
{
    private static DiscoveredAgent Agent(string name, string address) => new(name, address, 47800);

    [Fact]
    public void HostnameIsRememberedAndFollowed()
    {
        var network = Network.Create([], ["10.0.0.5"]).Learn([Agent("PC-KT", "10.0.0.5")])!;
        // Địa chỉ cũ đã cấp cho máy khác: tên đã nhớ không bị ghi đè.
        Assert.Null(network.Learn([Agent("PC-KHAC", "10.0.0.5")]));
        DiscoveredAgent[] found = [Agent("PC-KHAC", "10.0.0.5"), Agent("pc-kt", "10.0.0.9")];

        var move = Assert.Single(network.Moves(found));
        Assert.Equal(new Move("PC-KT", "10.0.0.5", "10.0.0.9"), move);
        var updated = network.Apply([move]);
        Assert.Equal(["10.0.0.9"], updated.Machines);
        Assert.Equal("PC-KT", updated.Names["10.0.0.9"]);
        Assert.Empty(updated.Moves(found));
    }

    [Fact]
    public void NewAddressAlreadyAddedIsStillSuggested()
    {
        var network = Network.Create([], ["10.0.0.5", "10.0.0.9"], new Dictionary<string, string> { ["10.0.0.5"] = "PC" });
        DiscoveredAgent[] found = [Agent("PC", "10.0.0.9")];
        Assert.Null(network.Learn(found));
        Assert.Equal(["10.0.0.9"], network.Apply(network.Moves(found)).Machines);
    }

    [Fact]
    public void DuplicateNamesAreNotGuessed()
    {
        var network = Network.Create([], ["10.0.0.5"], new Dictionary<string, string> { ["10.0.0.5"] = "Tab" });
        Assert.Empty(network.Moves([Agent("Tab", "10.0.0.6"), Agent("Tab", "10.0.0.7")]));
        Assert.Equal(["Tab"], network.Missing([]));
    }

    [Fact]
    public void SwappedAddressesKeepTheirNames()
    {
        var network = Network.Create([], ["10.0.0.1", "10.0.0.2"],
            new Dictionary<string, string> { ["10.0.0.1"] = "A", ["10.0.0.2"] = "B" });
        var updated = network.Apply(network.Moves([Agent("A", "10.0.0.2"), Agent("B", "10.0.0.1")]));
        Assert.Equal("A", updated.Names["10.0.0.2"]);
        Assert.Equal("B", updated.Names["10.0.0.1"]);
    }
}

public class RemovedMachineTests
{
    private static DiscoveredAgent Agent(string name, string address) => new(name, address, 47800);

    [Fact]
    public void RemovedMachinesStayHiddenAfterSaving()
    {
        DiscoveredAgent[] all = [Agent("PC", "10.0.0.1"), Agent("Tab", "10.0.0.2"), Agent("Tab", "10.0.0.3")];
        var network = Network.Create([], ["10.0.0.1"]).Remove([all[0], all[1]], all);
        var path = Path.Combine(Path.GetTempPath(), Path.GetRandomFileName(), "units.json");
        network.Save(path);
        var saved = Network.Load(path);

        Assert.Empty(saved.Machines);
        Assert.True(saved.IsIgnored(Agent("pc", "10.0.0.9")));
        Assert.True(saved.IsIgnored(all[1]));
        Assert.False(saved.IsIgnored(all[2])); // Tablet trùng tên không bị ẩn theo.
        Directory.Delete(Path.GetDirectoryName(path)!, true);
    }
}
