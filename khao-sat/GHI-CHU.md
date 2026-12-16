# KhảoSát — ghi chú xây dựng

Chương trình một file (`index.html`, không phụ thuộc thư viện) để vẽ mặt bằng, đặt camera / Wi-Fi / loa, xem vùng phủ và xuất báo giá. Mở thẳng file bằng trình duyệt là chạy. Dự án tự lưu trong `localStorage` của trình duyệt.

## Bố cục giao diện
Lưới CSS 4 hàng × 3 cột:

| Vùng | Nội dung |
|---|---|
| Thanh trên | tên dự án, mới / hoàn tác / làm lại, mở–lưu `.json`, PNG, báo giá, đổi giao diện sáng/tối |
| Cột trái | công cụ (Chọn, Kéo, Tường, Phòng, Đo), danh mục thiết bị, vật liệu tường |
| Thanh phụ | tab tầng, bật/tắt lớp (Camera, Wi-Fi, Âm thanh, Nhãn, Lưới) |
| Canvas giữa | bản vẽ, chú giải màu (HUD) |
| Cột phải | tổng hợp tầng, % vùng phủ, cảnh báo, thuộc tính đối tượng đang chọn, tham số tính toán |
| Thanh dưới | số đối tượng, toạ độ chuột, mức zoom, phím tắt |

## Mô hình dữ liệu
Đơn vị là **mét**; chỉ đổi sang pixel khi vẽ (`w2s` / `s2w`, zoom `view.s` px/m).

```
S = { name, floors:[{ name, height, walls[], rooms[], devices[], openings[], bg }], cur, cfg, prices }
wall   = { id, x1,y1,x2,y2, mat }
room   = { id, x,y,w,h, name }
opening= { id, wall:<id tường>, type, s, w, swing, hinge, open }   // s = vị trí tâm (m từ đầu tường), w = bề rộng (m)
bg     = { id:<id ảnh>, cx,cy, w, ar, rot, opacity, locked, invert }   // tâm ảnh (m), bề rộng thực (m), ar = cao/rộng
device = { id, type: cam|ap|spk|nvr, model, x,y, name, rot?, fov?, range?, tx?, spl? }
```

Hoàn tác/làm lại: chụp `JSON.stringify(S)` trước mỗi thao tác (tối đa 100 bước).

## Ảnh nền
- Mỗi tầng có tối đa một ảnh nền (ảnh chụp hoặc bản vẽ mặt bằng, PNG/JPG). Thêm bằng nút "Thêm ảnh nền…" hoặc kéo thả file vào khung vẽ.
- Ảnh được thu nhỏ về tối đa 2400 px, nén JPEG khi nạp để nhẹ khi lưu. PDF chưa được hỗ trợ (hãy xuất trang PDF thành ảnh trước).
- **Chỉnh tỉ lệ (K):** bấm 2 điểm trên ảnh có khoảng cách đã biết (ví dụ chiều dài một bức tường), nhập khoảng cách thật. Ảnh co giãn quanh điểm đầu; tường / thiết bị đã vẽ không bị đổi.
- **Căn / dời (B):** kéo để di chuyển ảnh. Bảng thuộc tính có độ mờ, bề rộng thực, xoay (°), đảo màu, khoá vị trí, xoá ảnh.
- Dữ liệu ảnh nằm trong sổ `IMGS` (id → data URL), không nằm trong `S`, nên các bước hoàn tác không phải sao chép ảnh. File `.json` lưu thêm khoá `images`; tự lưu trong trình duyệt dùng khoá `khaosat:img` riêng (quá dung lượng thì báo và nhắc dùng "Lưu .json").
- Ảnh có trong PNG xuất ra; "Đảo màu" dùng `ctx.filter`, trình duyệt không hỗ trợ (Safari cũ) sẽ bỏ qua.

## Cửa đi và cửa sổ
- Cửa gắn vào một **bức tường** (theo id) nên di chuyển / xoá tường thì cửa đi theo / bị xoá theo. Dữ liệu cũ chưa có `openings` vẫn mở được.
- 6 loại: cửa đi gỗ, cửa kính lùa, lối đi (không cửa), cửa cuốn/sắt, cửa sổ, cửa sổ lớn / vách kính (`OPEN_TYPES`).
- Đặt: phím **D** (cửa đi) / **N** (cửa sổ) hoặc chọn loại ở cột trái, rồi bấm gần một bức tường. Con trỏ hiện cửa "ma" bám tường (đỏ nếu không đủ chỗ hoặc trùng cửa khác).
- Kéo cửa để trượt dọc tường; chỉnh loại, bề rộng, vị trí, trạng thái đóng/mở, chiều mở, bản lề ở bảng thuộc tính.
- Ô cửa được **cắt khỏi tường** khi vẽ, và tham gia tính toán:
  - Wi-Fi: tia đi qua ô cửa dùng suy hao của cửa (lối đi 0 dB, cửa gỗ 3 dB, cửa sổ 4 dB, cửa sắt 20 dB; cửa đang mở 0 dB) thay vì suy hao của tường.
  - Camera: nhìn xuyên được qua lối đi, cửa kính, cửa sổ và cửa đang mở; cửa gỗ / cửa sắt đóng thì chặn.
- Cửa (trừ lối đi) được đưa vào báo giá.

## Cách tính
- **Vùng nhìn camera**: bắn 56 tia trong góc nhìn, mỗi tia dừng ở tường gần nhất (kính không chắn) hoặc ở tầm xa → ra một đa giác.
- **Wi-Fi**: `RSSI = Tx − 40 − 10·n·log10(d) − Σ suy hao tường` (mỗi tường cắt đường thẳng từ AP tới điểm đo). Lấy AP mạnh nhất. Heatmap tính theo ô 8–18 px trong khung nhìn hiện tại.
- **Loa**: bán kính nghe rõ `d = 10^((SPL − (ồn nền + 10)) / 20)`; chưa tính tường chắn.
- **% vùng phủ**: lấy mẫu mỗi 0,5 m trong các "Phòng", đếm điểm thoả điều kiện. Vì vậy cần vẽ Phòng thì mới có phần trăm.
- **Cảnh báo**: AP đặt quá gần nhau (< 4 m), có camera nhưng thiếu đầu ghi, đầu ghi ít kênh hơn số camera.

## Giới hạn hiện tại
- Chỉ là ước lượng lý thuyết, cần đo thực tế (Wi-Fi) trước khi thi công.
- Sóng Wi-Fi giữa các tầng chưa được tính; mỗi tầng tính độc lập.
- Cửa chỉ trượt trong cùng một bức tường (muốn sang tường khác thì xoá và đặt lại); chưa có đi dây, nhập DXF / PDF, xuất Excel / DXF / PDF khung tên.
- Đơn giá trong danh mục là số tham khảo, sửa được trong hộp thoại báo giá.

## Hướng mở rộng gợi ý
1. Đi dây tự động bám tường, tính chiều dài cáp và dung lượng lưu trữ theo độ phân giải.
2. Ráp nhiều tầng cùng mốc (căn ảnh nền các tầng chồng nhau), tính sóng Wi-Fi xuyên sàn.
3. Tài khoản + lưu trên máy chủ (hiện chỉ lưu trong trình duyệt và file `.json`).
4. Chuẩn DORI (px/m) cho vùng nhận diện camera.
