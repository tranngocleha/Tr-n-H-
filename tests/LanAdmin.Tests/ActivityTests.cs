using LanAdmin.Core;
using Xunit;

namespace LanAdmin.Tests;

public class ActivityTests
{
    [Fact]
    public void TimeIsSummedPerWindowSavedAndOldDaysDeleted()
    {
        var folder = Path.Combine(Path.GetTempPath(), Path.GetRandomFileName());
        try
        {
            var log = new ActivityLog(folder);
            var start = new DateTime(2026, 1, 1, 8, 0, 0);
            log.Add("chrome.exe", "Báo - Google Chrome", 5, start);
            log.Add("chrome.exe", "Báo - Google Chrome", 5, start.AddSeconds(5));
            log.Add("notepad.exe", "a.txt", 5, start.AddSeconds(10));
            log.Save();

            var saved = new ActivityLog(folder).Get(new DateOnly(2026, 1, 1));
            Assert.Equal(2, saved.Length);
            Assert.Equal(("chrome.exe", 10), (saved[0].App, saved[0].Seconds));
            Assert.Equal(start.AddSeconds(5), saved[0].Last);

            log.Add("x.exe", "", 5, start.AddDays(ActivityLog.KeepDays + 1));
            Assert.Empty(log.Get(new DateOnly(2026, 1, 1)));
            Assert.Single(log.Get(DateOnly.FromDateTime(start.AddDays(ActivityLog.KeepDays + 1))));
        }
        finally { if (Directory.Exists(folder)) Directory.Delete(folder, true); }
    }

    [Theory]
    [InlineData("../x")]
    [InlineData("2026-13-01")]
    [InlineData(null)]
    public void BadDayIsRefused(string? text) => Assert.False(ActivityLog.TryParse(text, out _));
}
