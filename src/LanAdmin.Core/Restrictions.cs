namespace LanAdmin.Core;

/// <summary>Các hạn chế cấp máy; true là đang bị khóa. Áp dụng bằng tiến trình chạy quyền SYSTEM.</summary>
public sealed record Restrictions(bool Usb = false, bool Cd = false, bool Print = false, bool Internet = false);

/// <param name="Name">Tên file, ví dụ chrome.exe.</param>
/// <param name="Title">Tiêu đề cửa sổ chính, trống nếu là tiến trình nền.</param>
public sealed record ProcessEntry(int Id, string Name, string Title, long MemoryMb);
