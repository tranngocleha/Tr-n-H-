// Tự chọn thể loại theo tên bài. Chạy: node --test
const { test } = require('node:test'), assert = require('node:assert'), fs = require('fs'), path = require('path');
const h = fs.readFileSync(path.join(__dirname, '../index.html'), 'utf8'), a = h.indexOf('const khongDau'), b = h.indexOf('// giuTay:');
const theLoai = new Function(h.slice(a, b) + ';return theLoai')();
const CAU = {
  'Bolero / nhạc vàng': ['Tuyệt Phẩm Bolero Trữ Tình Hay Nhất 2024', 'LK Nhạc Vàng Hải Ngoại Chọn Lọc', 'Nhạc Lính Xưa Trước 1975', 'Slow Rock Trữ Tình'],
  'DJ / Vinahouse': ['NONSTOP 2024 Vinahouse Bay Phòng', 'Nhạc Trữ Tình Remix DJ Căng Cực', 'Việt Mix 2023'],
  'EDM / Remix': ['Nhạc Trữ Tình Remix Hay Nhất', 'Best EDM Mix', 'Alan Walker - Faded (Remix)'],
  'Cải lương / vọng cổ': ['Trích đoạn cải lương Lan và Điệp', 'Tân Cổ Giao Duyên Hay Nhất'],
  'Nhạc cách mạng': ['Nhạc Đỏ Hào Hùng', 'Những Ca Khúc Cách Mạng Bất Hủ', 'Cô gái mở đường - Trường Sơn'],
  'Dân ca': ['Dân Ca Quan Họ Bắc Ninh', 'Độc tấu đàn bầu', 'Ví dặm xứ Nghệ'],
  'Rap / Hip-hop': ['RAP VIỆT Mùa 3 - Tập 5', 'Cypher Nhà Làm'],
  'Rock': ['Rock Việt Tuyển Chọn'], 'Acoustic': ['Acoustic Cover Nhẹ Nhàng'],
  'Cổ điển / không lời': ['Nhạc Không Lời Thư Giãn', 'Beethoven - Moonlight Sonata'],
  'Nhạc trẻ': ['SƠN TÙNG M-TP | OFFICIAL MUSIC VIDEO', 'Nhạc Trẻ Hay Nhất Hiện Nay'],
  'Phim hành động': ['Phim Hành Động Võ Thuật Thuyết Minh'], 'Phim kinh dị': ['Phim Ma Kinh Dị Thái Lan'], 'Xem phim': ['Dune: Part Two | Official Trailer', 'Phim Lẻ Hay 2024'],
  'Nói chuyện / tin tức': ['Thời sự 19h VTV1', 'Podcast chuyện đi làm', 'Đọc truyện đêm khuya'],
  '': ['Diễm Xưa - Khánh Ly', 'Nhạc Phim Hoàn Châu Cách Cách', 'Con đường xưa em đi', '', 'Trapped in the house', '日本語', 'Băng rôn quảng cáo'],
};
for (const [n, ds] of Object.entries(CAU)) test('tên bài → ' + (n || 'không nhận ra'), () => { for (const t of ds) assert.equal(theLoai(t), n, t); });
