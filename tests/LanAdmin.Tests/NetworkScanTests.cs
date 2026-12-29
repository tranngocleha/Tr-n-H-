using System.Net;
using System.Net.Sockets;
using LanAdmin.Core;
using Xunit;

namespace LanAdmin.Tests;

public class NetworkScanTests
{
    [Fact]
    public async Task OpenAgentPortIsReported()
    {
        var listener = new TcpListener(IPAddress.Loopback, 0);
        listener.Start();
        var port = ((IPEndPoint)listener.LocalEndpoint).Port;

        var found = await NetworkScan.RunAsync(NetworkScan.Addresses("127.0.0.1"), agentPort: port);

        Assert.True(Assert.Single(found).Agent);
        listener.Stop();
    }

    [Theory]
    [InlineData("CN=PC1,OU=Kế toán,OU=Chi nhánh A,DC=x,DC=local", "Chi nhánh A / Kế toán")]
    [InlineData(@"CN=PC2,OU=Kho\, bãi,DC=x", "Kho, bãi")]
    [InlineData("CN=PC3,CN=Computers,DC=x", "")]
    public void OrganizationalUnitsAreRead(string name, string expected) => Assert.Equal(expected, DirectoryNames.OuOf(name));
}
