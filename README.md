# LanAdmin

Phần mềm quản lý máy tính Windows trong mạng LAN (công ty, lớp học, quán net).

| Thành phần | Chạy ở đâu | Việc làm |
|---|---|---|
| `LanAdmin.Agent` | Máy được quản lý | Nhận lệnh, hiện biểu tượng ở khay và dải đỏ khi đang bị xem |
| `LanAdmin.Console` | Máy quản trị | Tìm máy, xem màn hình, khóa, nhắn tin, tắt/khởi động lại |

Chỉ cài trên máy bạn có quyền quản lý và hãy thông báo cho người dùng.

## Đóng gói

Cần [.NET 8 SDK](https://dotnet.microsoft.com/download/dotnet/8.0).

```bash
dotnet publish src/LanAdmin.Agent -c Release -r win-x64 --self-contained -p:PublishSingleFile=true -o publish/agent
dotnet publish src/LanAdmin.Console -c Release -r win-x64 --self-contained -p:PublishSingleFile=true -o publish/console
```

## Sử dụng

1. Chạy agent trên từng máy, đặt mật khẩu quản trị (ít nhất 10 ký tự). Khi Windows hỏi tường lửa, chỉ cho phép trên mạng riêng (Private). Cổng: TCP 47800, UDP 47801.
2. Chạy bảng điều khiển và nhập mật khẩu. Máy đang chạy agent tự hiện trong danh sách (quét 5 giây một lần); máy không thấy quá 20 giây được ghi "Mất kết nối". Quét tự động chỉ thấy máy cùng mạng con; máy khác mạng thì thêm theo IP.
3. Chọn máy (giữ Ctrl để chọn nhiều) rồi bấm lệnh.
4. Xem nhiều máy: bấm **Xem nhiều máy** (chọn từ 2 máy để chỉ xem các máy đó, tối đa 36). Bấm đúp một ô để mở máy đó. Cập nhật khoảng 2 giây một lần.
5. Gửi file: chọn một hoặc nhiều máy, bấm **Gửi file** (chọn được nhiều file, mỗi file tối đa 2 GB). File nằm ở thư mục `LanAdmin nhận` trên Desktop máy đó; trùng tên thì thêm số, không ghi đè, không tự mở.
6. Điều khiển chuột/bàn phím: bấm **Xem màn hình**, rồi bật nút **Điều khiển**. Cả Agent và Console phải cùng bản mới.

Agent tự chạy khi đăng nhập Windows. Tắt: bấm chuột phải biểu tượng khiên ở khay, bỏ chọn **Tự khởi động cùng Windows**. Hãy đặt file exe ở thư mục cố định (ví dụ `C:\LanAdmin`) trước khi chạy lần đầu.

Thoát agent hoặc đổi tự khởi động phải nhập mật khẩu quản trị.

### Chặn gỡ

Bấm chuột phải biểu tượng khiên, chọn **Cài cố định, chặn gỡ**. Agent được chép vào `C:\Program Files\LanAdmin`, tự chạy cho mọi người dùng và được mở tường lửa (mạng Private/Domain). Gỡ: menu **Gỡ agent**, cần quyền Administrator và mật khẩu.

Việc chặn chỉ có tác dụng khi người dùng máy đó dùng **tài khoản thường** (Standard user). Họ vẫn tắt được tiến trình bằng Task Manager cho tới lần đăng nhập sau; người có quyền Administrator thì gỡ được bằng tay.

Đổi mật khẩu: bản cài cố định thì chạy bản exe mới tải về với tham số `--install`; bản chạy trực tiếp thì xóa `%LOCALAPPDATA%\LanAdmin\agent.json` rồi chạy lại.

## Bảo mật

- Kết nối mã hóa TLS; xác thực hai chiều bằng mật khẩu, gắn với chứng chỉ của agent.
- Sai mật khẩu 5 lần thì địa chỉ đó bị chặn 5 phút.
- File `agent.json` chứa khóa suy ra từ mật khẩu: ai đọc được file này thì điều khiển được các máy dùng cùng file.
- Dùng mật khẩu dài: người trong LAN giả làm agent có thể thu dữ liệu để đoán mật khẩu yếu.

## Giới hạn của bản đầu tiên

- Agent chạy trong phiên đăng nhập của người dùng (không chạy ở màn hình đăng nhập), và người dùng thoát được.
- Không xem được khi máy đang khóa hoặc đang ở màn hình UAC.
- Màn hình cập nhật khoảng 1 giây một lần (nhanh hơn khi đang điều khiển); chưa lấy file từ máy được quản lý, chưa chặn web.
- Không điều khiển được cửa sổ chạy quyền Administrator, hộp thoại UAC, màn hình khóa; không gửi được Ctrl+Alt+Del. Phím Windows, Alt+Tab có thể tác động lên máy quản trị.
- Gõ tiếng Việt: tắt bộ gõ trên máy quản trị, bật trên máy được điều khiển.

## Kiểm thử

```bash
dotnet test tests/LanAdmin.Tests
```
