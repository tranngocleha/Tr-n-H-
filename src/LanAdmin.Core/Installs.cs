namespace LanAdmin.Core;

/// <param name="Status">pending, approved, denied, installed hoặc expired.</param>
public sealed record InstallRequest(string Id, string Text, DateTime Time, string Status);

/// <param name="Installed">Ứng dụng đã cài trong lượt duyệt gần nhất.</param>
public sealed record InstallState(bool Locked, string? Installed, InstallRequest? Request);
