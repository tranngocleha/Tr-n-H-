using System.Net;
using LanAdmin.Core;
using Xunit;

namespace LanAdmin.Tests;

public class FileTests
{
    [Theory]
    [InlineData("bao cao.docx", true)]
    [InlineData("đề thi.pdf", true)]
    [InlineData("..", false)]
    [InlineData("..\\x.exe", false)]
    [InlineData("a/b", false)]
    [InlineData("C:x", false)]
    [InlineData("nul.txt", false)]
    [InlineData("x.", false)]
    public void NameCheck(string name, bool safe) => Assert.Equal(safe, FileTransfer.IsSafeName(name));

    [Fact]
    public void BadHashLeavesNothingBehind()
    {
        var folder = Directory.CreateTempSubdirectory().FullName;
        using (var receiver = new FileReceiver(folder))
        {
            receiver.Start(new("a.bin", 3));
            receiver.Append([1, 2, 3]);
            Assert.Throws<InvalidDataException>(() => receiver.Finish(new byte[32]));
            receiver.Start(new("b.bin", 3)); // Bỏ dở.
        }
        Assert.Empty(Directory.GetFiles(folder));
        Directory.Delete(folder);
    }

    [Fact]
    public async Task FileArrivesIntactAndNeverOverwrites()
    {
        var folder = Directory.CreateTempSubdirectory().FullName;
        var source = Path.Combine(folder, "nguon.bin");
        var bytes = new byte[FileTransfer.ChunkSize * 2 + 123];
        Random.Shared.NextBytes(bytes);
        await File.WriteAllBytesAsync(source, bytes);

        var actions = new AgentTests.FakeActions { ReceiveFolder = Path.Combine(folder, "nhan") };
        using var server = new AgentServer(AgentCredential.Create("mat-khau-thu-nghiem"), actions, IPAddress.Loopback, 0);
        server.Start();
        using (var client = await AgentClient.ConnectAsync("127.0.0.1", server.Port, "mat-khau-thu-nghiem"))
        {
            await client.SendFileAsync(source);
            await client.SendFileAsync(source);
        }

        Assert.Equal(bytes, await File.ReadAllBytesAsync(Path.Combine(actions.ReceiveFolder, "nguon.bin")));
        Assert.Equal(bytes, await File.ReadAllBytesAsync(Path.Combine(actions.ReceiveFolder, "nguon (2).bin")));
        Directory.Delete(folder, true);
    }
}
