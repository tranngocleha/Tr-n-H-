using System.Globalization;

namespace LanAdmin.Core;

/// <summary>Một lần ghi vị trí của tablet, giờ theo đồng hồ của tablet.</summary>
public sealed record LocationFix(DateTime Time, double Latitude, double Longitude, int AccuracyMeters)
{
    public bool IsValid => Math.Abs(Latitude) <= 90 && Math.Abs(Longitude) <= 180;

    public string Coordinates => string.Create(CultureInfo.InvariantCulture, $"{Latitude:0.000000},{Longitude:0.000000}");

    /// <summary>Địa chỉ mở bản đồ trên trình duyệt. Chỉ chứa số.</summary>
    public string MapUrl => "https://www.google.com/maps?q=" + Coordinates;
}
