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
S = { name, floors:[{ name, height, walls[], rooms[], voids[], devices[], openings[], cables[], bg }], cur, cfg, prices }
wall   = { id, x1,y1,x2,y2, mat }
room   = { id, x,y,w,h, name }
void   = { id, x,y,w,h, name }   // giếng trời: lỗ khoét ở SÀN NẰM TRÊN tầng chứa nó (giữa tầng i và i+1)
opening= { id, wall:<id tường>, type, s, w, swing, hinge, open }   // s = vị trí tâm (m từ đầu tường), w = bề rộng (m)
bg     = { id:<id ảnh>, cx,cy, w, ar, rot, opacity, locked, invert }   // tâm ảnh (m), bề rộng thực (m), ar = cao/rộng
cable  = { id, chain, from:<id thiết bị>, to:<id đầu ghi/switch/amply/trục>, type: cat6|audio, pts:[[x,y]…], auto, rise? }   // pts = các điểm gấp ở giữa; chain nối các đoạn của một dây liên tầng
device = { id, type: cam|ap|spk|nvr|shaft, model, x,y, name, rot?, fov?, range?, tx?, spl?, key? }   // key = mã trục (chỉ loại shaft)
```

Hoàn tác/làm lại: chụp `JSON.stringify(S)` trước mỗi thao tác (tối đa 100 bước).

## Đi dây cáp
- **Nối về đâu:** camera và AP về *switch PoE* (nếu không có thì về *đầu ghi*), loa về *amply*. Vai trò (`role`: nvr / switch / amp) và số cổng (`ports`) khai báo trong `CATALOG.nvr`. Mỗi thiết bị có tối đa một dây.
- **Tự đi dây** (nút ở cột trái): chạy thuật toán A* trên lưới 0,25 m (tự thô hơn nếu mặt bằng quá lớn), mỗi dây thử 3 nút đích gần nhất rồi lấy tuyến rẻ nhất. Chi phí: mỗi bước = chiều dài, rẽ +0,5 m, cắt tường +10 m, đi qua ô cửa +1,5 m, đi dọc theo tường không phạt → dây ưu tiên chui qua cửa / lối đi và đi gọn theo các góc vuông. Dây vẽ tay không bị ghi đè.
- **Vẽ tay (C):** bấm thiết bị nguồn → bấm các điểm gấp (giữ Shift để ép thẳng) → bấm nút đích. Nối sai loại (ví dụ loa → switch) bị từ chối.
- **Chỉnh:** chọn dây rồi kéo các chấm tròn để dời điểm gấp (dây chuyển sang "vẽ tay"); nút "Dò lại đường tự động" đưa về tuyến tự động. Kéo thiết bị thì các dây tự động nối với nó tự dò lại.
- **Chiều dài** = (đường đi + 2 × leo tường) × (1 + dự phòng); hai tham số nằm ở "Tham số tính toán" (mặc định 2,5 m và 10%). Nút "Bảng dây" liệt kê từng dây, tổng theo loại và xuất CSV; báo giá tự thêm cuộn Cat6 (305 m) và dây loa (100 m).
- **Trục kỹ thuật (liên tầng):** đặt thiết bị "Trục kỹ thuật" ở mỗi tầng; các trục **cùng mã** (T1, T2…) được coi là một trục xuyên các tầng. Nút "Nhân trục sang các tầng khác" ở bảng thuộc tính copy trục đúng toạ độ sang mọi tầng còn thiếu.
  - Thiết bị ở tầng **không có** đầu ghi / switch / amply sẽ được tự đi dây: thiết bị → trục (tầng của nó) → dọc trục → trục (tầng đích) → nút đích. Thuật toán thử mọi tầng có nút đích phù hợp và mọi trục chung mã, lấy tổng chi phí nhỏ nhất (đường ngang hai tầng + chiều cao đi trong trục).
  - Mỗi dây liên tầng là **một chuỗi các đoạn**, mỗi đoạn nằm trên tầng của nó (cùng `chain`); đoạn tầng đích mang `rise` = tổng chiều cao các tầng giữa hai tầng (`height` của tầng, mặc định 3,6 m). Xoá một đoạn, thiết bị đầu / cuối hoặc trục thì cả chuỗi bị xoá.
  - Leo tường chỉ tính ở đầu nối vào thiết bị, không tính ở đầu vào trục. Chỉ tự động; chưa vẽ tay dây liên tầng.
- **Cảnh báo:** thiết bị chưa có dây, tầng không có nút đích và không có trục, trục cùng mã lệch vị trí > 0,5 m giữa các tầng, dây Cat6 cả chuỗi dài hơn 90 m, đầu ghi / switch nhận nhiều dây hơn số cổng, dây xuyên tường không qua cửa.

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

## Lưu trữ ghi hình và PoE
Nút **Lưu trữ & PoE…** ở cột trái (nhóm *Phân tích*) mở hộp thoại tính toán; tham số sửa ngay trong hộp thoại, bảng tính lại tức thì và có thể hoàn tác.
- **Tham số dự án** (`S.cfg`): `days` số ngày lưu, `hours` giờ ghi/ngày, `fps`, `codec` (h265|h264), `rec` (cont|motion), `reserve` % dự phòng, `hddTB` dung lượng ổ. Dự án cũ thiếu khoá nào thì `afterLoad` điền mặc định.
- **Bitrate** (`RES_MBPS`, mức H.264 · 25 fps): 2MP 4 · 4MP 8 · 5MP 10 · 8MP 16 Mbps. `Mbps = RES_MBPS × hệ số codec (H.265 = 0,55) × fps / 25`. Số này là ước lượng thực dụng, không phải thông số hãng.
- **Dung lượng**: `GB/ngày = Mbps / 8 × 3600 × giờ / 1024 × hệ số ghi` (liên tục 1, theo chuyển động 0,35). Mỗi đầu ghi: `TB = GB/ngày × số ngày / 1024 × (1 + dự phòng)`, `số ổ = ⌈TB / (ổ × 0,909)⌉` (ổ ghi nhãn 8 TB chỉ dùng được ≈ 7,3 TB).
- **Camera → đầu ghi** (`allocRecording`): camera có `nvr` (chọn tay trong bảng thuộc tính) thì theo đó; còn lại chọn đầu ghi `role:'nvr'` gần nhất còn kênh trống (khác tầng bị phạt 1000 m). Hết kênh thì camera ở trạng thái *chưa gán*. Chọn tay không bị giới hạn kênh để còn báo "quá kênh".
- **Ghi đè theo camera**: `res`, `fps`, `codec`, `rec`, `nvr` trên từng `device` camera; để trống = theo mẫu / mặc định dự án (khoá bị xoá khỏi dữ liệu).
- **PoE** (`poeCalc`): mỗi dây cat6 kết thúc ở thiết bị có `budget` (switch và NVR — NVR trong danh mục coi như có PoE tích hợp) được quy về camera/AP gốc, kể cả dây đi qua trục kỹ thuật nhiều tầng (`chainOf`). Tải = tổng `powerW` các thiết bị; so với `budget`. Chuẩn cần: ≤ 12,95 W → af, ≤ 25,5 W → at, còn lại bt; thiết bị cần chuẩn cao hơn chuẩn `poe` của switch thì cảnh báo. `powerW` là mức tối đa tham khảo của từng mẫu.
- **Cảnh báo** (cột phải): camera chưa gán, quá kênh, quá băng thông vào (`inMbps`), thiếu khay (`bays`), ổ lớn hơn mức đầu ghi hỗ trợ (`maxTB`), switch quá tải (> 100 %) hoặc gần đầy (> 80 %), chuẩn PoE thấp.
- **Báo giá**: tự thêm dòng *Ổ cứng giám sát N TB* (450.000 đ/TB, sửa được) với số lượng = tổng số ổ.
- **Excel**: trang *Lưu trữ* (ô tham số B4:B7 là nguồn cho công thức GB/ngày, TB, số ổ) và trang *PoE* (SUMIF/COUNTIF theo nhãn "Tầng · tên").

---
## Xuất bản vẽ DXF
Nút **Xuất DXF…** (cột trái, nhóm *Phân tích*) → `dxfBuild(opts)` ghi file DXF dạng chữ, bản R12 (`AC1009`, không cần handle nên đơn giản và tương thích rộng). Kiểm tra bằng `ezdxf` (`recover` và `audit` không lỗi) và render thử.
- **Toạ độ**: đổi mét → mm / cm / m; trục Y đảo dấu (DXF hướng lên). Tầng đầu giữ nguyên toạ độ nên nhập lại với "giống lần nhập trước" khớp gốc; khi xuất *tất cả tầng* các tầng xếp cạnh nhau (cách 4 m), lớp có tiền tố `T1-`, `T2-`.
- **Tường**, 3 kiểu: *Nét đôi* (hai mặt tường theo bề dày vật liệu `DXF_TH`, nắp ở mép cửa, phần mặt tường nằm trong thân tường khác bị cắt bỏ nên góc L / chữ T sạch); *Một nét dày* (POLYLINE có độ rộng = bề dày); *Đường tim* (một nét mảnh, nhập lại vào chính ứng dụng cho đúng toạ độ cũ). Nhập lại file nét đôi dựa vào "Gộp tường 2 nét" nên chỉ gần đúng (tường kính rất mỏng dễ bị gộp lệch).
- **Cửa**: tường được cắt lỗ; cửa gỗ có cánh + cung mở (đổi góc sang hệ Y ngược), cửa kính 2 lá, cửa cuốn nét đứt, cửa sổ 3 nét.
- **Lớp** (tên ASCII, màu ACI): `WALL, DOOR, WINDOW, ROOM, ROOM-TEXT, VOID, CAM, CAM-FOV, AP, SPK, EQUIP, SHAFT, CABLE-CAT6, CABLE-AUDIO, TEXT`. Vùng nhìn camera xuất đúng đa giác đã trừ tường che (`visionPoly`); dây cáp xuất theo đường đã đi.
- **Chữ**: mặc định bỏ dấu tiếng Việt (mọi phần mềm đọc được); tuỳ chọn giữ dấu bằng mã `\U+XXXX` (AutoCAD, LibreOffice hiểu; một số trình xem miễn phí hiện nguyên mã).
- **BLOCK**: mặc định ký hiệu thiết bị là 7 khối `KS_CAM, KS_AP, KS_SPK, KS_SHAFT, KS_NVR` (hộp có khay ổ cứng), `KS_SWITCH` (chữ nhật dài có hàng cổng), `KS_AMP` (tam giác khuếch đại) — thiết bị đầu ghi chọn khối theo vai trò `roleOf`; `KS_EQUIP` chỉ còn là khối dự phòng cho vai trò lạ (vẽ trên lớp `0` nên thừa hưởng màu / lớp của `INSERT`), mỗi thiết bị là một `INSERT`; camera quay theo hướng (`50` = −rot). Sửa định nghĩa khối trong CAD thì mọi ký hiệu đổi theo. Bỏ tick thì xuất nét rời như trước. Mỗi khối có 20 thuộc tính: `NAME` (tên thiết bị, hiện chữ), `MODEL` (tên model trong danh mục), `FLOOR` (tên tầng), `POWER_W` (công suất PoE, W — `poeW`, 0 nếu thiết bị không dùng PoE) `PRICE_VND` (đơn giá đã tính cả giá bạn sửa trong báo giá), `CABLE_TYPE` (Cáp mạng Cat6 / Dây loa; `-` với thiết bị không phải đầu nguồn) và `CABLE_M` (chiều dài cả tuyến dây của thiết bị đó tới nút nhận, gồm leo tường, dự phòng và các đoạn qua trục kỹ thuật ở tầng khác, giống Bảng dây; cộng cột này trên mọi tầng ra đúng tổng cáp) `RECORDER` (đầu ghi lưu hình của camera, đúng phân bổ ở hộp thoại Lưu trữ gồm cả phần chọn tay; `-` với thiết bị khác) và `UPLINK` (đầu ghi / switch / amply nơi tuyến dây kết thúc, đi theo chuỗi dây qua trục kỹ thuật sang tầng khác, khớp bảng PoE) và, chỉ với camera, `BITRATE_MBPS` (tốc độ bit theo độ phân giải / codec / fps, `camMbps`), `GB_DAY` (dung lượng 1 ngày, `camGBday`) và `TB_TOTAL` (cả dự án: số ngày lưu và % dự phòng trong cấu hình; `-` với thiết bị khác) ; riêng đầu ghi / switch / amply (`KS_NVR`, `KS_SWITCH`, `KS_AMP`) có `PORTS_USED` (số tuyến dây kết thúc tại thiết bị, tính theo chuỗi dây), `PORTS_TOTAL`, `POE_USED_W` / `POE_BUDGET_W` (khớp bảng PoE), `REC_CH` (số kênh đang ghi), `HDD_NEED` / `HDD_BAYS` / `TB_NEED` (ổ cứng cần, số khay, dung lượng — khớp hộp thoại Lưu trữ); trường không áp dụng ghi `-` — mười chín thuộc tính sau ẩn (cờ `70`=1) để không rối bản vẽ nhưng vẫn trích được. `NAME` (CAM 01, AP 02…) là thuộc tính của khối (`ATTDEF` trong khối + `ATTRIB` sau mỗi `INSERT`, nằm trên lớp `TEXT`, đặt ở góc không xoay) nên đổi tên / trích bảng thiết bị bằng lệnh ATTEXT, EATTEDIT trong CAD được. Khi bỏ tick BLOCK thì nhãn là TEXT rời.
- **Bảng thiết bị** (tick mặc định bật, lớp `TABLE`): đặt bên phải bản vẽ (sau tầng cuối), gom theo model như báo giá — STT, loại, model, số lượng, đơn giá (đã tính giá bạn sửa), thành tiền, công suất PoE — kèm dòng *Tổng thiết bị* (không tính trục kỹ thuật) và tổng chiều dài cáp Cat6 / dây loa của các tầng được xuất. Vẽ bằng LINE + TEXT (số canh phải bằng `72/11`), chữ không dấu. Tổng khớp báo giá (15.980.000 đ cho 2 tầng mẫu).
- **Khung bản vẽ + khung tên** (tick, mặc định tắt; lớp `FRAME`): khổ A4–A1 ngang, lề trái 20 mm / các lề khác 10 mm, dải khung tên cao 32 mm ở đáy gồm Đơn vị thiết kế · Người lập · Dự án · Bản vẽ · Tỉ lệ · Ngày · Khổ giấy · Số tờ. Toàn bộ nội dung (các tầng + bảng thiết bị) nằm trong một tờ; tỉ lệ *Tự chọn* = tỉ lệ chuẩn nhỏ nhất (…50, 75, 100, 150, 200…) để nội dung vừa vùng vẽ, hoặc chọn tay. Khung được vẽ quanh nội dung đã có (kích thước giấy × tỉ lệ × đơn vị), nên in ra đúng tỉ lệ đã ghi. **Mỗi tầng một tờ** (chọn *Tất cả tầng* + *Số tờ: Mỗi tầng một tờ*, mặc định): `dxfBuild` chạy thử từng tầng một mình (`probe`) để biết khung bao, chọn **một tỉ lệ chung** cho mọi tờ (tờ lớn nhất quyết định), rồi dịch (`ox`, `oy`) nội dung từng tầng vào giữa vùng vẽ của tờ của nó; các tờ xếp cạnh nhau (cách 8% bề ngang tờ), mỗi tờ có bảng thiết bị riêng của tầng đó, tên bản vẽ `Mat bang thiet bi - <tên tầng>` (trừ khi bạn nhập tên riêng) và Số tờ `k/n`. Bảng thiết bị, khung được tách thành hàm `drawTable`, `drawFrame` dùng chung cho cả hai chế độ. **Paper space** (tick *Đặt khung vào paper space*, mặc định bật; `o.paper`): khung, khung tên được vẽ trong paper space (thực thể có nhóm `67`=1, đơn vị là **mm giấy**, mỗi tờ một ô cách nhau 20 mm) còn bản vẽ nằm ở model space và được nhìn qua một `VIEWPORT` cho mỗi tờ, đúng tỉ lệ 1:N (`view_height` = chiều cao viewport × N / 1000 × K, tâm = tâm nội dung của tờ). Viewport viết theo định dạng R12 thật của AutoCAD — thuộc tính chính + XDATA `ACAD/MVIEW` (16 trường, trình tự giống bộ ghi R12 của `ezdxf`), kèm viewport số 1 bao toàn paper space; `$TILEMODE`=0 để mở thẳng ở paper space. R12 chỉ có **một** paper space nên các tờ nằm cạnh nhau trong đó. Ở model space, các tầng được xếp cách nhau đúng bề rộng viewport + 20 mm giấy × N để viewport của tầng này không thấy tầng bên cạnh. Tắt tick thì quay về kiểu vẽ khung trong model space. Tên đơn vị, người lập, khổ giấy được nhớ trong `S.titleBlock` cho lần xuất sau.
- Chưa có: ảnh nền, vùng sóng Wi-Fi.

## Chạy trong trang artifact (claude.ai)
Trang có thể đưa lên làm *artifact* (khung cách ly, cấm tải trực tiếp, cấm `confirm()` / `alert()`). Hàm `dl()` tự nhận ra khả năng `downloads` của nền tảng (`claude.use('downloads')`): có thì lưu qua đó, không thì dùng thẻ `<a download>` như thường. Danh sách đuôi file được phép không có `.dxf`, nên DXF được đóng gói `.zip` (`zipStore`) kèm thông báo "giải nén để lấy …". Lưu ý: `confirm()` bị chặn trong khung này nên các hộp xác nhận (thay dự án, mở liên kết chia sẻ…) có thể không hiện — khi dùng thật nên chạy từ GitHub Pages hoặc mở file trực tiếp.

## Đưa lên web (GitHub Pages)
Ứng dụng là một file tĩnh nên đưa lên web không cần build. Trong repo: *Settings → Pages → Build and deployment → Source: Deploy from a branch → Branch: `claude/admiring-ptolemy-wi6kqv`, thư mục `/ (root)` → Save*. Sau 1–2 phút ứng dụng mở ở `https://<tài-khoản>.github.io/<repo>/khao-sat/` (file `index.html` ở gốc repo tự chuyển sang đó). Dùng địa chỉ này để bấm *Chia sẻ…*: liên kết chia sẻ lấy đúng địa chỉ trang đang mở. Khi gộp nhánh vào nhánh chính, đổi *Branch* sang nhánh chính. Dữ liệu dự án vẫn nằm trong trình duyệt của từng người, GitHub chỉ phát file HTML.

## Chia sẻ dự án
Nút **Chia sẻ…** (cột trái, nhóm *Phân tích*) tạo một liên kết chứa **toàn bộ dự án**, không cần máy chủ hay tài khoản.
- **Mã hoá**: `JSON.stringify(S)` (số làm tròn 3 chữ số) → nén `deflate-raw` bằng `CompressionStream` → base64url → đặt vào phần `#` của địa chỉ: `…/index.html#v=1&p=z.<dữ liệu>`. Phần `#` không bao giờ được gửi lên máy chủ web. Trình duyệt không có `CompressionStream` thì dùng tiền tố `r.` (không nén). Dự án mẫu 4,8 KB JSON → liên kết ≈ 1,7 nghìn ký tự.
- **Hai chế độ**: `v=1` *Chỉ xem* — mở ra ở chế độ `RO`: ẩn cột công cụ, khoá kéo thả / xoá / phím tắt, tắt tự lưu (không đè dự án của người nhận), vẫn đổi tầng, bật lớp, xuất PNG / Excel / PDF / báo giá được; thanh trên bản vẽ có nút *Sao chép để chỉnh sửa*. Không có `v=1` — *Cho phép chỉnh sửa*: người nhận được hỏi xác nhận rồi dự án thay thế bản đang lưu, hash được xoá khỏi địa chỉ.
- **Ảnh nền** mặc định không đi kèm (mỗi ảnh vài trăm KB làm liên kết dài hàng trăm nghìn ký tự); có tuỳ chọn *Kèm ảnh nền*. Hộp thoại cảnh báo khi liên kết > 8000 ký tự (một số ứng dụng chat cắt) hoặc > 1,5 triệu ký tự (trình duyệt không mở nổi), và gợi ý dùng file `.json` khi đó.
- **Phải đưa trang lên web**: nếu trang mở bằng `file://` thì liên kết chỉ dùng được trên máy này (hộp thoại có cảnh báo). Nút *Chia sẻ…* của hệ điều hành hiện nếu trình duyệt có `navigator.share`.
- Liên kết là ảnh chụp tại thời điểm tạo, không tự cập nhật khi bạn sửa tiếp. Liên kết bị cắt / hỏng báo "liên kết bị cắt hoặc hỏng".

## Nhập bản vẽ DXF
Nút **Nhập DXF…** (cột trái, nhóm *Phân tích*) đọc file DXF dạng chữ (ASCII) và đưa vào tầng đang xem; không dùng thư viện, `parseDxf` tự đọc cặp mã nhóm / giá trị.
- **Đọc được**: LINE, LWPOLYLINE và POLYLINE 2D (có cung `bulge`), ARC, CIRCLE, INSERT (block, có tỉ lệ / xoay, lồng tối đa 5 cấp; nét ở layer `0` trong block lấy layer của INSERT). **Chưa đọc**: SPLINE, ELLIPSE, HATCH, TEXT, kích thước, DXF nhị phân (báo rõ trong hộp thoại số đối tượng bị bỏ qua).
- **Đơn vị**: lấy từ `$INSUNITS` (in, ft, mm, cm, m); nếu bản vẽ không khai báo thì đoán theo kích thước (> 2000 → mm, > 200 → cm, còn lại m) và cho chọn lại. Trục Y bị lật (DXF hướng lên, chương trình hướng xuống).
- **Theo từng lớp** chọn *Bỏ qua / Tường / Ảnh nền*. Gợi ý mặc định theo tên lớp (wall, tuong, vách… → Tường; dim, text, hatch, furniture… → Bỏ qua; còn lại → Ảnh nền). *Tường* tạo tường thật (có vật liệu chọn ở hộp thoại, bỏ nét trùng và nét ngắn hơn ngưỡng). *Ảnh nền* vẽ các nét lên một ảnh PNG (tối đa 2400 px) đặt đúng kích thước thật làm ảnh nền của tầng — dùng để đồ lại, thay ảnh nền cũ của tầng.
- **Gộp tường 2 nét** (`mergeDouble`): bản vẽ CAD thường vẽ tường bằng hai nét song song; hai nét song song, cách nhau 4 cm – ngưỡng dày (mặc định 0,4 m), chồng nhau ≥ 50 % chiều dài được thay bằng một đường tim; phần dư ≥ 0,3 m được giữ lại. Tối đa 4000 nét mới gộp.
- **Gốc toạ độ**: lần nhập đầu dời góc trên-trái của bản vẽ về (0,0) và nhớ vào `S.dxfOrigin`; các lần sau (ví dụ tầng 2 từ cùng file CAD) mặc định dùng lại đúng gốc đó nên các tầng khớp nhau, có thể bỏ chọn.
- Hộp thoại có ảnh xem trước (tường cam, ảnh nền xám); toàn bộ việc nhập hoàn tác được bằng Ctrl+Z.

## Căn các tầng
Các tính toán liên tầng (Wi-Fi xuyên sàn, trục kỹ thuật, giếng trời) đều giả định mọi tầng dùng chung gốc toạ độ, nên có công cụ để căn chúng cho khớp. Mở ở bảng thuộc tính (bỏ chọn mọi thứ) → mục **Căn các tầng**, hoặc bấm phím **J**.
- **Tầng đối chiếu** (`refFloor`, mặc định là tầng ngay dưới): lớp *Tầng đối chiếu* vẽ mờ ảnh nền của tầng đó, tường (nét tím đứt), trục kỹ thuật (hình thoi), giếng trời và thiết bị (chấm) ngay trên tầng đang xem.
- **Căn theo điểm** (`tool==='align'`): bấm 1 điểm trên tầng này, rồi bấm vị trí đích của nó trên nét tím.
  - *Dời / xoay ảnh nền*: dời ảnh theo vector đó, sau đó có thể bấm thêm cặp điểm thứ hai để xoay + co giãn quanh điểm đích thứ nhất (`alignSimilar`: `k = |q2−q1| / |p2−q1|`, góc = chênh góc hai vector). Chỉ ảnh nền thay đổi, tường / thiết bị giữ nguyên.
  - *Dời cả tầng*: dời toàn bộ nội dung của tầng (tường, phòng, giếng, thiết bị, điểm gấp của dây, ảnh nền) bằng `shiftFloor`. Dùng khi cả tầng được vẽ lệch gốc.
- **Chép vị trí ảnh nền** từ tầng đối chiếu: chép tâm và góc xoay; chép cả bề rộng nếu hai ảnh cùng tỉ lệ khung.
- Mọi thao tác hoàn tác được (Ctrl+Z). Esc kết thúc căn khi đã khớp sau cặp điểm đầu.

## Xuất PDF
- Nút **Xuất PDF…** (cột trái, nhóm *Phân tích*) mở hộp chọn nội dung: tổng hợp + cảnh báo, mặt bằng từng tầng, báo giá, bảng đi dây, lưu trữ & PoE. Khổ A4 ngang.
- **Không dùng thư viện, không nhúng phông**: mỗi trang được vẽ ra canvas 1754×1240 px (150 dpi) bằng `pdfPage`, đổi sang JPEG rồi `buildPdf` đóng gói tay (catalog, pages, mỗi trang một ảnh `DCTDecode`, bảng xref). Nhờ vậy tiếng Việt luôn đúng; đổi lại chữ trong PDF là ảnh, không chọn / sao chép được.
- **Bảng nhiều dòng** được cắt trang bằng `pdfFlow` (chiều cao hàng cố định; sang trang mới thì lặp lại hàng tiêu đề, không để tiêu đề mục mồ côi cuối trang).
- **Mặt bằng**: `capturePlan` mượn chính bộ vẽ trên màn hình — tạm đổi `W/H/dpr`, đặt giao diện sáng, bỏ chọn, `fit()` + `render()`, chép ra canvas rồi khôi phục (`resize()`). Vì vậy in đúng theo các **lớp đang bật** (Wi-Fi, DORI, dây cáp, ảnh nền…). Cột phải có số liệu tầng, % phủ và chú giải (`hudRows`); dưới bản vẽ có thước tỉ lệ.
- Đã kiểm tra bằng `pdfinfo` / `pypdf` (hợp lệ, A4) và xem ảnh các trang.

## Xuất Excel
- Nút **Excel** ở thanh trên xuất một file `.xlsx` gồm 10–11 trang (thêm *Giếng trời* khi có): *Tổng quan* (tham số, tổng hợp theo tầng, % vùng phủ, cảnh báo), *Báo giá*, *Thiết bị*, *Bảng dây*, *DORI*, *Lưu trữ*, *PoE*, *Cửa*, *Tường*, *Phòng*.
- File được dựng hoàn toàn trong trình duyệt, không dùng thư viện: `buildXlsx()` tạo các trang tính SpreadsheetML (chuỗi nội tuyến, 13 kiểu ô, cố định hàng tiêu đề) rồi `zipStore()` đóng gói ZIP không nén (tự tính CRC-32).
- Thành tiền, tổng, tổng chiều dài dây, số cuộn cáp, diện tích phòng là **công thức Excel thật** (sửa đơn giá hoặc dự phòng thì tự tính lại); mỗi công thức có kèm giá trị đã tính sẵn nên xem trước vẫn đúng. Workbook đặt `fullCalcOnLoad`.
- Đã kiểm tra bằng openpyxl (đọc được) và LibreOffice (tính lại 97 công thức, khớp giá trị đã lưu).
- Tên file xuất ra (xlsx, json, png, csv) được bỏ dấu tiếng Việt vì một số trình duyệt bỏ qua tên có dấu và đặt là "download".

## Cách tính
- **Vùng nhìn camera**: bắn 56 tia trong góc nhìn, mỗi tia dừng ở tường gần nhất (kính không chắn) hoặc ở tầm xa → ra một đa giác.
- **Wi-Fi**: `RSSI = Tx − 40 − 10·n·log10(d) − Σ suy hao tường` (mỗi tường cắt đường thẳng từ AP tới điểm đo). Lấy AP mạnh nhất. Heatmap tính theo ô 8–18 px trong khung nhìn hiện tại.
- **Wi-Fi xuyên sàn** (`apList`, bật/tắt bằng `S.cfg.xfloor`): khi xem một tầng, AP của mọi tầng đều góp sóng. Mặt bằng các tầng coi như cùng gốc toạ độ. `RSSI = Tx − 40 − 10·n·log10(d3D) − Σ tường − k × floorLoss`, trong đó `d3D` có tính chênh cao tầng (`riseBetween`, theo `height` từng tầng), `k` là số sàn bị xuyên qua (mặc định 14 dB/sàn, chỉnh ở bảng thuộc tính). Tường chỉ tính của tầng đang xem, trên đường nằm ngang từ hình chiếu của AP tới điểm đo; tường tầng nguồn bị bỏ qua. Tầng không có AP riêng vẫn có % phủ nếu tầng khác lọt sóng xuống. **Giếng trời** (công cụ G, `f.voids[]`): hình chữ nhật khoét sàn phía trên tầng đang vẽ (không sinh tường, không tính vào diện tích phòng). Với mỗi sàn nằm giữa AP và điểm đo, `slabLoss` cho tia sóng đi từ AP (x,y,z) tới điểm (x,y,z) rồi tìm toạ độ ngang nơi tia cắt mặt sàn (nội suy theo cao độ `el[]`); nếu toạ độ đó nằm trong một giếng của sàn ấy thì chỉ tính `voidLoss` (mặc định 0 dB), ngược lại tính `floorLoss`. Tầng trên hiện giếng của tầng dưới bằng nét mờ để căn chỉnh. Excel có trang *Giếng trời* khi dự án có ít nhất một giếng. Dự án cũ thiếu khoá `xfloor` / `voidLoss` / `voids` được điền mặc định (bật / 0 / rỗng), nên % phủ của dự án nhiều tầng có thể cao hơn trước.
- **DORI** (IEC 62676-4): lớp **DORI** (thanh Lớp) vẽ 4 vùng lồng nhau cho mỗi camera: Phát hiện 25 · Quan sát 63 · Nhận dạng 125 · Nhận diện 250 px/m. Khoảng cách `d = số điểm ảnh ngang / (2·tan(góc nhìn/2) · px/m)`; điểm ảnh ngang theo độ phân giải thực tế của camera (2MP 1920 · 4MP 2560 · 5MP 2592 · 8MP 3840, `RES_PX`). Vùng vẽ bị chặn bởi tầm xa cài đặt và bởi tường (dùng lại `visionPoly(d, tầm)`). Panel phải có % phòng đạt Phát hiện và Nhận dạng; chọn camera thì hiện 4 khoảng cách; Excel có trang *DORI* (công thức, đổi ngưỡng ở hàng 4). Coi góc nhìn là góc ngang, ống kính cố định (PTZ zoom tối đa mới đúng với số này khi nhập góc nhìn đã thu hẹp).
- **Loa**: bán kính nghe rõ `d = 10^((SPL − (ồn nền + 10)) / 20)`; chưa tính tường chắn.
- **% vùng phủ**: lấy mẫu mỗi 0,5 m trong các "Phòng", đếm điểm thoả điều kiện. Vì vậy cần vẽ Phòng thì mới có phần trăm.
- **Cảnh báo**: AP đặt quá gần nhau (< 4 m), có camera nhưng thiếu đầu ghi, đầu ghi ít kênh hơn số camera, dây vượt 90 m, dây xuyên tường, và các cảnh báo lưu trữ / PoE ở mục trên.

## Giới hạn hiện tại
- Chỉ là ước lượng lý thuyết, cần đo thực tế (Wi-Fi) trước khi thi công.
- Sóng Wi-Fi xuyên sàn chỉ là mô hình đơn giản (mọi sàn đặc suy hao như nhau, giếng trời chỉ tác động tới Wi-Fi — chưa ảnh hưởng tầm nhìn camera hay tiếng loa; tường tầng nguồn bị bỏ qua); các tầng phải vẽ cùng gốc toạ độ thì mới khớp.
- Cửa chỉ trượt trong cùng một bức tường (muốn sang tường khác thì xoá và đặt lại); dây vẽ tay chưa đi liên tầng, chưa nhập PDF, chưa xuất DXF / PDF khung tên (nhập DXF đã có, xem mục riêng).
- Đơn giá trong danh mục là số tham khảo, sửa được trong hộp thoại báo giá.
- Bitrate và công suất PoE là số ước lượng theo nhóm sản phẩm; thông số thực tế còn phụ thuộc hãng, cảnh quay (nhiều chuyển động tốn hơn), tia hồng ngoại / sưởi của camera.

## Hướng mở rộng gợi ý
1. Nhập SPLINE / ELLIPSE / chữ trong DXF; xuất DXF nhúng ảnh nền (IMAGE); tách lớp riêng cho đầu ghi / switch / amply; bảng thiết bị theo từng tầng; một bảng tổng hợp cả dự án ở tờ cuối; layout riêng cho từng tờ (cần xuất bản R2000+ có handle / OBJECTS); khoá tỉ lệ viewport.
2. Tài khoản + lưu trên máy chủ (hiện chỉ lưu trong trình duyệt và file `.json`).
