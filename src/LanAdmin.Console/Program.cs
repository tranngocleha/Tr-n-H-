namespace LanAdmin.Console;

internal static class Program
{
    [STAThread]
    private static void Main()
    {
        ApplicationConfiguration.Initialize();
        if (LoginForm.SignIn() is { } password) Application.Run(new MainForm(password));
    }
}
