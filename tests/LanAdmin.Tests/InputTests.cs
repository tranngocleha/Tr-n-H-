using LanAdmin.Core;
using Xunit;

namespace LanAdmin.Tests;

public class InputTests
{
    [Fact]
    public void MapsThroughTheLetterbox()
    {
        // Ảnh 200x100 trong ô 400x400: chiếm dải y = 100..300.
        Assert.True(ScreenMap.TryMap(400, 400, 200, 100, 200, 200, out var x, out var y));
        Assert.Equal((32768, 32768), (x, y));
        Assert.False(ScreenMap.TryMap(400, 400, 200, 100, 0, 50, out x, out y));
        Assert.Equal((0, 0), (x, y));
    }

    [Fact]
    public void ReleasesOnlyWhatIsStillHeld()
    {
        var held = new HeldInputs();
        held.Track(new(InputKind.KeyDown, Code: 17));
        held.Track(new(InputKind.KeyDown, Code: 65));
        held.Track(new(InputKind.KeyUp, Code: 65));
        held.Track(new(InputKind.MouseDown, 5, 6, (int)MouseKey.Left));
        var ups = held.ReleaseAll();
        Assert.Equal(2, ups.Count);
        Assert.Contains(new InputEvent(InputKind.KeyUp, Code: 17), ups);
        Assert.Contains(new InputEvent(InputKind.MouseUp, 5, 6, (int)MouseKey.Left), ups);
        Assert.Empty(held.ReleaseAll());
    }
}
