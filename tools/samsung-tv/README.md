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

## Lưu ý

- **Bật** dùng Wake-on-LAN: phải kết nối thành công ít nhất một lần, tivi phải bật mục *Bật nguồn bằng thiết bị di động*, và máy tính phải cùng mạng con với tivi.
- Mã cho phép của tivi lưu ở `.samsung_remote.json` trong thư mục người dùng. Xóa file này để ghép nối lại.
- Tivi dùng chứng chỉ tự ký nên chương trình không xác minh được chứng chỉ. Chỉ dùng trong mạng tin cậy.
