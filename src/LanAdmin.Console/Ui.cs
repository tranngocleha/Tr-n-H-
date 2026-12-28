namespace LanAdmin.Console;

/// <summary>Các mảnh giao diện dùng lại ở nhiều trang.</summary>
internal static class Ui
{
    public static FlatButton Button(string text, Action click, Theme.Kind kind = Theme.Kind.Normal, int width = 120)
    {
        var button = new FlatButton { Text = text, Look = ButtonLook.Outline, Kind = kind, Size = new Size(width, 32) };
        button.Click += (_, _) => click();
        return button;
    }

    public static FlowLayoutPanel Bar() => new()
    {
        Dock = DockStyle.Top, AutoSize = true, BackColor = Theme.Surface, Padding = new Padding(8, 6, 8, 6),
    };

    public static Label Caption(string text) => new()
    {
        Text = text, AutoSize = true, ForeColor = Theme.Muted, Margin = new Padding(10, 9, 3, 0),
    };

    public static ListView Table(params (string Title, int Width)[] columns)
    {
        var list = new ListView
        {
            Dock = DockStyle.Fill, View = View.Details, FullRowSelect = true, HideSelection = false,
            BorderStyle = BorderStyle.None, ShowItemToolTips = true,
        };
        foreach (var (title, width) in columns) list.Columns.Add(title, width);
        list.HandleCreated += (_, _) =>
        {
            foreach (ColumnHeader column in list.Columns) column.Width = column.Width * list.DeviceDpi / 96;
        };
        return list;
    }
}
