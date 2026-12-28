using System.Text.Json;
using LanAdmin.Core;
using Xunit;

namespace LanAdmin.Tests;

public class LocationTests
{
    [Fact]
    public void TabletJsonBecomesAMapLink()
    {
        var fix = JsonSerializer.Deserialize<LocationFix[]>(
            """[{"Stamp":1,"Time":"2026-01-01T08:00:00","Latitude":10.776889,"Longitude":106.700806,"AccuracyMeters":15}]""")![0];
        Assert.True(fix.IsValid);
        Assert.Equal("https://www.google.com/maps?q=10.776889,106.700806", fix.MapUrl);
        Assert.False((fix with { Latitude = 200 }).IsValid);
    }
}

public class WaitingNoticeTests
{
    [Fact]
    public async Task TabletWithARequestIsMarked()
    {
        using var tablet = new System.Net.Sockets.UdpClient(new System.Net.IPEndPoint(System.Net.IPAddress.Any, 0));
        var port = ((System.Net.IPEndPoint)tablet.Client.LocalEndPoint!).Port;
        var answer = Task.Run(async () =>
        {
            var query = await tablet.ReceiveAsync();
            foreach (var text in new[] { "LANADMIN!|47800|Tablet", "LANADMIN!REQ" })
                await tablet.SendAsync(System.Text.Encoding.UTF8.GetBytes(text), query.RemoteEndPoint);
        });

        var found = await Discovery.ScanAsync(TimeSpan.FromSeconds(1), port);

        Assert.Contains(found, a => a.Name == "Tablet" && a.Waiting);
        await answer;
    }
}
