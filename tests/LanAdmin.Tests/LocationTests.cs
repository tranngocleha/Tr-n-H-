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
