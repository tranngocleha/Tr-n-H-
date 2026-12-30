using System.Net;
using LanAdmin.Core;
using Xunit;

namespace LanAdmin.Tests;

public class AgentTests
{
    private const string Password = "mat-khau-thu-nghiem";

    internal sealed class FakeActions : IAgentActions
    {
        public readonly List<string> Calls = [];
        public readonly TaskCompletionSource Disconnected = new();
        public int Width;
        public string ReceiveFolder { get; init; } = Path.GetTempPath();
        public void FileReceived(string path) => Calls.Add("file:" + Path.GetFileName(path));
        public byte[] CaptureScreen(int maxWidth) { Width = maxWidth; return [1, 2, 3]; }
        public void Lock() => Calls.Add("lock");
        public void ShowMessage(string text) => Calls.Add("msg:" + text);
        public void Shutdown(bool restart, int delaySeconds) => Calls.Add($"{(restart ? "restart" : "shutdown")}:{delaySeconds}");
        public void CancelShutdown() => throw new InvalidOperationException("không có lịch tắt");
        public void SendInput(IReadOnlyList<InputEvent> events)
        {
            foreach (var e in events) Calls.Add($"{e.Kind}:{e.Code}");
        }
        public void SessionChanged(string adminAddress, bool connected)
        {
            Calls.Add(connected ? "connected" : "disconnected");
            if (!connected) Disconnected.TrySetResult();
        }
    }

    private static AgentServer Start(FakeActions actions)
    {
        var server = new AgentServer(AgentCredential.Create(Password), actions, IPAddress.Loopback, 0);
        server.Start();
        return server;
    }

    [Fact]
    public async Task CommandsReachTheAgentAndSessionIsReported()
    {
        var actions = new FakeActions();
        using var server = Start(actions);
        using (var client = await AgentClient.ConnectAsync("127.0.0.1", server.Port, Password))
        {
            Assert.Equal(new byte[] { 1, 2, 3 }, await client.SendAsync(Command.Screenshot));
            Assert.Equal(AgentServer.MaxImageWidth, actions.Width);
            Assert.Null(await client.SendAsync(Command.Screenshot)); // Ảnh không đổi thì không gửi lại.
            await client.SendAsync(Command.Screenshot, "640");
            Assert.Equal(640, actions.Width);
            await client.SendAsync(Command.Lock);
            await client.SendAsync(Command.Message, "Xin chào");
            await client.SendAsync(Command.Shutdown);
            await client.SendAsync(Command.Restart);
            await client.SendAsync(Command.Restart, "0");
            await client.SendAsync(Command.Restart, "99999");
            await Assert.ThrowsAsync<InvalidOperationException>(() => client.SendAsync(Command.CancelShutdown));
            await Assert.ThrowsAsync<InvalidOperationException>(() => client.SendAsync(Command.Message, "  "));
        }
        await actions.Disconnected.Task.WaitAsync(TimeSpan.FromSeconds(5));
        Assert.Equal(["connected", "lock", "msg:Xin chào", "shutdown:30", "restart:30", "restart:0", "restart:600", "disconnected"], actions.Calls);
    }

    [Fact]
    public async Task EachSessionGetsItsOwnFirstFrame()
    {
        using var server = Start(new FakeActions());
        using var first = await AgentClient.ConnectAsync("127.0.0.1", server.Port, Password);
        using var second = await AgentClient.ConnectAsync("127.0.0.1", server.Port, Password);
        Assert.NotNull(await first.SendAsync(Command.Screenshot));
        Assert.NotNull(await second.SendAsync(Command.Screenshot));
        Assert.Null(await first.SendAsync(Command.Screenshot));
    }

    [Fact]
    public async Task InputIsForwardedAndHeldKeysReleasedOnDisconnect()
    {
        var actions = new FakeActions();
        using var server = Start(actions);
        using (var client = await AgentClient.ConnectAsync("127.0.0.1", server.Port, Password))
        {
            await client.SendInputAsync([new(InputKind.KeyDown, Code: 17)]);
            await Assert.ThrowsAsync<InvalidOperationException>(() => client.SendInputAsync([new(InputKind.KeyDown, Code: 999)]));
        }
        await actions.Disconnected.Task.WaitAsync(TimeSpan.FromSeconds(5));
        Assert.Equal(["connected", "KeyDown:17", "KeyUp:17", "disconnected"], actions.Calls);
    }

    [Fact]
    public async Task WrongPasswordIsRejectedThenLockedOut()
    {
        var actions = new FakeActions();
        using var server = Start(actions);
        for (var i = 0; i < 5; i++)
            await Assert.ThrowsAsync<UnauthorizedAccessException>(() => AgentClient.ConnectAsync("127.0.0.1", server.Port, "sai-mat-khau-123"));
        await Assert.ThrowsAnyAsync<Exception>(() => AgentClient.ConnectAsync("127.0.0.1", server.Port, Password));
        Assert.Empty(actions.Calls);
    }

    [Fact]
    public void CredentialVerifiesOnlyTheRightPassword()
    {
        var credential = AgentCredential.Create(Password);
        Assert.True(credential.Verify(Password));
        Assert.False(credential.Verify("sai-mat-khau-123"));
    }

    [Fact]
    public void ShortPasswordIsRefused() => Assert.Throws<ArgumentException>(() => AgentCredential.Create("123456"));

    [Fact]
    public async Task OversizedFrameIsRefused()
    {
        var stream = new MemoryStream([0x7f, 0xff, 0xff, 0xff]);
        await Assert.ThrowsAsync<InvalidDataException>(() => Wire.ReadAsync(stream));
    }

    [Fact]
    public async Task DiscoveryFindsAgent()
    {
        const int port = 47899;
        using var stop = new CancellationTokenSource();
        var responder = Discovery.RespondAsync(1234, stop.Token, port);
        var found = await Discovery.ScanAsync(TimeSpan.FromSeconds(1), port);
        stop.Cancel();
        await responder;
        Assert.Contains(found, a => a.Port == 1234 && a.Name == Environment.MachineName);
    }
}
