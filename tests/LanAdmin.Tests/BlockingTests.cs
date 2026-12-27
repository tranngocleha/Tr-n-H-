using System.Net;
using System.Text.Json;
using LanAdmin.Core;
using Xunit;

namespace LanAdmin.Tests;

public class BlockingTests
{
    [Fact]
    public void EntriesAreNormalizedAndDeduplicated()
    {
        var list = BlockList.Create(["https://www.Facebook.com/abc?x=1", " facebook.com ", "", "báo.vn"], ["Zalo", "zalo.EXE"]);
        Assert.Equal(["facebook.com", "xn--bo-mia.vn"], list.Sites);
        Assert.Equal(["Zalo.exe"], list.Apps);
        Assert.True(list.BlocksProcess("zalo"));
        Assert.False(list.BlocksProcess("zal"));
    }

    [Fact]
    public void AndroidPackageNamesAreKept() =>
        Assert.Equal(["com.zing.zalo", "paint.net.exe"], BlockList.Create([], ["com.zing.zalo", "paint.net"]).Apps);

    [Theory]
    [InlineData("localhost")]
    [InlineData("127.0.0.1")]
    [InlineData("a b.com")]
    public void BadSiteIsRefused(string site) => Assert.Throws<ArgumentException>(() => BlockList.Create([site], []));

    [Theory]
    [InlineData("explorer")]
    [InlineData("LanAdmin.Agent.exe")]
    [InlineData(@"C:\x\zalo.exe")]
    public void BadAppIsRefused(string app) => Assert.Throws<ArgumentException>(() => BlockList.Create([], [app]));

    [Fact]
    public void HostsSectionIsReplacedAndOtherLinesKept()
    {
        const string original = "# may\r\n10.0.0.1 server\r\n";
        var blocked = HostsFile.Apply(original, ["a.com"]);
        Assert.StartsWith(original, blocked);
        Assert.Contains("0.0.0.0 www.a.com\r\n", blocked);
        Assert.Equal(blocked, HostsFile.Apply(blocked, ["a.com"]));
        Assert.DoesNotContain("a.com", HostsFile.Apply(blocked, ["b.org"]));
        Assert.Equal(original, HostsFile.Apply(blocked, []));
        Assert.Equal("127.0.0.1 x", HostsFile.Apply("127.0.0.1 x", []));
    }

    private sealed class Store : IAgentActions
    {
        public BlockList Blocks = BlockList.Empty;
        public BlockList GetBlocks() => Blocks;
        public void SetBlocks(BlockList blocks) => Blocks = blocks;
        public string ReceiveFolder => Path.GetTempPath();
        public void SessionChanged(string adminAddress, bool connected) { }
        public void SendInput(IReadOnlyList<InputEvent> events) { }
        public void FileReceived(string path) => Assert.Fail("file");
        public byte[] CaptureScreen(int maxWidth) => [1];
        public void Lock() => Assert.Fail("lock");
        public void ShowMessage(string text) { }
        public void Shutdown(bool restart, int delaySeconds) { }
        public void CancelShutdown() { }
    }

    [Fact]
    public async Task BlockerAcceptsOnlyBlockCommands()
    {
        const string password = "mat-khau-thu-nghiem";
        var store = new Store();
        using var server = new AgentServer(AgentCredential.Create(password), store, IPAddress.Loopback, 0,
            [Command.GetBlocks, Command.SetBlocks]);
        server.Start();
        using var client = await AgentClient.ConnectAsync("127.0.0.1", server.Port, password);
        await client.SendAsync(Command.SetBlocks, JsonSerializer.Serialize(new BlockList(["www.a.com"], ["game"])));
        var saved = JsonSerializer.Deserialize<BlockList>(await client.SendAsync(Command.GetBlocks))!;
        Assert.Equal(["a.com"], saved.Sites);
        Assert.Equal(["game.exe"], saved.Apps);
        await Assert.ThrowsAsync<InvalidOperationException>(() => client.SendAsync(Command.SetBlocks, "{}"));
        await Assert.ThrowsAsync<InvalidOperationException>(() => client.SendAsync(Command.Lock));
        await Assert.ThrowsAsync<InvalidOperationException>(() => client.SendAsync(Command.Screenshot));
    }
}
