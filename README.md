# Loa Xịn

Trình phát nhạc có bộ xử lý âm thanh: sub, bass, giọng hát, treble, EQ 10 dải, âm trường, chống rè. Chạy ngay trên máy, không cần cài đặt, không cần mạng, nhạc không bị gửi đi đâu.

## Cách dùng

1. Tải `index.html` về máy, bấm đúp để mở bằng Chrome hoặc Edge.
2. Bấm **Nghe thử nhạc mẫu**, hoặc **Mở nhạc** / kéo thả file (MP3, FLAC, WAV, M4A, OGG...).
3. Chọn **Tai nghe**, **Loa laptop / loa nhỏ** hoặc **Loa lớn / có sub** cho đúng thiết bị.
4. Chọn kiểu âm rồi chỉnh thêm: kéo thanh trượt, bấm thẳng vào vị trí muốn tới, hoặc dùng nút − / + để nhích từng nấc (giữ để chạy nhanh). Bấm đúp vào thanh để về mặc định.
5. Bấm **Nghe tiếng gốc** để so sánh trước và sau.

**YouTube, Spotify web...:** bấm **Lấy tiếng từ tab trình duyệt**, chọn tab đang phát và bật chia sẻ âm thanh. Chỉ có trên Chrome/Edge máy tính. Nội dung có bảo vệ bản quyền (DRM) có thể không lấy được.

**Mọi ứng dụng trên Windows:** cài [Equalizer APO](https://sourceforge.net/projects/equalizerapo/), bấm **Tải cấu hình Equalizer APO**, chép `loa-xin.txt` vào thư mục `config` của nó, rồi thêm dòng `Include: loa-xin.txt` vào `config.txt`. File chỉ gồm sub, bass, giọng, treble và EQ. Khi dùng cách này, chọn kiểu "Nguyên bản" trong trang để không bị xử lý hai lần.

## Lưu ý

- Phần mềm không thay được phần cứng: loa nhỏ vẫn không phát ra sub thật, "Bass ảo" chỉ đánh lừa tai bằng các hài âm.
- Đèn **Chống rè** sáng liên tục nghĩa là đang tăng quá nhiều, nên giảm Sub/Bass hoặc âm lượng.
- Nghe tai nghe to trong thời gian dài có thể hại thính lực.

## Bản .exe cho Windows

`LoaXin.exe` chứa sẵn `index.html`. Khi chạy, nó chép giao diện vào `%LocalAppData%\LoaXin` rồi mở thành cửa sổ riêng bằng Edge (hoặc Chrome) có sẵn trên máy. Không cần cài đặt, không cần quyền quản trị. Muốn gỡ thì xóa file `.exe` và thư mục đó.

File chưa có chữ ký số nên Windows có thể hiện "Windows protected your PC": bấm **More info** rồi **Run anyway**.

Tự đóng gói lại (cần Go): `sh windows/build.sh`, kết quả nằm ở `dist/LoaXin.exe`.

## Đo chất âm

`node tests/do-am-thanh.js` in bảng đo từng kiểu âm trên từng thiết bị: bass có kéo giọng xuống không, độ méo, độ gắt, độ động, bass ngưng nhanh hay ngân, độ tách trái/phải, độ đục. Đây là số đo tín hiệu, không thay cho việc nghe thật.

## Kiểm thử

Chạy `node --test` (cần Node 22 trở lên). Bộ xử lý nằm trong thẻ `<script id="dsp">` của `index.html`.
