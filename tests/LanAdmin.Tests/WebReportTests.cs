using LanAdmin.Core;
using Xunit;

namespace LanAdmin.Tests;

public class WebReportTests
{
    [Theory]
    [InlineData("chrome.exe", "(3) Facebook - Google Chrome", "Facebook")]
    [InlineData("msedge.exe", "Nguyễn A - Bài viết | Facebook - Cá nhân - Microsoft Edge", "Facebook")]
    [InlineData("browser.exe", "Messenger - Cốc Cốc", "Facebook")]
    [InlineData("firefox.exe", "Nhạc trẻ - YouTube — Mozilla Firefox", "YouTube")]
    [InlineData("chrome.exe", "YouTube and 2 more pages - Google Chrome", "YouTube")]
    [InlineData("chrome.exe", "TikTok - Make Your Day - Google Chrome", "TikTok")]
    [InlineData("Zalo.exe", "Zalo", "Zalo")]
    [InlineData("chrome.exe", "facebook - Tìm trên Google - Google Chrome", null)]
    [InlineData("chrome.exe", "Cách khóa Facebook cá nhân - Báo - Google Chrome", null)]
    [InlineData("WINWORD.exe", "Kế hoạch - Facebook - Word", null)]
    [InlineData("com.google.android.youtube", "YouTube", "YouTube")]
    [InlineData("com.facebook.katana", "Facebook", "Facebook")]
    public void SitesAreRecognisedFromBrowserTitles(string app, string title, string? site) =>
        Assert.Equal(site, WebReport.Classify(app, title));

    [Fact]
    public void TimeIsSummedAndExportedInMinutes()
    {
        var now = new DateTime(2026, 1, 1, 8, 0, 0);
        var usage = WebReport.Summarize(
        [
            new("chrome.exe", "Facebook - Google Chrome", 3600, now, now),
            new("chrome.exe", "a - YouTube - Google Chrome", 120, now, now),
            new("chrome.exe", "Báo - Google Chrome", 60, now, now),
            new("WINWORD.exe", "a.docx", 600, now, now),
        ]);
        Assert.Equal(new WebUsage(3600, 120, 0, 0, 60, 4380), usage);

        var csv = WebReport.Csv([("=PC;1", "01/01/2026", usage)], ";").Split("\r\n");
        Assert.Equal("\"'=PC;1\";01/01/2026;60;2;0;0;1;73", csv[1]);
    }
}
