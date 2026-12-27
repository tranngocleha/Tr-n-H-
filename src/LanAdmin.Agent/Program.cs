using System.Net;
using System.Text.Json;
using LanAdmin.Core;

namespace LanAdmin.Agent;

internal static class Program
{
    [STAThread]
    private static void Main()
    {
        ApplicationConfiguration.Initialize();

        using var mutex = new Mutex(true, "LanAdmin.Agent", out var isFirst);
        if (!isFirst) return;

        var configPath = Path.Combine(Environment.GetFolderPath(Environment.SpecialFolder.LocalApplicationData), "LanAdmin", "agent.json");
        AgentCredential? credential = null;
        try
        {
            if (File.Exists(configPath)) credential = JsonSerializer.Deserialize<AgentCredential>(File.ReadAllText(configPath));
        }
        catch (JsonException) { }

        if (credential == null)
        {
            var password = SetupForm.AskPassword();
            if (password == null) return;
            credential = AgentCredential.Create(password);
            Directory.CreateDirectory(Path.GetDirectoryName(configPath)!);
            File.WriteAllText(configPath, JsonSerializer.Serialize(credential));
        }

        try
        {
            Application.Run(new AgentContext(credential, IPAddress.Any));
        }
        catch (System.Net.Sockets.SocketException e)
        {
            MessageBox.Show($"Không mở được cổng {Ports.Control}: {e.Message}", "LanAdmin Agent");
        }
    }
}
