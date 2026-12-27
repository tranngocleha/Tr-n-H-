# LanAdmin

Phần mềm quản lý máy tính Windows trong mạng LAN (công ty, lớp học, quán net).

| Thành phần | Chạy ở đâu | Việc làm |
|---|---|---|
| `LanAdmin.Agent` | Máy được quản lý | Nhận lệnh, hiện biểu tượng ở khay và dải đỏ khi đang bị xem |
| `LanAdmin.Console` | Máy quản trị | Tìm máy, xem màn hình, khóa, nhắn tin, chặn web/ứng dụng, tắt/khởi động lại |

Chỉ cài trên máy bạn có quyền quản lý và hãy thông báo cho người dùng.

## Đóng gói

Cần [.NET 8 SDK](https://dotnet.microsoft.com/download/dotnet/8.0).

```bash
dotnet publish src/LanAdmin.Agent -c Release -r win-x64 --self-contained -p:PublishSingleFile=true -o publish/agent
dotnet publish src/LanAdmin.Console -c Release -r win-x64 --self-contained -p:PublishSingleFile=true -o publish/console
```

## Sử dụng

1. Chạy agent trên từng máy, đặt mật khẩu quản trị (ít nhất 10 ký tự). Khi Windows hỏi tường lửa, chỉ cho phép trên mạng riêng (Private). Cổng: TCP 47800 và 47802, UDP 47801.
2. Chạy bảng điều khiển. Lần đầu, đặt mật khẩu (trùng mật khẩu quản trị của agent); các lần sau nhập mật khẩu đó để mở. Máy đang chạy agent tự hiện trong danh sách (quét 5 giây một lần); máy không thấy quá 20 giây được ghi "Mất kết nối". Quét tự động chỉ thấy máy cùng mạng con; máy khác mạng thì thêm theo IP.
3. Chọn máy (giữ Ctrl để chọn nhiều) rồi bấm lệnh. **Khởi động lại** cho chọn: sau 30 giây, 1 phút, 5 phút (bấm **Hủy tắt** để hủy) hoặc ngay lập tức (mất việc chưa lưu). Agent bản cũ luôn chờ 30 giây.
4. Xem nhiều máy: bấm **Nhiều máy** (chọn từ 2 máy để chỉ xem các máy đó, tối đa 36). Bấm đúp một ô để mở máy đó. Cập nhật khoảng 2 giây một lần.
5. Gửi file: chọn một hoặc nhiều máy, bấm **Gửi file** (chọn được nhiều file, mỗi file tối đa 2 GB). File nằm ở thư mục `LanAdmin nhận` trên Desktop máy đó; trùng tên thì thêm số, không ghi đè, không tự mở.
6. Điều khiển chuột/bàn phím: bấm **Xem màn hình**, rồi bật nút **Điều khiển**. Cả Agent và Console phải cùng bản mới.

Agent tự chạy khi đăng nhập Windows. Tắt: bấm chuột phải biểu tượng khiên ở khay, bỏ chọn **Tự khởi động cùng Windows**. Hãy đặt file exe ở thư mục cố định (ví dụ `C:\LanAdmin`) trước khi chạy lần đầu.

Thoát agent hoặc đổi tự khởi động phải nhập mật khẩu quản trị.

### Chặn gỡ

Bấm chuột phải biểu tượng khiên, chọn **Cài cố định, chặn gỡ**. Agent được chép vào `C:\Program Files\LanAdmin`, tự chạy cho mọi người dùng và được mở tường lửa (mạng Private/Domain). Gỡ: menu **Gỡ agent**, cần quyền Administrator và mật khẩu.

Việc chặn chỉ có tác dụng khi người dùng máy đó dùng **tài khoản thường** (Standard user). Họ vẫn tắt được tiến trình bằng Task Manager cho tới lần đăng nhập sau; người có quyền Administrator thì gỡ được bằng tay.

Đổi mật khẩu: bản cài cố định thì chạy bản exe mới tải về với tham số `--install`; bản chạy trực tiếp thì xóa `%LOCALAPPDATA%\LanAdmin\agent.json` rồi chạy lại.

## Thống kê sử dụng

Chọn một máy, mở mục **Thống kê** ở thanh bên trái và chọn ngày. Trang này hiện tổng thời gian dùng, ứng dụng dùng nhiều và từng cửa sổ kèm thời gian; với trình duyệt, tiêu đề cửa sổ cho biết tên trang web (không phải địa chỉ đầy đủ).

- Agent ghi cửa sổ đang ở phía trước mỗi 5 giây, không ghi phím gõ. Lúc khóa máy hoặc không chạm chuột, phím quá 5 phút thì không tính.
- Dữ liệu nằm ở `%LOCALAPPDATA%\LanAdmin\activity` trên máy được quản lý, giữ 30 ngày, riêng cho từng tài khoản Windows. Người dùng máy xóa hoặc sửa được.
- Chỉ có dữ liệu từ lúc agent bản mới chạy. Tablet chưa hỗ trợ.
- Hãy thông báo cho người dùng rằng hoạt động trên máy được ghi lại.

## Chặn website và ứng dụng

1. Trên máy được quản lý, **Cài cố định** (xem mục Chặn gỡ) bằng bản agent này. Máy đã cài bản cũ thì chạy exe mới với tham số `--install`.
2. Trên bảng điều khiển, chọn một hoặc nhiều máy, bấm **Chặn web/app**. Hộp thoại hiện danh sách của máy đầu tiên; bấm **Áp dụng** sẽ ghi đè danh sách đó lên mọi máy đã chọn. Xóa hết hai ô để bỏ chặn.

Website bị chặn bằng file `hosts`, ứng dụng bị tắt trong khoảng 2 giây sau khi mở. Tiến trình chặn chạy quyền SYSTEM (tác vụ `LanAdmin Blocker`, cổng TCP 47802), giữ nguyên danh sách sau khi khởi động lại. Gỡ agent thì bỏ chặn.

Những gì **không** chặn được:

- Tên miền con: chặn `facebook.com` gồm cả `www.facebook.com`, còn `m.facebook.com` phải thêm riêng.
- Người dùng đi qua VPN hoặc proxy. Trang đang mở sẵn có thể dùng tiếp đến khi đóng trình duyệt.
- Ứng dụng đổi tên file exe, hoặc bản chạy từ Microsoft Store có tên tiến trình khác.
- Người dùng có quyền Administrator, hoặc người rành kỹ thuật đọc khóa trong `agent.json` để tự gửi lệnh bỏ chặn.

## Máy tính bảng Android

Agent trong thư mục `android/` (Android 10 trở lên) dùng chung bảng điều khiển: tablet tự hiện trong danh sách.

### Đóng gói

Cần JDK 17 trở lên, và Android SDK 34 (cài Android Studio là có cả hai).

```bash
cd android
./gradlew :app:assembleDebug    # Windows: .\gradlew.bat :app:assembleDebug
```

File cài: `android/app/build/outputs/apk/debug/app-debug.apk`. Bản debug ký bằng khóa riêng của máy đóng gói, nên bản cập nhật phải đóng gói trên cùng máy.

### Cài lên tablet (Device Owner)

1. Khôi phục cài đặt gốc. Khi thiết lập lại, **không đăng nhập tài khoản nào**.
2. Bật *Tùy chọn nhà phát triển* và *Gỡ lỗi USB*, cắm cáp vào máy tính rồi chạy:

```bash
adb install app-debug.apk
adb shell dpm set-device-owner com.lanadmin.agent/.AdminReceiver
```

3. Mở **LanAdmin Agent**, đặt cùng mật khẩu với bảng điều khiển, bấm **Cho phép xem ứng dụng đang mở** và **Bật chia sẻ màn hình**.
4. Tắt *Gỡ lỗi USB*.

Gỡ: mở app, bấm **Gỡ quản lý** và nhập mật khẩu, sau đó gỡ cài đặt như app thường. Khi đang quản lý, app không gỡ được và máy không khôi phục gốc được từ Cài đặt, nên đừng làm mất mật khẩu.

### Làm được và không làm được

| Lệnh | Trên tablet |
|---|---|
| Xem màn hình, xem nhiều máy | Được, sau khi người cầm máy bấm đồng ý. Phải bấm lại sau mỗi lần khởi động |
| Khóa máy, nhắn tin, khởi động lại | Được (cần Device Owner) |
| Thông tin tablet | Pin, bộ nhớ, phiên bản, ứng dụng đang mở |
| Chặn ứng dụng | Nhập tên gói, ví dụ `com.zing.zalo`; dòng `.exe` được bỏ qua |
| Chặn web | Chỉ qua Chrome (gồm cả tên miền con); các trình duyệt khác bị khóa khi danh sách web không trống |
| Điều khiển từ xa, gửi file, tắt máy | Không hỗ trợ |

Trang web mở bên trong ứng dụng khác (ví dụ liên kết trong Zalo, Facebook) không bị chặn; hãy chặn cả ứng dụng đó nếu cần. Hãy thông báo cho người dùng tablet: app luôn hiện thông báo đang quản lý.

## Bảo mật

- Bảng điều khiển chỉ lưu khóa suy ra từ mật khẩu (`%LOCALAPPDATA%\LanAdmin\console.json`), sai 5 lần thì tự đóng. Quên mật khẩu thì xóa file này rồi đặt lại; làm vậy không cho thêm quyền gì trên agent vì agent vẫn đòi đúng mật khẩu.
- Kết nối mã hóa TLS; xác thực hai chiều bằng mật khẩu, gắn với chứng chỉ của agent.
- Sai mật khẩu 5 lần thì địa chỉ đó bị chặn 5 phút.
- File `agent.json` chứa khóa suy ra từ mật khẩu: ai đọc được file này thì điều khiển được các máy dùng cùng file.
- Dùng mật khẩu dài: người trong LAN giả làm agent có thể thu dữ liệu để đoán mật khẩu yếu.

## Giới hạn của bản đầu tiên

- Agent chạy trong phiên đăng nhập của người dùng (không chạy ở màn hình đăng nhập), và người dùng thoát được.
- Không xem được khi máy đang khóa hoặc đang ở màn hình UAC.
- Màn hình cập nhật khoảng 1 giây một lần (nhanh hơn khi đang điều khiển); chưa lấy file từ máy được quản lý.
- Không điều khiển được cửa sổ chạy quyền Administrator, hộp thoại UAC, màn hình khóa; không gửi được Ctrl+Alt+Del. Phím Windows, Alt+Tab có thể tác động lên máy quản trị.
- Gõ tiếng Việt: tắt bộ gõ trên máy quản trị, bật trên máy được điều khiển.

## Kiểm thử

```bash
dotnet test tests/LanAdmin.Tests
```

Phần giao thức của tablet: `cd android && ./gradlew :protocol:test`.
