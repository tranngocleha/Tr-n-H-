namespace LanAdmin.Console;

/// <summary>Màu sắc và kiểu nút dùng chung cho cửa sổ chính.</summary>
internal static class Theme
{
    public static readonly Color Window = Color.FromArgb(243, 245, 249);
    public static readonly Color Surface = Color.White;
    public static readonly Color Border = Color.FromArgb(214, 220, 229);
    public static readonly Color Text = Color.FromArgb(31, 41, 55);
    public static readonly Color Muted = Color.FromArgb(107, 114, 128);
    public static readonly Color Accent = Color.FromArgb(37, 99, 235);
    public static readonly Color Danger = Color.FromArgb(185, 28, 28);
    public static readonly Color Online = Color.FromArgb(21, 128, 61);
    public static readonly Color Header = Color.FromArgb(17, 24, 39);
    public static readonly Color Screen = Color.FromArgb(30, 36, 48);

    public enum Kind { Normal, Primary, Danger }

    public static void Style(ButtonBase button, Kind kind = Kind.Normal)
    {
        button.FlatStyle = FlatStyle.Flat;
        button.Cursor = Cursors.Hand;
        button.UseVisualStyleBackColor = false;
        button.BackColor = kind == Kind.Primary ? Accent : Surface;
        button.ForeColor = kind switch { Kind.Primary => Color.White, Kind.Danger => Danger, _ => Text };
        button.FlatAppearance.BorderColor = kind == Kind.Primary ? Accent : Border;
        button.FlatAppearance.MouseOverBackColor = kind == Kind.Primary ? Color.FromArgb(29, 78, 216) : Color.FromArgb(232, 238, 250);
    }
}
