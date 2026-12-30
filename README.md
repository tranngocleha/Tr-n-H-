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

1. Đăng nhập bảng điều khiển. Máy trong mạng tự hiện ở danh sách bên trái; **Thêm máy** để nhập IP.
2. Tick nhiều máy để ra lệnh cùng lúc. Không tick thì lệnh áp dụng cho máy đang bôi sáng.
3. Tab **Màn hình**: lưới ảnh thu nhỏ của các máy (tối đa 48), chỉnh cỡ ảnh, chu kỳ làm mới, tạm dừng. Nút **Menu** trên mỗi ô hoặc bấm đúp để xem lớn và điều khiển chuột, phím. Khi lưới đang mở, máy được xem sẽ hiện dải báo.
4. Tab **Ứng dụng & tiến trình**: xem và tắt tiến trình của người đang đăng nhập (chỉ máy Windows).
5. Tab **Nhắn tin & gửi file**, **Công cụ & hạn chế**, **Thống kê**.
6. Thanh công cụ: khóa máy, USB, CD/DVD, máy in, tắt tiếng, che đen màn hình, chặn web/app, chặn Internet, tin nhắn, gửi file, khởi động lại, tắt máy.

USB, CD/DVD, máy in, chặn Internet và chặn web/app cần agent **Cài cố định**. Máy đã cài bản cũ chạy `LanAdmin.Agent.exe --install` bằng file mới. Chặn Internet chỉ chặn địa chỉ công cộng, mạng nội bộ vẫn dùng được. Gỡ agent sẽ mở lại các hạn chế. Tablet Android không hỗ trợ CD/DVD, chặn Internet và tiến trình.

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

## Báo cáo lên mạng

Tab **Báo cáo**: tick các máy, chọn khoảng ngày (tối đa 30 ngày gần nhất), bấm **Lập báo cáo** để xem số giờ Facebook (gồm Messenger), YouTube, TikTok, Zalo, web khác và tổng thời gian dùng máy. **Xuất Excel (CSV)** ghi thời gian bằng phút. Chỉ tính cửa sổ đang ở phía trước; trang được nhận ra theo tiêu đề trong Chrome, Edge, Firefox, Cốc Cốc, Brave, Opera. Xem video không chạm chuột vẫn được tính nếu loa đang phát (cần agent bản mới). Máy Windows và tablet (xem phần Android).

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

Tablet cũng nhận: khóa USB, chặn in, tắt tiếng, che đen màn hình (ghim màn hình, khởi động lại máy sẽ hết) và báo cáo số giờ theo ứng dụng Facebook, YouTube, TikTok, Zalo. Báo cáo cần quyền **Truy cập dữ liệu sử dụng**, Android chỉ giữ chi tiết ít ngày, web xem trong Chrome gộp vào "Web khác". Không hỗ trợ: CD/DVD, chặn Internet, danh sách tiến trình.

## Vị trí tablet

Agent tablet (Device Owner) tự cấp quyền, bật Vị trí và ghi vị trí 10 phút một lần, giữ 7 ngày trong máy. Tab **Vị trí** trên bảng điều khiển lấy bản mới nhất hoặc lịch sử, bấm đúp để mở Google Maps. Chỉ lấy được khi tablet đang ở cùng mạng; vị trí ghi lúc ra ngoài được xem khi máy về. Trong nhà sai số có thể lớn hoặc không có vị trí. Android 10 cần tự bật Vị trí trong Cài đặt. Hãy thông báo cho người dùng rằng máy có ghi vị trí.

## Duyệt cài ứng dụng (tablet)

Tablet **mặc định khóa cài đặt** từ khi agent chạy; chỉ bảng điều khiển mở được (tab **Cài ứng dụng**, **Mở khóa**). Người dùng mở LanAdmin Agent, bấm **Xin cài ứng dụng**; bảng điều khiển đang mở trong cùng mạng sẽ kêu và hiện số yêu cầu. **Duyệt** cho cài một ứng dụng từ CH Play trong 10 phút; **Từ chối** thì không. File APK ngoài luôn bị cấm khi đang khóa. Khi khóa, cập nhật ứng dụng và lệnh `adb install` cũng có thể bị chặn, nên hãy **Mở khóa** trước khi cập nhật agent.

## Cảnh báo gửi file và ứng dụng chỉ cho chat (Windows)

Tab **Cảnh báo file**: báo khi người dùng mở hộp chọn file trong ứng dụng chat, email hoặc trình duyệt, hoặc chép file ra USB. **Ứng dụng chỉ cho chat...** nhập tên tiến trình (ví dụ `Zalo.exe`): hộp chọn file bị đóng ngay và file trong bộ nhớ tạm bị xóa khi ứng dụng đó đang mở. Đây là rào cản, không phải chống thất thoát dữ liệu: **kéo thả file, điện thoại, và phần mềm không dùng hộp chọn file của Windows vẫn gửi được**; người dùng cũng có thể tắt agent bằng Task Manager. Tab **Báo cáo** có biểu đồ theo máy và theo ngày.

## Quản lý nhiều đơn vị qua VPN

Nối các đơn vị về trụ sở bằng VPN giữa các router (LAN-to-LAN), mỗi đơn vị một dải IP riêng. Trên bảng điều khiển bấm **Đơn vị** và nhập mỗi dòng `Tên đơn vị = dải IP`, ví dụ `Chi nhánh A = 192.168.10.0/24` (mỗi dải tối đa 1024 địa chỉ, tổng tối đa 4096). Bảng điều khiển hỏi trực tiếp từng địa chỉ nên máy, yêu cầu cài ứng dụng và cảnh báo file ở đơn vị khác tự hiện. Chọn đơn vị ở ô trên danh sách máy; lệnh chỉ chạy trên máy đang hiện. Máy thêm tay được lưu lại.

VPN phải cho đi UDP 47801, TCP 47800 và 47802 (cả hai chiều trả lời). Máy Windows phải để mạng là Private hoặc Domain. Agent không cần cập nhật cho tính năng này.

## Quét IP và Active Directory

Tab **Quét IP / AD**. **Quét IP**: nhập dải (ví dụ `192.168.1.0/24`, tối đa 1024 địa chỉ) để thấy máy nào phản hồi và máy nào đã có agent. **Lấy máy từ AD**: đọc danh sách máy tính (tên, hệ điều hành, OU) từ Domain Controller rồi kiểm tra từng máy. Bảng điều khiển chạy trên máy đã vào domain thì để trống cả ba ô; nếu không thì nhập địa chỉ DC, tài khoản (`TENDOMAIN\ten`) và mật khẩu; tài khoản domain thường là đủ, không cần Domain Admin. Mật khẩu không được lưu. Tick máy rồi bấm **Thêm máy đã tick vào danh sách**. Máy chưa có agent vẫn phải cài agent mới điều khiển được.

## Máy đổi IP

Bảng điều khiển nhớ hostname của máy đã thêm (khi máy trả lời lần đầu). Nếu cùng hostname trả lời ở IP khác (cùng mạng, trong dải của đơn vị, hoặc tìm được qua DNS) thì dưới danh sách máy hiện **máy đổi IP - bấm để xem** để bạn xác nhận cập nhật. Máy trùng tên thì không gợi ý. Máy ở ngoài các dải và không có trong DNS thì không tìm lại được.

## Điều khiển cửa sổ chạy quyền Administrator (Windows)

Bản **Cài cố định** tự chạy lúc đăng nhập với quyền cao nhất của người dùng, nên người thuộc nhóm Administrators thì điều khiển được cả cửa sổ chạy quyền Administrator. Máy đã cài bản cũ phải cài đè: chạy file exe mới với lệnh `LanAdmin.Agent.exe --install` (bấm đúp không thôi thì không cài đè). Tài khoản thường, màn hình khóa và hộp thoại UAC vẫn không điều khiển được. Lưu ý: ai biết mật khẩu agent thì có thể thao tác với quyền Administrator trên máy đó, nên đặt mật khẩu dài.

## Xóa máy khỏi giám sát

Tick máy rồi bấm **Xóa máy đã tick** (hoặc **Menu** trên ảnh máy). Máy không hiện lại khi quét; khôi phục trong mục **Đơn vị** bằng cách xóa dòng ở ô "Máy đã xóa". Đây chỉ là ẩn trên bảng điều khiển này: muốn dừng hẳn thì gỡ agent trên máy (Windows: biểu tượng khiên, **Gỡ agent**; tablet: mở LanAdmin Agent, **Gỡ quản lý**).

## Tiết kiệm băng thông khi xem màn hình

Màn hình không đổi thì agent không gửi lại ảnh, và ô ảnh bị cuộn khuất không được chụp. Cần cập nhật cả agent và bảng điều khiển; bản cũ và mới vẫn dùng chung được.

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

---

Bản quyền © 2026 tranhait.id.vn

## Kiểm tra lỗi trên Windows

Chép `tools/KIEM-TRA.bat` và `tools/kiem-tra.ps1` vào cùng thư mục với file exe, chạy file `.bat` bằng quyền Administrator. Công cụ chỉ đọc thông tin và ghi ra `ket-qua-kiem-tra.txt`.
