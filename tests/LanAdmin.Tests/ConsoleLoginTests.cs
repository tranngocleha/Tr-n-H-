using LanAdmin.Core;
using Xunit;

namespace LanAdmin.Tests;

public class ConsoleLoginTests
{
    [Fact]
    public void PasswordIsSavedHashedAndVerified()
    {
        var folder = Path.Combine(Path.GetTempPath(), Path.GetRandomFileName());
        var path = Path.Combine(folder, "console.json");
        try
        {
            Assert.Null(ConsoleLogin.Load(path));
            Assert.Throws<ArgumentException>(() => ConsoleLogin.Save(path, "ngan"));
            Assert.Null(ConsoleLogin.Load(path));
            ConsoleLogin.Save(path, "mat-khau-thu-nghiem");
            Assert.DoesNotContain("mat-khau", File.ReadAllText(path));
            Assert.True(ConsoleLogin.Load(path)!.Verify("mat-khau-thu-nghiem"));
            Assert.False(ConsoleLogin.Load(path)!.Verify("sai-mat-khau-123"));
            File.WriteAllText(path, "{}");
            Assert.Null(ConsoleLogin.Load(path));
        }
        finally { if (Directory.Exists(folder)) Directory.Delete(folder, true); }
    }
}
