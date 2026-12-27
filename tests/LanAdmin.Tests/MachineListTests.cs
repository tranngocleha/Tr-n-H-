using LanAdmin.Core;
using Xunit;

namespace LanAdmin.Tests;

public class MachineListTests
{
    private static readonly DateTime Start = new(2026, 1, 1, 0, 0, 0, DateTimeKind.Utc);

    [Fact]
    public void MachineGoesOfflineThenComesBack()
    {
        var list = new MachineList();
        var pc = new DiscoveredAgent("PC1", "10.0.0.2", 47800);
        list.Update([pc], Start);
        Assert.True(Assert.Single(list.All).IsOnline(Start + TimeSpan.FromSeconds(10)));
        Assert.False(Assert.Single(list.All).IsOnline(Start + TimeSpan.FromSeconds(30)));
        list.Update([pc], Start + TimeSpan.FromSeconds(31));
        Assert.True(Assert.Single(list.All).IsOnline(Start + TimeSpan.FromSeconds(31)));
    }

    [Fact]
    public void NewAddressReplacesTheOfflineEntry()
    {
        var list = new MachineList();
        list.Update([new("PC1", "10.0.0.2", 47800)], Start);
        list.Update([new("PC1", "10.0.0.9", 47800)], Start + TimeSpan.FromMinutes(1));
        Assert.Equal("10.0.0.9", Assert.Single(list.All).Agent.Address);
    }

    [Fact]
    public void ManualEntryHasUnknownStateUntilDiscovered()
    {
        var list = new MachineList();
        list.AddManual("10.0.0.2", 47800);
        Assert.Null(Assert.Single(list.All).IsOnline(Start));
        list.Update([new("PC1", "10.0.0.2", 47800)], Start);
        Assert.Equal("PC1", Assert.Single(list.All).Agent.Name);
    }
}
