using System.Net;
using System.Text.Json;
using LanAdmin.Core;
using Xunit;

namespace LanAdmin.Tests;

public class ControlCommandTests
{
    private sealed class Machine : IAgentActions
    {
        public readonly List<string> Calls = [];
        public Restrictions Current = new();
        public Restrictions GetRestrictions() => Current;
        public void SetRestrictions(Restrictions restrictions) => Current = restrictions;
        public void SetMute(bool on) => Calls.Add("mute:" + on);
        public void SetBlank(bool on) => Calls.Add("blank:" + on);
        public ProcessEntry[] GetProcesses() => [new(7, "a.exe", "A", 3)];
        public void KillProcess(int id) => Calls.Add("kill:" + id);
        public byte[] CaptureScreen(int maxWidth) => [1];
        public void Lock() { }
        public void ShowMessage(string text) { }
        public void Shutdown(bool restart, int delaySeconds) { }
        public void CancelShutdown() { }
        public string ReceiveFolder => Path.GetTempPath();
        public void FileReceived(string path) { }
        public void SendInput(IReadOnlyList<InputEvent> events) { }
        public void SessionChanged(string adminAddress, bool connected) { }
    }

    [Fact]
    public async Task RestrictionSoundScreenAndProcessCommands()
    {
        const string password = "mat-khau-thu-nghiem";
        var machine = new Machine();
        using var server = new AgentServer(AgentCredential.Create(password), machine, IPAddress.Loopback, 0);
        server.Start();
        using var client = await AgentClient.ConnectAsync("127.0.0.1", server.Port, password);

        await client.SendAsync(Command.SetRestrictions, JsonSerializer.Serialize(new Restrictions(Usb: true, Internet: true)));
        Assert.Equal(new Restrictions(Usb: true, Internet: true),
            JsonSerializer.Deserialize<Restrictions>(await client.SendAsync(Command.GetRestrictions)));
        await client.SendAsync(Command.SetMute, "1");
        await client.SendAsync(Command.SetBlank, "0");
        Assert.Equal("a.exe", JsonSerializer.Deserialize<ProcessEntry[]>(await client.SendAsync(Command.GetProcesses))![0].Name);
        await client.SendAsync(Command.KillProcess, "7");
        await Assert.ThrowsAsync<InvalidOperationException>(() => client.SendAsync(Command.KillProcess, "0"));
        await Assert.ThrowsAsync<InvalidOperationException>(() => client.SendAsync(Command.SetRestrictions));
        Assert.Equal(["mute:True", "blank:False", "kill:7"], machine.Calls);
    }
}
