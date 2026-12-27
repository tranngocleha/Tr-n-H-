# Remote tivi Samsung

Điều khiển tivi Samsung thông minh (Tizen, khoảng 2016 trở đi) từ máy tính cùng mạng LAN. Chỉ cần Python 3.8 trở lên, không phải cài thêm thư viện.

## Dùng

1. Cài [Python](https://www.python.org/downloads/) (trên Windows, đánh dấu **Add python.exe to PATH**).
2. Bật tivi, mở cửa sổ remote:

   ```bash
   python samsung_remote.py
   ```

3. Bấm **Kết nối**, rồi chọn **Cho phép** trên màn hình tivi. Chỉ phải làm lần đầu.

IP mặc định là `10.10.254.17`; sửa ở ô **IP tivi** hoặc thêm `--ip`. Phím mũi tên, Enter, Backspace, Esc, Home, Page Up/Down trên bàn phím cũng dùng được.

Dùng bằng lệnh:

```bash
python samsung_remote.py info
python samsung_remote.py volup volup mute
python samsung_remote.py --help
```

## Khi menu và ứng dụng chậm

Phần **Ứng dụng** bên phải cửa sổ giúp giảm chờ đợi:

| Nút | Lệnh | Việc làm |
|---|---|---|
| **Tải danh sách ứng dụng** | `apps` | Đọc danh sách trên tivi và lưu lại cho lần sau |
| **Mở ứng dụng** (hoặc bấm đúp) | `open:youtube` | Mở thẳng, không qua menu |
| **Dọn ứng dụng chạy nền** | `cleanup` | Đóng ứng dụng đang chạy mà không hiện trên màn hình |
| **Đo tốc độ** | `speed` | Tách thời gian chờ mạng và thời gian tivi xử lý |
| **Khởi động lại tivi** | `restart` | Giữ phím nguồn 7 giây, rồi kiểm tra tivi có bật lại không |

Công cụ không xóa được bộ nhớ đệm, không dọn được dung lượng và không tăng được sức mạnh phần cứng: tivi không cho làm các việc này qua mạng. Tùy đời máy, tivi có thể từ chối một số lệnh ở trên; chương trình sẽ báo khi đó.

## Lưu ý

- **Bật** dùng Wake-on-LAN: phải kết nối thành công ít nhất một lần, tivi phải bật mục *Bật nguồn bằng thiết bị di động*, và máy tính phải cùng mạng con với tivi.
- Mã cho phép của tivi lưu ở `.samsung_remote.json` trong thư mục người dùng. Xóa file này để ghép nối lại.
- Tivi dùng chứng chỉ tự ký nên chương trình không xác minh được chứng chỉ. Chỉ dùng trong mạng tin cậy.
