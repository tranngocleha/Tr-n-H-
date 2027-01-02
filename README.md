# HinatechMusic

Trình phát nhạc có bộ xử lý âm thanh: sub, bass, giọng hát, treble, EQ 10 dải, âm trường, chống rè. Chạy ngay trên máy, không cần cài đặt, nhạc không bị gửi đi đâu. Chỉ mục YouTube mới cần mạng.

## Cách dùng

1. Tải `index.html` về máy, bấm đúp để mở bằng Chrome hoặc Edge.
2. Bấm **Nghe thử nhạc mẫu**, hoặc **Mở nhạc** / kéo thả file (MP3, FLAC, WAV, M4A, OGG...).
3. Chọn **Tai nghe**, **Loa laptop / loa nhỏ** hoặc **Loa lớn / có sub** cho đúng thiết bị.
4. Chọn thể loại nhạc. Muốn chỉnh thêm thì kéo thanh trượt, bấm thẳng vào vị trí muốn tới, hoặc dùng nút − / + để nhích từng nấc (giữ để chạy nhanh). Bấm đúp vào thanh để về mặc định.
5. Bấm **Nghe tiếng gốc** để so sánh trước và sau.

**YouTube, Spotify web...:** bấm **Lấy tiếng từ tab trình duyệt**, chọn tab đang phát và bật chia sẻ âm thanh. Chỉ có trên Chrome/Edge máy tính. Nội dung có bảo vệ bản quyền (DRM) có thể không lấy được.

**Mọi ứng dụng trên Windows:** dùng `HinatechMusic.exe` (xem bên dưới). Cách khác là cài [Equalizer APO](https://sourceforge.net/projects/equalizerapo/), bấm **Tải cấu hình Equalizer APO**, chép `loa-xin.txt` vào thư mục `config` của nó, rồi thêm dòng `Include: loa-xin.txt` vào `config.txt`. File chỉ gồm sub, bass, giọng, treble và EQ. Khi dùng cách này, chọn kiểu "Nguyên bản" trong trang để không bị xử lý hai lần.

## Lưu ý

- Phần mềm không thay được phần cứng: loa nhỏ vẫn không phát ra sub thật, "Bass ảo" chỉ đánh lừa tai bằng các hài âm.
- Đèn **Chống rè** sáng liên tục nghĩa là đang tăng quá nhiều, nên giảm Sub/Bass hoặc âm lượng.
- Nghe tai nghe to trong thời gian dài có thể hại thính lực.

## Bản .exe cho Windows: xử lý mọi âm thanh trên máy

Mở `HinatechMusic.exe` là mọi tiếng đang phát (YouTube, Spotify, game, phim...) được xử lý rồi mới ra loa hoặc tai nghe. Thu nhỏ cửa sổ thì vẫn chạy, đóng cửa sổ thì âm thanh trở lại như cũ. Không cần driver, không cần quyền quản trị. Cần Windows 10 bản 2004 trở lên hoặc Windows 11, và có Edge hoặc Chrome.

**Cách hoạt động:** ứng dụng hạ tiếng gốc của từng chương trình xuống -50 dB, bắt lại tiếng đó, bù đúng mức, xử lý rồi phát ra thiết bị mặc định. Thanh trượt trong Volume Mixer không bị đổi. Trước khi can thiệp, nó tự đo thử bằng một tiếng rất nhỏ; máy nào không đạt thì nó báo và không đụng gì.

**Giới hạn**
- Tiếng trễ thêm vài chục mili giây; chơi nhạc cụ hoặc game nhịp điệu có thể nhận ra.
- Mọi tiếng đều dồn về thiết bị phát mặc định.
- Ứng dụng chiếm riêng loa (WASAPI exclusive, ASIO) không xử lý được.
- Nếu sau khi mất điện đột ngột có ứng dụng bị nhỏ tiếng: mở ứng dụng đó, mở HinatechMusic rồi đóng lại, mức cũ sẽ được trả về.
- Đừng dùng cùng lúc với file cấu hình Equalizer APO xuất từ trang web, tiếng sẽ bị xử lý hai lần.

Nhật ký ở `%LocalAppData%\LoaXin\log.txt`. Muốn gỡ thì đóng ứng dụng, xóa file `.exe` và thư mục đó.

File chưa có chữ ký số nên Windows có thể hiện "Windows protected your PC": bấm **More info** rồi **Run anyway**.

Tự đóng gói lại (cần Go): `sh windows/build.sh`. Kiểm thử: `cd windows && go test ./dsp ./pipe ./loa ./yt`. Bộ xử lý có hai bản, `index.html` và `windows/dsp/dsp.go`; bài kiểm thử so từng mẫu giữa hai bản.

## Bản .apk cho Android: chỉnh âm mọi ứng dụng, chạy ngầm

Mở HinatechMusic một lần là nhạc từ YouTube, Spotify, Zalo, TikTok... trên điện thoại đều được chỉnh. Tắt màn hình, chuyển ứng dụng hay vuốt bỏ cửa sổ thì vẫn chạy; thông báo nhỏ trên thanh trạng thái có nút **Nghe tiếng gốc** và **Tắt hẳn**. Cần Android 9 trở lên.

**Cài đặt:** mở `HinatechMusic.apk` trên điện thoại hoặc máy tính bảng, cho phép "Cài ứng dụng không rõ nguồn gốc" cho trình duyệt đang dùng. Play Protect có thể cảnh báo vì ứng dụng không nằm trên CH Play: chọn **Thông tin chi tiết** rồi **Vẫn cài đặt**.

**Để không bị máy tự tắt:** bấm **Cho phép chạy ngầm** trong ứng dụng. Xiaomi, Oppo, Vivo, Realme cần thêm: Thông tin ứng dụng, Pin, chọn Không hạn chế.

**Có gì**
- Mọi nút thể loại, Khuếch đại, Bass, Trầm sâu, Trầm ấm, Giọng, Treble, EQ 10 dải, chế độ phim (thoại rõ, cảnh mạnh).
- Tự nhận loa điện thoại, tai nghe dây, Bluetooth, và nhớ mức riêng cho từng thiết bị.
- Xem YouTube ngay trong ứng dụng (từ bản 2.19). Bấm **Chỉnh âm** để chia đôi màn hình: YouTube một nửa, các nút chỉnh một nửa. Google không cho đăng nhập trong khung này; muốn dùng tài khoản của bạn thì bấm **Mở app YouTube**.
- Mở file nhạc trong HinatechMusic thì có đủ mọi hiệu ứng như bản máy tính.

**Giới hạn**
- Android không cho ứng dụng thường lấy tiếng của ứng dụng khác ra xử lý, nên HinatechMusic dùng bộ chỉnh âm có sẵn trong máy. Độ rộng, vòm rạp, không gian phòng, lực trống, bass ảo và tự cân theo từng bài chỉ có khi phát file trong HinatechMusic.
- Một số máy không cho gắn vào đầu ra chung; khi đó ứng dụng báo và chỉ chỉnh được những ứng dụng nhạc có hỗ trợ. Cuộc gọi và một số game không đi qua bộ chỉnh âm.
- Nếu máy đang bật Dolby Atmos hoặc bộ chỉnh âm khác, nên tắt một trong hai.
- YouTube tự dừng khi tắt màn hình hoặc rời ứng dụng; muốn nghe YouTube ở nền thì cần app YouTube và gói Premium.

Quyền Internet chỉ dùng cho khung xem YouTube; phần chỉnh âm không gửi gì ra ngoài. Quyền micro chỉ hỏi khi bấm **Cho hình chạy theo nhạc** (Android bắt buộc quyền này để đọc phổ âm) hoặc đo loa bằng micro.

Tự đóng gói lại: `sh android/build.sh` (xem đầu file). Khóa ký không nằm trong kho mã.

## Chọn thể loại, ứng dụng tự chỉnh

Bấm một nút (Nhạc cách mạng, Dân ca, Bolero, Cải lương, DJ / Vinahouse, Xem phim...) là mọi thông số được đặt lại, hợp với thiết bị đang chọn. Nút **Tự động** dùng cho mọi loại nhạc.

**Tự cân theo từng bài:** ứng dụng nghe bản thu trong khoảng một giây đầu rồi bù dần nếu thiếu trầm, bị đục, bị chói hoặc nhỏ tiếng, so với phổ trung bình của nhạc thương mại (giảm khoảng 5 dB mỗi quãng tám từ 100 đến 4000 Hz, theo [Pestana và cộng sự, AES 2013](https://joshreiss.github.io/documents/2013/Pestana%20Ma%20Reiss%20-%20AES135.pdf)). Dải nào bản thu cũ không có thì không tăng, tránh thêm ồn. Ứng dụng không tự đoán thể loại; mức riêng của từng thể loại là do người viết đặt, chưa qua nghe thử rộng rãi.

## Chỉnh theo tai bạn

Mở một bài bạn thuộc rồi bấm **Chỉnh theo tai bạn**. Ứng dụng phát hai mẫu trên chính bài đang nghe, đã cân cho to gần bằng nhau, bạn chọn mẫu nghe hay hơn. Sau 8 câu (trầm, giọng, sáng, rộng, lực trống), gu của bạn được cộng vào mọi thể loại. Bấm **Xóa gu** để bỏ.

## Nghe chưa ổn chỗ nào? Bấm vào đó

Sáu nút sửa nhanh: **Bass yếu**, **Ù, đục**, **Giọng bị chìm**, **Chói, mệt tai**, **Rè**, **Khác tiếng gốc ít quá**. Mỗi lần bấm chỉnh thêm một nấc (tối đa 5) và nghe được ngay. Ứng dụng nhớ riêng cho từng loa, từng tai nghe. **Bỏ chỉnh** để quay lại như đầu.

Bản 2.6 cũng làm gọn bass (nâng đúng dải sâu, khoét vùng 130–350 Hz gây ù), chỉ nâng giọng ở giữa, bớt nâng dải cao để đỡ chói, và không ép loa nhỏ phát dải dưới 100 Hz.

## Bản 3.6: mic cắm dây chạy thẳng trong bộ máy Windows

- **Giọng ra loa nhanh hơn.** Mic không còn đi vòng qua trang giao diện. Đo trên cùng một dàn máy ảo: đường cũ chậm 104 ms, đường mới 35–41 ms (hai lần đo). Trên máy thật, số ước lượng hiện ngay dưới nút mic.
- **Bật mic không đụng tới nhạc.** Nhạc không hạ, không khoét, không tự bớt ca sĩ; lúc bật và lúc tắt mic nhạc giống nhau từng mẫu. Muốn bớt giọng ca sĩ thì bấm nút **Bớt giọng ca sĩ**.
- **Mic yếu vẫn hát được.** Mic dây cắm jack thường rất nhỏ. Ứng dụng nhận ra giọng rồi nâng thẳng đầu vào; mic yếu hơn 40 dB vẫn cho giọng to gần như mic khỏe (lệch dưới 3 dB).
- **Lấy tiếng mic thô**, bỏ qua bộ lọc ồn, khử vọng mà trình điều khiển gắn sẵn (nếu thiết bị cho phép).
- **Cân giọng nhanh hơn** và nhớ mức cho lần sau. Chỉ chỉnh giọng, không chỉnh nhạc.
- Các mức karaoke chỉnh tay ở bản cũ được đưa về mặc định một lần, vì chúng là để bù lỗi cũ.

Nếu Windows không mở được mic kiểu mới, ứng dụng tự quay về cách cũ. Bộ xử lý mic bằng Go (`windows/dsp/mic.go`) chép đúng bản trong `index.html`, có bài kiểm thử so từng mẫu. Android vẫn dùng đường mic cũ.

## Bản 3.5: mic ăn nhập với nhạc, bật mic không còn nén nhạc

- **Nhạc giữ nguyên độ thoáng khi bật mic.** Trước đây phần giữa của nhạc tụt gần 5 dB và lên xuống theo từng câu hát. Giờ chỉ nhường khoảng 2,5 dB (gồm cả mức hạ nhạc nền) và đứng yên suốt bài.
- **Giọng ngồi trong nhạc.** Tự cân giọng so độ to thật ở dải 150–8000 Hz, không so đỉnh sóng nữa, nên tiếng bass không đẩy giọng vọt ra ngoài. Trong mô phỏng với bốn bài, giọng từ chỗ to hơn nhạc khoảng 10 dB còn khoảng 5 dB sau 18 giây, và còn tiến dần về mức nhỉnh hơn 3 dB.
- **Nhạc từ loa lọt vào mic** được nhận ra và khép lại lúc nghỉ hát, không phát chồng lên nhạc gốc.
- Bản karaoke, nhạc không lời, hoặc bài chưa biết tên thì không bớt ca sĩ nữa, nhạc không bị rỗng.
- **Chỉnh đúng nốt** tự nâng nhẹ 30% khi đã nghe ra tông bài; kéo về 0 là tắt. Tiếng nhại của kiểu Karaoke ngắn và nhỏ hơn.
- Loa đang nối Bluetooth thì ứng dụng báo rõ: giọng ra loa chậm hơn nhạc là do Bluetooth, phần mềm không bỏ được.

Trên Android, với nhạc của ứng dụng khác máy không cho đo độ to nên phần tự cân to nhỏ chỉ chạy khi phát file ngay trong HinatechMusic.

## Bản 3.4: tablet mở to không còn bụp bụp

Mở to thì mỗi cú trống chạm bộ chặn đỉnh chung, kéo cả giọng hát tụt theo rồi thả ra, nghe thành "bụp bụp". Giờ dải trầm tự giữ phần của nó. Đo bằng trống giả và một tiếng giọng đều, qua mô phỏng bộ chỉnh âm của Android: giọng bị kéo từ 2,1 dB còn 0 dB ở mức thường, từ 5,9 dB còn khoảng 1,3 dB khi để Bass Cực đại và Khuếch đại 300%. Giọng và nhạc cụ gần như không bị nén, cán cân tiếng đưa về gần bản máy tính. Âm lượng tablet quá 60% thì trầm được giữ thêm dần, cả khi chạy ngầm.

Bộ xử lý đầy đủ như bản máy tính chỉ chạy được với file nhạc mở ngay trong ứng dụng. Android không cho ứng dụng nào xử lý toàn phần tiếng của ứng dụng khác, và YouTube khóa trang không cho gắn thêm bộ xử lý, nên phần đó dùng bộ chỉnh âm có sẵn của Android.

## Bản 3.3: loa tablet hết tẹt, hết rè

Bản 3.2 chữa ù bằng cách cắt trầm quá tay, lại để tiếng to sát trần, nên loa tablet nghe tẹt và rè. Bản này dựng lại cách chỉnh: thân tiếng quanh 300–500 Hz dày hơn, vùng chói dịu lại, gần như không nén và luôn chừa khoảng trống dưới trần. Đo trên sáu bài mẫu, mô phỏng đúng bộ chỉnh âm của Android: bài thu to nhất có tiếng rè ở vùng giọng giảm khoảng 20 dB so với 3.2, kể cả khi vặn Khuếch đại 500% cũng sạch hơn hẳn. Hình theo nhạc vẽ nhẹ hơn để tablet yếu không bị giật tiếng. Điện thoại, tai nghe và bản Windows giữ nguyên tiếng.

## Bản 3.2: tablet hết ù bùng, hình luôn chạy

- **Tiếng trên máy tính bảng:** bản 3.1 đẩy dải 130–220 Hz lên tới 9 dB nên loa tablet bị vang “bùng bùng”. Nay dải đó chỉ nâng khoảng 3 dB, giọng hát vẫn to rõ như 3.1, trống bật gọn hơn. Loa ngoài nối vào tablet cũng được giảm phần nâng trầm sâu. Bốn nấc **Bass** (Tắt, Vừa, Mạnh, Cực đại) và nút **Ù, đục** vẫn khác nhau rõ. Điện thoại, tai nghe và bản Windows giữ nguyên tiếng.
- **Hình theo nhạc trên Android:** có nhạc là hình chạy. Khi chưa cho quyền, hoặc máy không cho đọc tiếng, hình tự đánh nhịp theo thể loại (không phải nhịp thật của bài). Bấm **Cho hình theo đúng nhịp nhạc** rồi chọn Cho phép thì hình theo đúng bài; nếu trước đó đã từ chối, nút này mở thẳng trang cài đặt quyền.

## Bản 3.1: bản riêng cho máy tính bảng, biết Bluetooth đã nối chưa

### Máy tính bảng

- **Tiếng:** ứng dụng tự nhận ra máy tính bảng (màn hình rộng từ 600 dp) và chỉnh riêng cho loa của nó. Trống bass có dải riêng tự giữ, nên không còn kéo giọng hát nhỏ xuống theo; phần trầm dưới tầm loa được cắt để loa khỏi rè. Đo trên bảy bài mẫu, mô phỏng đúng bộ chỉnh âm của Android: lời hát to hơn khoảng 1 dB (bài vinahouse gần 3 dB), độ “nhún” của giọng giảm hơn một nửa. Điện thoại, tai nghe và loa ngoài giữ nguyên như cũ.
- **YouTube:** ô tìm YouTube nằm ngay dưới nút phát, mở ứng dụng là thấy. Khung YouTube không mở được thì nói rõ vì sao (mất mạng, sai ngày giờ, Android System WebView quá cũ, thiếu bộ nhớ) kèm nút **Thử lại** và **Mở bằng app YouTube**; xem bằng app YouTube thì tiếng vẫn được chỉnh.

### Bluetooth

Dưới hàng thẻ có một dòng báo Bluetooth, thấy được ở mọi thẻ:

- **Đã nối, nhạc đang ra đó:** hiện màu xanh kèm tên loa, tai nghe hoặc mic.
- **Đã nối nhưng nhạc ra chỗ khác:** hiện màu vàng, có nút **Chọn nơi phát** mở cài đặt âm thanh.
- **Chưa nối** hoặc **đang tắt:** có nút mở thẳng trang Bluetooth của máy.
- **Vừa nối hoặc vừa ngắt:** dòng này đổi màu vài giây để dễ thấy.

Thẻ **Hát karaoke** cũng cho biết nhạc đã ra loa của mic chưa. Ứng dụng chỉ đọc tình trạng, không tự nối hay ngắt thiết bị nào. Mic dùng đầu thu cắm USB không phải Bluetooth nên không hiện ở dòng này. Trình duyệt không cho trang web biết việc này, nên chỉ bản Windows và Android mới có.

## Bản 3.0: đổi tên HinatechMusic, karaoke có Phòng mix

**Tên mới:** Loa Xịn nay là **HinatechMusic**. Thiết lập cũ được giữ nguyên, bản Android cài đè được lên bản cũ. Bản thu mới nằm trong thư mục Nhạc, mục `HinatechMusic`; bản thu cũ vẫn ở mục `Loa Xịn`. Trong các phần bên dưới, “Loa Xịn” là tên cũ của ứng dụng này.

Thẻ **Hát karaoke** bấm **Bắt đầu hát** là xong. Có thêm:

- **Phòng mix:** mỗi âm thanh là một khối kéo được. Lại gần là to lên, ra xa là nhỏ đi; giọng bạn còn kéo được sang trái, phải. Các khối: giọng bạn, bè, nhại, vang, ca sĩ gốc, trống bass, nhạc nền, tiếng sáng. Ai không quen kéo thì dùng thanh trượt bên dưới.
- **Sáu bố cục bấm là xong:** Tự động, Giọng nổi, Hòa vào nhạc, Sân khấu lớn, Phòng trà, Có bè.
- **Độ gọn:** chấm bản mix từ tiếng đang phát, chỉ ra chỗ cần sửa và có nút sửa luôn.
- **Đổi tông:** tăng giảm tới 6 nửa cung, nhịp giữ nguyên. Ứng dụng tự nghe ra tông bài và nhớ tông đã chọn cho từng bài.
- **Bớt giọng ca sĩ** sạch hơn bản 2.39 và giữ nhạc nhiều hơn. Bài thu một kênh thì không tách được, ứng dụng báo rõ.
- **Nhạc nhường giọng:** hạ riêng dải lời hát trong nhạc khi bạn hát, tiếng trầm giữ nguyên.
- **Bè tự động:** giọng bè cao, thấp, hai bè, nhân đôi hoặc thấp một quãng tám, hát đúng tông của bài.
- **Chấm điểm hát** theo độ đúng nốt trong tông và độ vững của giọng. Ứng dụng không có bản nhạc của bài, nên đây không phải là chấm đúng giai điệu từng câu.

Cần biết:

- **Mic có loa riêng:** giọng không đi qua máy, nên bè, vang và chấm điểm không dùng được. Các phần về nhạc (đổi tông, bớt ca sĩ, nhạc nhường giọng, trống bass) vẫn dùng đủ.
- Khi bật chế độ hát, nhạc trễ thêm khoảng 43 ms để xử lý. Dừng chế độ hát thì nhạc về như khi nghe thường.
- Trên Android, đổi tông và bớt ca sĩ chỉ có với file mở trong HinatechMusic, vì Android không cho lấy tiếng của ứng dụng khác ra xử lý.

## Bản 2.39: nhạc không còn bị nén

Đo lại thì có hai chỗ ép nhạc: tiếng trầm bị ghìm vào trần ở bài thu sẵn đã to, và đoạn nhẹ được nâng lên gần bằng điệp khúc nên điệp khúc không còn bùng lên.

- Nút **Kiểu tiếng** ở màn hình đầu: **Thoáng** (mặc định), **Vừa**, **To** (như bản 2.38).
- Thoáng hạ từ từ cả bài khi nhạc quá to, thay vì bóp từng cú trống. Đoạn nhẹ được giữ nhẹ tới khi điệp khúc vào.
- Đổi lại, bài thu to sẽ nhỏ hơn bản 2.38 khoảng 1 đến 4 dB. Muốn to hơn thì tăng âm lượng máy; kéo Khuếch đại từ 250% trở lên thì Thoáng giảm tác dụng dần, tới 400% thì hết.
- Xem phim và Nguyên bản không đổi.
- Trên Windows, nếu mic Bluetooth đang bị một chương trình khác mở thì ứng dụng báo ngay: lúc đó Windows thường hạ loa Bluetooth xuống mức cuộc gọi, nhạc nào cũng bí.

## Bản 2.38: thu âm, nối karaoke với nhạc đang nghe, tiếng thoáng hơn

**Thu âm** (nút chấm đỏ dưới màn hình nhạc):
- **Thu nhạc:** lưu đúng tiếng đang ra loa, đã qua Loa Xịn, không lẫn tiếng ồn trong phòng. Mic đang bật trong ứng dụng thì bản thu có cả giọng.
- **Thu nhạc và giọng hát:** dành cho mic có loa riêng (giọng không đi qua máy tính). Mic của máy nghe giọng trong phòng; dừng thu thì ứng dụng tự khớp nhịp, bớt phần nhạc lọt vào mic rồi trộn giọng vào nhạc gốc. Sau đó chỉnh được giọng to, nhỏ, sớm, muộn. Không dùng mic Bluetooth để thu, vì mở nó ra thì Windows hạ tiếng loa Bluetooth xuống mức cuộc gọi.
- File WAV 16-bit nằm trong thư mục Nhạc (Music), mục `Loa Xịn`, khoảng 11 MB mỗi phút, dài tối đa 3 giờ. Bản thu không gửi đi đâu. Đóng ứng dụng khi đang thu thì bản thu vẫn được lưu.
- Trên điện thoại và trang web: thu được bài mở trong Loa Xịn, hoặc thu cả phòng bằng mic. Android không cho lấy tiếng của ứng dụng khác theo cách này.

**Karaoke nối với nghe nhạc:** thẻ Hát karaoke hiện bài đang phát. **Bớt giọng ca sĩ** hạ giọng nằm giữa hai loa và giữ bass, trống trầm; **Tìm bản karaoke bài này** tìm đúng tên bài trên YouTube. Nút **Hát bài này** ở thẻ Nghe nhạc đưa thẳng sang đó. Bài thu một kênh thì không tách được.

**Tiếng về chậm, nhạc bị nén khi hát:** nếu mic và loa là cùng một thiết bị Bluetooth, ứng dụng tự tắt mic ở máy vì Bluetooth sẽ hạ cả nhạc xuống mức cuộc gọi. Mic dây được mở với bộ đệm ngắn nhất.

**Tiếng nhạc:** cú trống trầm chỉ dùng phần chỗ còn trống nên không ép giọng tụt theo; trên 10 kHz có thêm tầng chi tiết cho chũm chọe, hơi gió, và nhường khi có âm "x, s". Thêm nút sửa nhanh **Bị nén, bí**.

**Tên gọi:** thanh **Siêu bass** nay là **Bass**. Trong Chỉnh âm, Sub là **Trầm sâu (sub)**, Bass là **Trầm ấm**, Bass ảo là **Bass cho loa nhỏ**.

## Bản 2.37: thêm bản quyền

- Dòng bản quyền tranhait.id.vn hiện dưới tên ứng dụng và trong Properties, thẻ Details của file `.exe`. Tiếng y hệt bản 2.36.

## Bản 2.36: tự cân âm trường

- Loa Xịn nghe xem phần hai bên của bài đang phát hẹp hay rộng, ở hai đầu: phần ấm dưới 500 Hz và phần thoáng trên 6 kHz. Hẹp thì nới thêm, tối đa 4,5 dB; đã rộng thì để yên.
- Dải giọng (500–3500 Hz) không được nới, phần ở giữa (giọng ca, trống, bass) không bị đụng tới, nên giọng vẫn ở phía trước và độ to giữ nguyên.
- Bản thu một kênh, thể loại phim và khi kéo thanh Rộng về 0 thì tầng này không chạy.

## Bản 2.35: Siêu bass Cực đại không còn ù

- Siêu bass kéo quá 55%: lực dồn xuống phần trầm sâu, vùng 100–300 Hz gây ù được thu gọn, giọng và tiếng sáng được giữ chứ không tụt theo.
- Từ 55% trở xuống, và mọi thể loại có sẵn, tiếng y như bản trước.

## Bản 2.34: nút dễ dùng hơn, mic Bluetooth đỡ rè

- Bốn thẻ lớn trên đầu: **Nghe nhạc**, **Hát karaoke**, **Chỉnh âm**, **Loa, tai nghe**. Mỗi lần chỉ hiện phần đang dùng, không phải cuộn dài. Nút và thanh kéo to hơn. **Âm lượng** nằm cạnh Khuếch đại và Siêu bass.
- Hát chưa ổn thì bấm đúng tên lỗi: Giọng nhỏ, Mic bị hú, Ồn xì, Rè ngắt tiếng, Tiếng về chậm, Giọng mỏng, Giọng chói, Giọng khô, Nhòe lời. Có nút Về mặc định.
- Chọn mic bằng nút lớn, ghi rõ mic Bluetooth, mic cắm USB hay mic của máy.
- Mic Bluetooth: tự vá chỗ rớt sóng (tới 60 ms), bỏ tiếng nhại vì tiếng về vốn đã chậm, không tăng vùng trên 8 kHz mà mic không thu được, dùng bộ đệm dày hơn để tiếng liền mạch.
- Độ trễ của sóng Bluetooth thì phần mềm không bỏ được. Muốn hết chậm cần mic dây, hoặc mic không dây có đầu thu cắm USB.

## Bản 2.33: dễ thấy mục karaoke

- Nút **Hát karaoke** ngay đầu cửa sổ, bấm là tới thẳng mục chỉnh mic.
- Các thanh chỉnh mic luôn hiện, chỉnh trước rồi mới bật mic cũng được.
- Số phiên bản hiện cạnh tên Loa Xịn. Mở bản mới khi bản cũ còn chạy thì có hướng dẫn đóng bản cũ.

## Bản 2.32: tự cân chỉnh giọng

- **Tự cân giọng** (bật sẵn): nghe vài câu hát rồi tự bớt ù, bớt nghẹt, bớt chói hoặc thêm ấm, thêm rõ lời cho đúng giọng và mic đang dùng. Mỗi dải chỉ chỉnh tối đa 5 dB.
- Tự so độ to của giọng với nhạc: giọng chìm thì nâng tối đa 6 dB, vẫn chìm thì hạ nhạc thêm tối đa 3 dB. Vừa bị hú thì không nâng nữa. Tắt mic là nhạc về như cũ.
- Kiểu **Tự động**: độ vang và màu giọng theo thể loại của bài đang phát.
- Có dòng chữ cho biết ứng dụng vừa chỉnh gì.
- **Chỉnh đúng nốt** (kiểu auto-tune, mặc định tắt): kéo giọng hát lệch về nốt gần nhất, giữ luyến và rung; kéo hết cỡ thì thành tiếng auto-tune. Lệch quá nửa cung thì máy không biết nốt đúng của bài nên không sửa được.
- Sửa: nốt trầm ngân đều hơn một giây có thể bị coi là ồn rồi nhỏ đi.

## Bản 2.31: hát karaoke bằng mic

Mục mới **Hát karaoke bằng mic**: cắm mic, bấm **Bật mic** là hát. Mọi thứ dưới đây tự chạy:

- **Lọc ồn**: bớt tiếng quạt, tiếng xì, tiếng ù điện 50 Hz; lúc không hát thì khép bớt mic.
- **Chống rè**: nối lại chỗ sóng bị cụt vì hát quá to và bỏ tiếng lách tách của dây, giắc lỏng. Mic vỡ tiếng nặng thì có dòng nhắc vặn nhỏ.
- **Chống hú**: nghe ra nốt đang hú rồi khoét đúng nốt đó. Trong phòng giả lập, loa mở to thêm được khoảng 9 dB trước khi hú.
- **Hút tiếng**: giọng nhỏ hoặc ở xa mic được kéo lên, giọng to được giữ lại.
- Năm kiểu tiếng: Karaoke, Trữ tình, Nhạc trẻ, Mộc, Nói (MC). Mỗi kiểu tự đặt độ vang, độ ấm, độ sáng.
- Nhạc nền tự nhỏ lại một chút khi bật mic. Tiếng mic không thu lại, không gửi đi đâu.

Phần lọc chỉ làm tiếng trễ thêm khoảng 5 phần nghìn giây; còn lại là độ trễ của máy và trình duyệt. Mic hoặc loa Bluetooth trễ nhiều, nên dùng dây hoặc USB. Bản Android cũng có mục này nhưng điện thoại thường trễ hơn máy tính, và chỉ dùng được khi đang mở ứng dụng.

## Bản 2.30: hiệu ứng toàn màn hình

- Nút **Toàn màn hình** ngay dưới hình theo nhạc. Trên máy tính có thể bấm đúp vào hình hoặc nhấn phím `F`; thoát bằng `Esc`, `F` hoặc nút Thu nhỏ. Trên điện thoại, thoát bằng nút quay lại.
- Ngồi yên 3 giây thì chữ, nút và con trỏ chuột tự ẩn. Động chuột hoặc chạm màn hình thì hiện lại. Sang bài mới thì tên bài hiện lên vài giây.
- Vẫn đổi kiểu hình, tạm dừng và chuyển bài được ngay trên hình. Màn hình không tự tắt trong lúc này.
- Đang xem YouTube trong Loa Xịn thì khung YouTube được thu lại để nhường chỗ, tiếng vẫn phát; thoát ra là khung trở lại.
- Phần xử lý tiếng giữ nguyên như 2.29.

## Bản 2.29: hiệu ứng mới, bass trên loa nhỏ ra đúng nốt

- **Hình theo nhạc vẽ lại từ đầu**, ba kiểu mới: *Vòng sáng*, *Dải lụa*, *Cột sáng*. Ánh sáng tỏa ra và để lại vệt theo nhịp, hạt sáng bắn ra khi trống đánh, mỗi thể loại có ba màu thay vì hai. Máy vẽ không kịp thì ứng dụng tự giảm độ nét của hình để khỏi giật.
- **Bass trên loa laptop, loa nhỏ rõ nốt hơn:** khi trống và bass vang cùng lúc, trước đây bass ảo sinh ra tiếng lạ (tiếng ù) có lúc to hơn cả bồi âm đúng. Nay phần đó nhỏ đi khoảng 6 đến 12 dB, còn tổng lượng bồi âm giữ ngang bản trước nên không gây méo.
- **Cú trống gọn hơn:** phần nhấn nhịp chỉ nghe theo cú đánh, không còn rung nhẹ theo từng gợn sóng của tiếng trầm.
- Trên Android, thay đổi về tiếng chỉ có khi phát file nhạc ngay trong Loa Xịn. Hình mới thì có ở mọi nơi.

## Bản 2.28: trong hơn khi bass to, bass đầy hơn giữa các nhịp trống

- **Bộ chống rè làm lại:** trước đây mỗi cú trống to kéo cả giọng ca nhỏ xuống khoảng 1,3 dB rồi mới từ từ trở lại. Nay chỉ còn khoảng 0,2 dB và trở lại nhanh. Tiếng bass to kéo dài cũng không còn làm đục giọng: phần méo sinh ra giảm từ khoảng −45 dB xuống dưới −70 dB. Đỉnh vẫn không bao giờ vượt −1 dBFS.
- **Bass đầy hơn:** tầng giữ bass nhả nhanh hơn, nên tiếng bass ngân giữa hai cú trống không bị hụt. Tùy bài và loa, bass thêm khoảng 0,3 đến 1,3 dB, giọng không bị giảm theo.
- Trên Android, thay đổi này có khi phát file nhạc ngay trong Loa Xịn. Nhạc của ứng dụng khác đi qua bộ chỉnh âm của máy nên vẫn như 2.26.

## Bản 2.27: giọng ca tiến lên, loa laptop nghe được cú trống trầm

- **Giọng ca không còn bị che:** mở rộng hai bên làm giọng hát lùi vài dB so với nhạc nền. Nay ứng dụng nghe xem có người đang hát không và nền đang lấn bao nhiêu, rồi nâng phần giọng lên đúng lúc đó (khoảng 1 dB). Hết câu hát thì trả lại như cũ. Mức nâng đi theo thanh **Chi tiết**; để 0% là tắt. Khi xem phim thì không dùng, vì phim đã có phần làm rõ thoại riêng.
- **Loa laptop, loa nhỏ:** cú trống trầm và nốt bass mà loa không phát nổi thì được nâng ở phần bồi âm có sẵn của chính nó, theo từng nhịp. Chỉ khuếch đại, không tạo thêm âm nên không gây méo.
- Bass trên tai nghe và loa lớn giữ như 2.26, với nhạc thu rất to thì nhỉnh hơn một chút. Độ rộng vẫn hơn bản gốc nhưng thu lại một chút khi có người hát.
- Trên Android, hai phần này có khi phát file nhạc ngay trong Loa Xịn. Nhạc của ứng dụng khác đi qua bộ chỉnh âm của máy, bộ đó không tách được giọng nên vẫn như 2.26.

## Bản 2.26: Equalizer tự chỉnh, giao diện mới, bản thu cũ nghe có không gian

- **Nút Tự chỉnh ở Equalizer (bật sẵn):** ứng dụng nghe bài đang phát, so 10 dải âm với cán cân của nhạc thu tốt rồi tự kéo các thanh, mỗi bài một kiểu. Dòng chữ bên trên cho biết đang thêm bớt gì. Mỗi dải chỉ tăng tối đa 1,5 đến 3 dB và bớt tối đa 0,8 đến 2,5 dB; dải trầm bớt rất ít để tiếng không mỏng. Bạn vẫn kéo tay được, ứng dụng giữ phần bạn chỉnh. **Đưa về 0** là tắt hẳn.
- Trên Android, để tự chỉnh nhạc của ứng dụng khác cần bấm **Cho hình chạy theo nhạc** (quyền micro mà Android bắt buộc). Phần này chỉ chạy khi Loa Xịn đang mở trên màn hình; ra nền thì các thanh tự về mức của thể loại, vì lúc đó Android không cho nghe.
- **Giao diện mới:** nền tối, màu đổi theo thể loại, ánh đèn và ô thể loại nhún theo tiếng trống, phổ nhạc chạy ngay sau các thanh Equalizer. Máy đặt chế độ giảm chuyển động thì hình chuyển động nhẹ lại.
- **Bản thu một kênh** (nhiều bài cách mạng, bolero, cải lương cũ) trước đây nghe dồn vào giữa. Nay phần đàn và độ ngân được tỏa nhẹ ra hai bên, giọng vẫn ở giữa, theo thanh **Độ rộng**. Nhạc thu hai kênh thì không đổi.

## Bản 2.25: điều khiển nhạc, hẹn giờ tắt, nhớ thể loại, nghe nhỏ vẫn đầy

- **Nút lùi bài, tạm dừng, bài sau** điều khiển luôn nhạc đang phát ở Chrome, Spotify, YouTube... Loa Xịn chỉ ra lệnh khi bạn bấm hoặc khi tới giờ hẹn. Ứng dụng nào không hiện tên bài khi bấm phím âm lượng của Windows thì không điều khiển được. Trên Android, xem YouTube bên trong Loa Xịn thì chỉ có nút tạm dừng và phát.
- **Hẹn giờ tắt** (15 đến 90 phút): nhạc nhỏ dần trong 20 giây cuối, dừng hẳn, rồi âm lượng trở lại như cũ. Ứng dụng không nhận lệnh dừng thì Loa Xịn tắt tiếng và hiện nút **Nghe tiếp**. Đóng Loa Xịn thì hẹn giờ mất.
- **Nhớ thể loại bạn chọn:** bấm một thể loại khi bài đang phát thì lần sau gặp bài đó ứng dụng tự chọn lại. Bài mới của ca sĩ mà ứng dụng chưa biết cũng theo lựa chọn gần nhất của bạn. Danh sách (150 bài gần nhất) chỉ lưu trong máy. Trong Android, phần này chỉ dùng được với YouTube bên trong và file mở trong Loa Xịn, vì Android không cho đọc tên bài của ứng dụng khác.
- **Nghe nhỏ vẫn đầy:** vặn nhỏ thì tai nghe thiếu trầm và cao, nên ứng dụng tự thêm lại một phần, theo thanh âm lượng của máy. Để to thì không thêm gì. Có nút tắt.
- **Trống trầm đấm hơn trên tai nghe và loa lớn:** trước đây bộ giữ bass ép mạnh ngay lúc trống đánh. Nay cú trống được dùng phần âm lượng mà giọng, đàn chưa dùng tới. Đo trên 7 bài nhạc thật bằng tai nghe: độ đập của trống trầm từ kém bản gốc 0,6 dB còn kém 0,3 dB, bass thêm 0,2 dB, giọng ít phập phồng theo trống hơn. Mức tăng này nhẹ. Loa laptop gần như không đổi, phim giữ nguyên như bản 2.24.

## Bản 2.24: trống, đàn bật hơn mà không gắt tai

- **Bật hơn:** tiếng trống snare, chũm chọe, tiếng gảy đàn được nhấn vài phần nghìn giây đầu. Trước đây thanh **Lực trống** chỉ tác động tới trống trầm khi tiếng nằm giữa hai loa, mà đa số bài là vậy.
- **Êm tai:** âm nào trong khoảng 2–6,5 kHz vọt lên khỏi các âm quanh nó (gây chói, mệt tai) thì được ghìm lại đúng lúc đó, chỉ ở đoạn to. Nốt sáo, nốt đàn đứng một mình thì để yên. Tự làm, không có thanh chỉnh.
- Đo trên 7 bài nhạc thật, so với 2.23: độ bật tăng khoảng 0,4–0,7 dB, phần gắt giảm khoảng 0,6 dB mà độ sáng không đổi, giọng rõ thêm 0,3–0,5 dB, bass gần như không đổi.
- Trên Android, hai phần này chỉ có khi phát file trong Loa Xịn.

## Bản 2.23: tự chọn thể loại cho nhạc ở ứng dụng khác

**Trên Windows:** Loa Xịn đọc tên bài đang phát ở Chrome, Edge, Cốc Cốc, Spotify, Zing MP3... rồi tự chọn thể loại, giống khi nghe YouTube bên trong. Tên bài và tên ứng dụng hiện ngay trên màn hình.

- Tên bài lấy từ bảng điều khiển nhạc có sẵn của Windows (Windows 10 bản 1809 trở lên), chính là tên hiện ra khi bấm phím âm lượng. Ứng dụng nào không hiện tên ở đó thì nhạc vẫn được xử lý, chỉ là không tự chọn thể loại.
- Không gửi tên bài ra ngoài. Từ bản 2.25 có thêm nút điều khiển, xem mục trên.
- Nhiều nơi cùng phát thì lấy ứng dụng Windows đang coi là chính.

**Nhận thêm theo ca sĩ, tên kênh và album**, vì nhiều bài không ghi thể loại trong tên: Như Quỳnh → Bolero, Đen Vâu → Rap, Sơn Tùng M-TP → Nhạc trẻ. Chữ trong tên bài được tin trước, nên “Duyên Phận Remix” của Như Quỳnh vẫn là EDM / Remix. Danh sách ca sĩ còn ngắn. Phần này có ở cả Windows và Android.

Trên Android, tự chọn thể loại chỉ có khi xem YouTube hoặc phát file trong Loa Xịn.

## Bản 2.22: tự chọn thể loại theo tên bài, rõ chi tiết hơn

**Tự chọn thể loại:** khi nghe YouTube trong Loa Xịn hoặc mở file nhạc, ứng dụng đọc tên bài (“Bolero”, “Vinahouse”, “cải lương”, “phim hành động”...) rồi tự bấm thể loại hợp với bài đó.

- Chỉ dựa vào chữ trong tên, không đoán bằng âm thanh. Tên không nói gì thì giữ kiểu của bài trước; sau phim, tin tức, nhạc sàn thì về **Tự động**.
- Bạn bấm thể loại khác thì ứng dụng giữ cho bài đang nghe. Bạn đang kéo tay thì ứng dụng không tự đổi. Bấm **Tự chọn thể loại** để tắt hẳn.

**Chi tiết:** nâng tiếng nhỏ nằm giữa các nhịp (hơi thở, tiếng ngân, tiếng gảy đàn), chỗ to giữ nguyên. Đo trên 7 bài nhạc thật: phần chi tiết nhỏ to thêm khoảng 1 dB; bass, giọng và đỉnh gần như không đổi. Kéo thanh **Chi tiết** nếu muốn nhiều hoặc ít hơn. Trên Android, phần này chỉ có khi phát file trong Loa Xịn.

## Bản 2.20 cho Windows: YouTube nằm ngay trong Loa Xịn

Bấm **Mở YouTube**, **Tìm và nghe** hoặc một nút thể loại: trang YouTube thật hiện ở nửa trái cửa sổ, các nút chỉnh âm ở bên phải. Không bật cửa sổ hay thẻ nào khác.

- **Quay lại** về trang trước, **Xem to** cho YouTube chiếm cả cửa sổ, **Đóng** để tắt. Nút toàn màn hình của YouTube vẫn dùng được.
- Khung này nhớ đăng nhập riêng; Loa Xịn không đọc tài khoản hay mật khẩu. Liên kết ra ngoài YouTube mở bằng trình duyệt của máy.
- Cần WebView2, có sẵn trên Windows 11 và phần lớn máy Windows 10. Máy không có thì ứng dụng báo và cho chọn **Mở cửa sổ riêng**, tiếng vẫn được xử lý.
- Bản 2.21: khung YouTube bị kẹt hoặc hỏng thì tự mở lại, tối đa ba lần. Vẫn không được thì hiện lý do cùng nút **Thử lại**.

Về kỹ thuật: khung là tiến trình riêng `--yt` do tiến trình mẹ mở (`windows/khung.go`), đặt một cửa sổ con vào cửa sổ giao diện. Phần tìm và nạp WebView2 dùng [go-webview2](https://github.com/wailsapp/go-webview2) (giấy phép MIT).

## Bản 2.17: hình theo nhạc mới, nghe YouTube ngay trong ứng dụng

**Hình theo nhạc** có ba kiểu, bấm để đổi và ứng dụng nhớ lựa chọn: *Vòng sáng* (loa rung theo trống, tia sáng tỏa quanh), *Dải lụa*, *Cột sáng*. Màu đổi theo thể loại. Đường cong chỉnh âm chuyển xuống mục Equalizer.

**Nghe nhạc trên YouTube:** gõ tên bài, ca sĩ hoặc dán đường dẫn rồi bấm **Tìm và nghe**. Các nút mở nhanh (Bolero, Cải lương, Vinahouse...) vừa tìm nhạc vừa chọn sẵn kiểu âm.

- Bản 2.17 mở YouTube ở cửa sổ riêng. Từ bản 2.20, YouTube nằm ngay trong cửa sổ Loa Xịn (xem bên dưới).
- Phần này cần mạng. Quảng cáo của YouTube vẫn hiện như bình thường.
- Với trang `index.html`, YouTube mở ở thẻ mới, sau đó bấm **Lấy tiếng từ tab trình duyệt**.

Về kỹ thuật: `LoaXin.exe` giờ gồm tiến trình mẹ (canh để trả âm lượng, mở YouTube) và tiến trình con `--may` (bộ xử lý, giao diện), vì Windows chỉ cho bộ xử lý loại trừ đúng một cây tiến trình.

## Bản 2.16: tiếng thoáng, giọng không giật theo trống

- **Lực trống** chỉ nhấn dải trầm, không kéo cả giọng và nhạc cụ theo. Trầm nhường chỗ nhanh hơn nên bộ chống rè gần như không phải ghìm cả bài với DJ, EDM.
- **Loa laptop**: giảm bass ảo vì đã có bass thật quanh 200 Hz; độ dày giữ như bản 2.15, phần thân sạch hơn.
- **Tai nghe, loa rời**: không còn khoét sâu vùng 230 Hz nên tiếng ấm, dày hơn.

## Bản 2.15: tiếng dày hơn trên loa laptop

- Bass được nâng ở đúng chỗ loa laptop bắt đầu phát được (khoảng 200 Hz) thay vì quanh 150 Hz, và không còn khoét vùng 285 Hz. Chỉ dùng bộ lọc thường, không thêm họa âm nên không làm tăng méo.
- Dải sáng trên loa nhỏ dịu bớt để cân với phần thân.
- Thêm nút sửa nhanh **Mỏng tiếng**: mỗi lần bấm thêm một nấc độ dày.

## Bản 2.14: nhạc trong hơn, giọng không bị trầm nuốt

- **Nhạc trầm dày, thu to** (EDM, DJ, Rap): trước đây trầm chiếm chỗ làm giọng nhỏ hơn bản gốc tới gần 6 dB trên tai nghe. Giờ trầm nhường chỗ trước, giọng gần như giữ nguyên.
- **Loa laptop**: "Bass ảo" được lọc dốc hơn nên không còn rò vào giọng (sạch hơn 8–9 dB với DJ, EDM, Rap); ứng dụng tự hạ mức đẩy khi thấy tiếng đang bị ép.
- **Mọi thể loại** trên loa: âm thanh tỏa rộng hơn, tiếng gõ và tiếng trống được nhấn đúng lúc.

## Bản 2.13: phim sống động hơn hẳn

Đo trên phim thật (Sintel, Tears of Steel của Blender Foundation, giấy phép CC BY) thì bản 2.12 làm cảnh đánh nhau, cháy nổ bị ép nhỏ lại. Bản này sửa:

- **Cảnh lớn không còn bị ép**: dải giữa, dải cao không nhỏ hơn bản gốc đáng kể, trầm tự nhường chỗ khi cảnh đã đầy tiếng.
- **Vòm rạp trên loa laptop và loa rời**: khử phần tiếng lọt chéo sang tai bên kia nên âm thanh tỏa ra ngoài hai loa. Hợp nhất khi ngồi chính giữa, trước máy.
- **Tiếng kính vỡ, kim loại** không còn bị bộ dịu âm "x, s" làm cùn; chỉ dịu khi có người nói.

## Bản 2.12: xem phim sống động hơn

Bấm **Xem phim** thì hiện thêm bảng chọn: Mọi phim, Hành động, Tình cảm, Kinh dị, Xem khuya. Mỗi kiểu tự đặt ba phần mới, có thể kéo tay:

- **Vòm rạp**: tiếng mưa, xe, đám đông, nhạc nền tỏa rộng hai bên; thoại ở giữa giữ nguyên. Phim chỉ có tiếng mono thì phần này không có tác dụng.
- **Thoại rõ**: tự nâng giọng đúng lúc có người nói.
- **Cảnh mạnh**: tiếng nổ, va đập có lực hơn; kéo về **Dịu** thì tiếng nổ được giữ nhỏ (dùng khi xem khuya).

## Bản 2.11: hết méo

Bản 2.9 và 2.10 thêm quá nhiều họa âm cho loa nhỏ, chúng lẫn vào dải giọng nên nghe méo. Bản này lọc dốc để họa âm chỉ nằm ở dải bass, bỏ phần bo đỉnh bass, và bớt Siêu bass của các thể loại sôi động. Độ sạch được đo tự động trong `tests/do-meo.test.js`.

## Bản 2.10: bass cho loa laptop

- Ứng dụng nhận ra loa gắn trong laptop và đặt sẵn điểm bass ở 200 Hz, không cần thử loa trước. Bấm **Thử loa có bass không** nếu muốn đo đúng máy của bạn.
- Trên loa nhỏ, **Tự động**, **Nhạc trẻ** và **Rock** có thêm Siêu bass.
- Sửa lỗi của bản 2.9: sau khi thử loa, dải 200–350 Hz bị nâng quá tay làm giọng ồm, đục.

## Bản 2.9: bass cho loa nhỏ, và biết loa của bạn phát được tới đâu

- **Loa laptop, loa nhỏ:** bass được dời vào đúng dải loa phát được, nhịp trống rõ hơn hẳn. Bấm **Thử loa có bass không** (10 giây): tiếng trầm dần, bấm nút khi không còn nghe rõ, ứng dụng nhớ điểm đó cho loa này.
- **Tai nghe, loa có sub:** nhạc trẻ và nhạc sôi động có thêm Siêu bass. Với bài thu sẵn đã to, giọng nhường bass thêm một chút; nếu thấy giọng chìm, bấm **Giọng bị chìm**.
- **Nhắc âm lượng:** nếu âm lượng Windows dưới 60%, ứng dụng nhắc tăng lên để bass có lực. Ứng dụng chỉ đọc, không tự đổi âm lượng này.

## Bản 2.8: bass mạnh hơn nữa

Mọi thể loại nhạc có bass sâu và lực đấm mạnh hơn; DJ, EDM, Rap tăng nhiều nhất. Bass được chừa thêm chỗ thay vì bị bo đỉnh, nên to hơn mà méo vẫn thấp (nút Tự động: khoảng 0,7% trên tín hiệu thử). Muốn mạnh nữa: bấm **Bass yếu** hoặc kéo **Siêu bass**.

## Cân tiếng cho đúng loa, đúng tai nghe

Mỗi loa, mỗi tai nghe phát lệch một kiểu: cái chói ở 4 kHz, cái ù ở 250 Hz. Cân một lần thì ứng dụng bù đúng chỗ lệch đó cho mọi thể loại, và nhớ riêng từng thiết bị.

- **Loa:** bấm **Đo và cân loa bằng micro**, giữ yên lặng khoảng 11 giây.
- **Tai nghe** (hoặc máy không có micro): bấm **Cân tiếng bằng tai**, nghe từng cặp tiếng “xì” rồi chọn tiếng thứ hai to hơn, bằng hay nhỏ hơn. Nhiều nhất 15 lần bấm.

Mức bù có giới hạn (tối đa −6 đến +4 dB) vì micro máy tính không phải micro đo chuyên dụng. Bấm **Bỏ cân** để quay lại.

## Tự nhận loa

Ứng dụng đọc loại thiết bị Windows đang phát rồi tự chuyển chế độ: tai nghe, loa laptop, loa Bluetooth nhỏ, loa màn hình, dàn có loa trầm. Cắm hay rút tai nghe thì đổi theo.

Loa rời thì Windows không cho biết có sub hay không. Khi đó ứng dụng dùng chế độ hợp cả hai (giữ trầm thật và thêm Bass ảo). Bấm **Thử loa có bass không** để biết chắc, hoặc **Đo và cân loa bằng micro**: ứng dụng phát vài tiếng thử trong khoảng 11 giây rồi nghe lại. Tiếng thu chỉ dùng để đo, không lưu và không gửi đi đâu. Nếu micro quá kém, ứng dụng giữ chế độ hợp cả hai thay vì đoán bừa.

Bạn chọn tay lúc nào cũng được; lựa chọn được nhớ riêng cho từng thiết bị. Bấm **Tự nhận** để quay lại.

## Bản 2.4: bass mạnh hơn

Mọi thể loại có thêm sub và bass, Siêu bass ở mức tối đa cũng mạnh hơn. Khi bass chạm trần, phần đỉnh được bo tròn nhẹ để tiếng đặc hơn mà không rè. Với bài thu sẵn đã rất to, giọng sẽ nhường chỗ cho bass, nên hãy tăng âm lượng Windows để bù.

## Bản 2.3 đổi gì về chất âm

- Khuếch đại theo độ to của cả bài, không theo từng nhịp, nên giữ được chỗ nhẹ, chỗ mạnh.
- Khuếch đại chừa chỗ cho bass, không còn đẩy giọng lên rồi ép bass xuống.
- Tự cân nhẹ tay hơn và gần như không bớt bass. Bớt tăng dải 3 kHz để đỡ chói.
- Thêm Lực trống, Làm mới dải cao (tạo lại âm sáng mà bản thu cũ đã mất) và phòng vang dày hơn, ít tiếng kim loại.

## Khuếch đại và Siêu bass

- **Khuếch đại 100–500%:** nhạc nhỏ được tăng đúng mức (200% = +6 dB, 500% = +14 dB). Nhạc đã to sẵn chỉ tăng thêm khoảng 3–5 dB, vì tín hiệu số có trần; ứng dụng giữ lại ở đó để không vỡ tiếng. Để 100% thì độ động tự nhiên nhất.
- **Siêu bass 0–100%:** cộng thêm vào Sub và Bass đang chỉnh, có bù để giọng hát không bị nhỏ đi.

Đo lại bằng `node tests/do-to-bass.js`.

## Đo chất âm

`node tests/do-am-thanh.js` in bảng đo từng kiểu âm trên từng thiết bị: bass có kéo giọng xuống không, độ méo, độ gắt, độ động, bass ngưng nhanh hay ngân, độ tách trái/phải, độ đục. Đây là số đo tín hiệu, không thay cho việc nghe thật.

## Kiểm thử

Chạy `node --test` (cần Node 22 trở lên). Bộ xử lý nằm trong thẻ `<script id="dsp">` của `index.html`.

## Bản quyền

© 2026–2027 tranhait.id.vn
