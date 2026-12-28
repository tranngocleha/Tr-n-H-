using System.Drawing.Drawing2D;

namespace LanAdmin.Console;

/// <summary>Khung trắng bo góc.</summary>
internal class Card : Panel
{
    public Color Fill { get; set; } = Theme.Surface;

    public Card()
    {
        DoubleBuffered = true;
        ResizeRedraw = true;
        BackColor = Theme.Window;
        Padding = new Padding(12);
    }

    protected override void OnPaintBackground(PaintEventArgs e)
    {
        base.OnPaintBackground(e);
        Theme.Fill(e.Graphics, new RectangleF(0, 0, Width - 1, Height - 1), 14 * DeviceDpi / 96f, Fill,
            Fill == Theme.Surface ? Theme.Border : null);
    }
}

/// <summary>Biểu tượng nét vẽ trên lưới 24x24, không phụ thuộc phông chữ biểu tượng.</summary>
internal enum Symbol { None, View, Grid, Mouse, Stop, Message, File, Shield, Lock, Info, Restart, Power, Cancel, Search, Plus, Key, Chart, Monitor, Usb, Disc, Print, Mute, Globe, Screen, Apps, Check }

internal static class Icons
{
    public static void Draw(Graphics g, Symbol icon, RectangleF box, Color color)
    {
        if (icon == Symbol.None) return;
        var state = g.Save();
        g.SmoothingMode = SmoothingMode.AntiAlias;
        g.TranslateTransform(box.X, box.Y);
        g.ScaleTransform(box.Width / 24f, box.Height / 24f);
        using var pen = new Pen(color, 1.8f) { StartCap = LineCap.Round, EndCap = LineCap.Round, LineJoin = LineJoin.Round };
        void Line(params float[] p)
        {
            var points = new PointF[p.Length / 2];
            for (var i = 0; i < points.Length; i++) points[i] = new PointF(p[2 * i], p[2 * i + 1]);
            g.DrawLines(pen, points);
        }
        void Box(float x, float y, float w, float h, float r)
        {
            using var path = Theme.Rounded(new RectangleF(x, y, w, h), r);
            g.DrawPath(pen, path);
        }
        switch (icon)
        {
            case Symbol.View:
            case Symbol.Monitor: Box(3, 4, 18, 12, 2); Line(12, 16, 12, 20); Line(8, 20, 16, 20); break;
            case Symbol.Grid: Box(3, 3, 8, 8, 1.5f); Box(13, 3, 8, 8, 1.5f); Box(3, 13, 8, 8, 1.5f); Box(13, 13, 8, 8, 1.5f); break;
            case Symbol.Mouse: Box(6, 3, 12, 18, 6); Line(12, 7, 12, 10); break;
            case Symbol.Stop: g.DrawEllipse(pen, 3, 3, 18, 18); Box(9, 9, 6, 6, 1); break;
            case Symbol.Message: Box(3, 4, 18, 13, 3); Line(8, 17, 8, 21, 13, 17); break;
            case Symbol.File: Line(14, 3, 6, 3, 6, 21, 18, 21, 18, 7, 14, 3, 14, 7, 18, 7); Line(12, 17, 12, 11); Line(9, 14, 12, 11, 15, 14); break;
            case Symbol.Shield: Line(12, 3, 20, 6, 19, 14, 12, 21, 5, 14, 4, 6, 12, 3); Line(8, 8, 16, 16); break;
            case Symbol.Lock: Box(5, 10, 14, 11, 2); g.DrawArc(pen, 8, 3, 8, 10, 180, 180); Line(8, 8, 8, 10); Line(16, 8, 16, 10); break;
            case Symbol.Info: g.DrawEllipse(pen, 3, 3, 18, 18); Line(12, 11, 12, 16); Line(12, 7.5f, 12, 8); break;
            case Symbol.Restart: g.DrawArc(pen, 4, 4, 16, 16, -60, 300); Line(16, 2, 16.5f, 6, 12.5f, 7); break;
            case Symbol.Power: g.DrawArc(pen, 4, 4, 16, 17, -55, 290); Line(12, 2, 12, 11); break;
            case Symbol.Cancel: g.DrawEllipse(pen, 3, 3, 18, 18); Line(9, 9, 15, 15); Line(15, 9, 9, 15); break;
            case Symbol.Usb: Box(8, 9, 8, 12, 2); Box(9, 3, 6, 6, 0.5f); Line(11, 5.5f, 11, 6); Line(13, 5.5f, 13, 6); break;
            case Symbol.Disc: g.DrawEllipse(pen, 3, 3, 18, 18); g.DrawEllipse(pen, 10, 10, 4, 4); break;
            case Symbol.Print: Box(4, 9, 16, 8, 2); Line(7, 9, 7, 3, 17, 3, 17, 9); Box(7, 14, 10, 7, 1); break;
            case Symbol.Mute: Line(4, 9, 8, 9, 13, 5, 13, 19, 8, 15, 4, 15, 4, 9); Line(16, 9, 21, 15); Line(21, 9, 16, 15); break;
            case Symbol.Globe: g.DrawEllipse(pen, 3, 3, 18, 18); g.DrawEllipse(pen, 8, 3, 8, 18); Line(3, 12, 21, 12); break;
            case Symbol.Screen: Box(3, 4, 18, 12, 2); Line(8, 20, 16, 20); Line(7, 13, 17, 7); break;
            case Symbol.Apps: Box(3, 4, 18, 16, 2); Line(3, 9, 21, 9); Line(9, 12, 15, 17); Line(15, 12, 9, 17); break;
            case Symbol.Check: Line(4, 13, 9, 18, 20, 6); break;
            case Symbol.Search: g.DrawEllipse(pen, 4, 4, 12, 12); Line(14.5f, 14.5f, 20, 20); break;
            case Symbol.Plus: Line(12, 5, 12, 19); Line(5, 12, 19, 12); break;
            case Symbol.Key: g.DrawEllipse(pen, 3, 8, 8, 8); Line(11, 12, 21, 12, 21, 16); Line(17, 12, 17, 15); break;
            case Symbol.Chart: Line(4, 4, 4, 20, 20, 20); Line(8, 16, 8, 12); Line(12.5f, 16, 12.5f, 7); Line(17, 16, 17, 10); break;
        }
        g.Restore(state);
    }
}

internal enum ButtonLook { Tile, Solid, Outline, Nav }

/// <summary>Nút bo góc tự vẽ: ô lệnh (biểu tượng trên chữ), nút đặc, nút viền và mục điều hướng.</summary>
internal sealed class FlatButton : Button
{
    private bool _hover;
    private bool _checked;

    public ButtonLook Look { get; init; } = ButtonLook.Solid;
    public Symbol Glyph { get; init; }
    public Theme.Kind Kind { get; init; }
    /// <summary>Bấm để bật/tắt, như ô đánh dấu.</summary>
    public bool Toggle { get; init; }

    public event EventHandler? CheckedChanged;

    public bool Checked
    {
        get => _checked;
        set
        {
            if (_checked == value) return;
            _checked = value;
            Invalidate();
            CheckedChanged?.Invoke(this, EventArgs.Empty);
        }
    }

    public FlatButton()
    {
        SetStyle(ControlStyles.UserPaint | ControlStyles.AllPaintingInWmPaint | ControlStyles.OptimizedDoubleBuffer, true);
        Cursor = Cursors.Hand;
    }

    protected override void OnClick(EventArgs e)
    {
        if (Toggle) Checked = !Checked;
        base.OnClick(e);
    }

    protected override void OnMouseEnter(EventArgs e) { _hover = true; Invalidate(); base.OnMouseEnter(e); }
    protected override void OnMouseLeave(EventArgs e) { _hover = false; Invalidate(); base.OnMouseLeave(e); }

    protected override void OnPaint(PaintEventArgs e)
    {
        var g = e.Graphics;
        var scale = DeviceDpi / 96f;
        var parent = Parent is Card card ? card.Fill : Parent?.BackColor ?? Theme.Surface;
        g.Clear(parent);
        var area = new RectangleF(0.5f, 0.5f, Width - 1.5f, Height - 1.5f);
        var (back, fore, border) = Colors(parent);
        if (!Enabled) fore = Color.FromArgb(120, fore);
        Theme.Fill(g, area, 10 * scale, back, border);
        if (Focused && ShowFocusCues) Theme.Fill(g, RectangleF.Inflate(area, -2, -2), 8 * scale, Color.Transparent, Theme.Accent);

        var flags = TextFormatFlags.HorizontalCenter | TextFormatFlags.VerticalCenter | TextFormatFlags.NoPrefix;
        var icon = 20 * scale;
        if (Look == ButtonLook.Tile)
        {
            Icons.Draw(g, Glyph, new RectangleF((Width - icon) / 2f, 11 * scale, icon, icon), fore);
            TextRenderer.DrawText(g, Text, Font, new Rectangle(0, (int)(35 * scale), Width, Height - (int)(38 * scale)), fore, flags);
        }
        else if (Look == ButtonLook.Nav)
        {
            Icons.Draw(g, Glyph, new RectangleF(14 * scale, (Height - icon) / 2f, icon, icon), fore);
            TextRenderer.DrawText(g, Text, Font, new Rectangle((int)(46 * scale), 0, Width, Height), fore,
                TextFormatFlags.Left | TextFormatFlags.VerticalCenter);
        }
        else if (Text.Length == 0)
            Icons.Draw(g, Glyph, new RectangleF((Width - icon) / 2f, (Height - icon) / 2f, icon, icon), fore);
        else
            TextRenderer.DrawText(g, Text, Font, ClientRectangle, fore, flags);
    }

    private (Color Back, Color Fore, Color? Border) Colors(Color parent)
    {
        var hover = _hover && Enabled;
        if (Look == ButtonLook.Nav)
            return Checked ? (Theme.Accent, Color.White, null)
                : (hover ? Color.FromArgb(39, 46, 70) : parent, Color.FromArgb(190, 197, 216), null);
        if (Checked || Kind == Theme.Kind.Primary)
            return (hover ? Color.FromArgb(67, 56, 202) : Theme.Accent, Color.White, null);
        var danger = Kind == Theme.Kind.Danger;
        var back = hover ? (danger ? Theme.DangerSoft : Theme.AccentSoft) : Look == ButtonLook.Tile ? Theme.Hover : Theme.Surface;
        return (back, danger ? Theme.Danger : Theme.Text, Look == ButtonLook.Tile ? null : Theme.Border);
    }
}
