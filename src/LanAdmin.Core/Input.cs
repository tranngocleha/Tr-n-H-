namespace LanAdmin.Core;

public enum InputKind { MouseMove, MouseDown, MouseUp, MouseWheel, KeyDown, KeyUp }

public enum MouseKey { Left, Right, Middle }

/// <summary>
/// X, Y: 0..65535 trên toàn bộ màn hình của máy được điều khiển.
/// Code: nút chuột (<see cref="MouseKey"/>), độ cuộn, hoặc mã phím ảo Windows.
/// </summary>
public sealed record InputEvent(InputKind Kind, int X = 0, int Y = 0, int Code = 0, bool Extended = false)
{
    public const int Max = 65535;
    public const int MaxBatch = 200;

    public bool IsValid => X is >= 0 and <= Max && Y is >= 0 and <= Max && Kind switch
    {
        InputKind.MouseMove => true,
        InputKind.MouseDown or InputKind.MouseUp => Code is >= 0 and <= 2,
        InputKind.MouseWheel => Code is >= -12000 and <= 12000,
        InputKind.KeyDown or InputKind.KeyUp => Code is > 0 and < 255,
        _ => false,
    };
}

/// <summary>Nhớ phím/nút đang giữ, để nhả hết khi mất kết nối (tránh kẹt Ctrl, Alt, chuột).</summary>
public sealed class HeldInputs
{
    private readonly Dictionary<(bool IsKey, int Code), InputEvent> _down = [];

    public void Track(InputEvent e)
    {
        var isKey = e.Kind is InputKind.KeyDown or InputKind.KeyUp;
        if (e.Kind is InputKind.KeyDown or InputKind.MouseDown) _down[(isKey, e.Code)] = e;
        else if (e.Kind is InputKind.KeyUp or InputKind.MouseUp) _down.Remove((isKey, e.Code));
    }

    public IReadOnlyList<InputEvent> ReleaseAll()
    {
        var ups = _down.Values
            .Select(e => e with { Kind = e.Kind == InputKind.KeyDown ? InputKind.KeyUp : InputKind.MouseUp })
            .ToList();
        _down.Clear();
        return ups;
    }
}

/// <summary>Đổi tọa độ chuột trên ô ảnh (thu phóng giữ tỉ lệ) sang tọa độ màn hình từ xa.</summary>
public static class ScreenMap
{
    /// <returns>false nếu điểm nằm ngoài ảnh; x, y khi đó được kẹp vào mép.</returns>
    public static bool TryMap(int boxWidth, int boxHeight, int imageWidth, int imageHeight, int px, int py, out int x, out int y)
    {
        x = y = 0;
        if (boxWidth <= 0 || boxHeight <= 0 || imageWidth <= 0 || imageHeight <= 0) return false;
        var scale = Math.Min((double)boxWidth / imageWidth, (double)boxHeight / imageHeight);
        double width = imageWidth * scale, height = imageHeight * scale;
        var fx = (px - (boxWidth - width) / 2) / width;
        var fy = (py - (boxHeight - height) / 2) / height;
        x = (int)Math.Round(Math.Clamp(fx, 0, 1) * InputEvent.Max);
        y = (int)Math.Round(Math.Clamp(fy, 0, 1) * InputEvent.Max);
        return fx is >= 0 and <= 1 && fy is >= 0 and <= 1;
    }
}
