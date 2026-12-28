using LanAdmin.Core;
using Xunit;

namespace LanAdmin.Tests;

public class FileGuardTests
{
    [Fact]
    public void ChatOnlyNamesAreNormalizedAndSystemProcessesRefused()
    {
        var list = ChatOnly.Create([" zalo ", "Zalo.exe", ""]);
        Assert.Equal(["zalo.exe"], list.Apps);
        Assert.True(list.Contains("ZALO.EXE"));
        Assert.Throws<ArgumentException>(() => ChatOnly.Create(["explorer.exe"]));
        Assert.Throws<ArgumentException>(() => ChatOnly.Create([@"C:\x.exe"]));
    }

    [Theory]
    [InlineData("Open", true, true)]
    [InlineData("Chọn file", true, true)]
    [InlineData("Save As", true, false)]
    [InlineData("Lưu thành", true, false)]
    [InlineData("Open", false, false)]
    public void OnlyFilePickersCount(string title, bool hasFileView, bool expected) =>
        Assert.Equal(expected, FileRules.IsPickDialog(title, hasFileView));

    [Fact]
    public void AlertsAreSavedAndCapped()
    {
        var path = Path.Combine(Path.GetTempPath(), Path.GetRandomFileName(), "a.json");
        var log = new AlertLog(path);
        Assert.Equal(0, log.Latest);
        var start = new DateTime(2026, 1, 1);
        for (var i = 0; i <= AlertLog.Max; i++) log.Add(new FileAlert(start.AddSeconds(i), "k", "a", "d"));
        var saved = new AlertLog(path);
        Assert.Equal(AlertLog.Max, saved.All().Length);
        Assert.Equal(start.AddSeconds(AlertLog.Max).Ticks, saved.Latest);
        Directory.Delete(Path.GetDirectoryName(path)!, true);
    }
}
