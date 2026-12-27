using System.Drawing.Drawing2D;

namespace LanAdmin.Console;

/// <summary>Màu sắc và hình vẽ dùng chung.</summary>
internal static class Theme
{
    public static readonly Color Window = Color.FromArgb(241, 244, 249);
    public static readonly Color Surface = Color.White;
    public static readonly Color Border = Color.FromArgb(226, 231, 240);
    public static readonly Color Text = Color.FromArgb(24, 33, 50);
    public static readonly Color Muted = Color.FromArgb(112, 123, 143);
    public static readonly Color Accent = Color.FromArgb(79, 70, 229);
    public static readonly Color AccentSoft = Color.FromArgb(238, 237, 253);
    public static readonly Color Hover = Color.FromArgb(245, 246, 252);
    public static readonly Color Danger = Color.FromArgb(220, 38, 38);
    public static readonly Color DangerSoft = Color.FromArgb(254, 236, 236);
    public static readonly Color Online = Color.FromArgb(22, 163, 74);
    public static readonly Color Nav = Color.FromArgb(22, 27, 45);
    public static readonly Color Screen = Color.FromArgb(26, 32, 48);

    public enum Kind { Normal, Primary, Danger }

    public static Font Font(float size = 10F, bool bold = false) => new(bold ? "Segoe UI Semibold" : "Segoe UI", size);

    public static GraphicsPath Rounded(RectangleF r, float radius)
    {
        var path = new GraphicsPath();
        var d = Math.Max(1, Math.Min(radius * 2, Math.Min(r.Width, r.Height)));
        path.AddArc(r.X, r.Y, d, d, 180, 90);
        path.AddArc(r.Right - d, r.Y, d, d, 270, 90);
        path.AddArc(r.Right - d, r.Bottom - d, d, d, 0, 90);
        path.AddArc(r.X, r.Bottom - d, d, d, 90, 90);
        path.CloseFigure();
        return path;
    }

    public static void Fill(Graphics g, RectangleF r, float radius, Color color, Color? border = null)
    {
        g.SmoothingMode = SmoothingMode.AntiAlias;
        using var path = Rounded(r, radius);
        using var brush = new SolidBrush(color);
        g.FillPath(brush, path);
        if (border is not { } line) return;
        using var pen = new Pen(line);
        g.DrawPath(pen, path);
    }
}
