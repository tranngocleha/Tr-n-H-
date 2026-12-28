using System.Diagnostics;
using System.Runtime.InteropServices;
using System.Text;
using LanAdmin.Core;

namespace LanAdmin.Agent;

/// <summary>
/// Cứ 5 giây ghi lại cửa sổ đang ở phía trước (tên ứng dụng và tiêu đề). Không ghi phím gõ hay nội dung.
/// Không tính lúc khóa máy hoặc không chạm chuột, phím quá 5 phút,
/// trừ khi đang xem YouTube, TikTok, Facebook mà loa vẫn phát tiếng.
/// </summary>
internal sealed class ActivityRecorder : IDisposable
{
    private const int SampleSeconds = 5;
    private const int IdleLimitMs = 5 * 60_000;

    [DllImport("user32.dll")] private static extern IntPtr GetForegroundWindow();
    [DllImport("user32.dll", CharSet = CharSet.Unicode)] private static extern int GetWindowText(IntPtr window, StringBuilder text, int count);
    [DllImport("user32.dll")] private static extern uint GetWindowThreadProcessId(IntPtr window, out uint processId);
    [DllImport("user32.dll")] private static extern bool GetLastInputInfo(ref LastInputInfo info);

    [StructLayout(LayoutKind.Sequential)]
    private struct LastInputInfo
    {
        public uint Size;
        public uint Time;
    }

    private readonly System.Windows.Forms.Timer _timer = new() { Interval = SampleSeconds * 1000 };
    private int _ticks;

    public ActivityLog Log { get; } = new(Path.Combine(
        Environment.GetFolderPath(Environment.SpecialFolder.LocalApplicationData), "LanAdmin", "activity"));

    public ActivityRecorder()
    {
        _timer.Tick += (_, _) => Sample();
        _timer.Start();
    }

    private void Sample()
    {
        try
        {
            Record();
            if (++_ticks % 12 == 0) Log.Save(); // Mỗi phút.
        }
        catch (Exception e) when (e is IOException or UnauthorizedAccessException) { } // Lần sau ghi lại.
    }

    private void Record()
    {
        var info = new LastInputInfo { Size = (uint)Marshal.SizeOf<LastInputInfo>() };
        var idle = GetLastInputInfo(ref info) && unchecked((uint)Environment.TickCount - info.Time) > IdleLimitMs;
        var window = GetForegroundWindow();
        if (window == IntPtr.Zero) return; // VD: đang khóa máy.
        GetWindowThreadProcessId(window, out var id);
        string app;
        try
        {
            using var process = Process.GetProcessById((int)id);
            app = process.ProcessName;
        }
        catch (Exception e) when (e is ArgumentException or InvalidOperationException) { return; }
        if (app.Equals("LockApp", StringComparison.OrdinalIgnoreCase)) return;
        var title = new StringBuilder(256);
        GetWindowText(window, title, title.Capacity);
        // Ngồi xem video thì không đụng chuột, phím nhưng vẫn là đang dùng.
        if (idle && (WebReport.Classify(app + ".exe", title.ToString()) is null or "Zalo" || !SystemSound.IsPlaying())) return;
        Log.Add(app + ".exe", title.ToString(), SampleSeconds, DateTime.Now);
    }

    public void Dispose()
    {
        _timer.Dispose();
        try { Log.Save(); }
        catch (Exception e) when (e is IOException or UnauthorizedAccessException) { }
    }
}
