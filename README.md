# Website Văn phòng Thi hành án dân sự Tây Nam

Website giới thiệu văn phòng và các dịch vụ của Thừa hành viên: lập vi bằng, tống đạt giấy tờ, xác minh điều kiện thi hành án, tổ chức thi hành án.

Website là trang tĩnh (không cần máy chủ ứng dụng hay cơ sở dữ liệu), dựng bằng [Astro](https://astro.build). Sau khi build, toàn bộ website nằm trong thư mục `dist/` và có thể đặt lên bất kỳ dịch vụ lưu trữ web nào.

## Các trang

| Đường dẫn | Nội dung |
|---|---|
| `/` | Trang chủ |
| `/gioi-thieu/` | Giới thiệu văn phòng, căn cứ pháp lý, nguyên tắc hành nghề |
| `/dich-vu/` | Tổng quan dịch vụ và bốn trang chi tiết: lập vi bằng, tống đạt, xác minh điều kiện thi hành án, tổ chức thi hành án |
| `/chi-phi/` | Cách tính chi phí theo Điều 52–54 Nghị định 151/2026/NĐ-CP |
| `/kien-thuc/` | Bài viết kiến thức pháp luật |
| `/hoi-dap/` | Câu hỏi thường gặp |
| `/lien-he/` | Thông tin liên hệ, biểu mẫu gửi yêu cầu, bản đồ |

## Việc cần làm trước khi đưa website lên mạng

1. **Điền thông tin văn phòng** trong tệp [`src/config/site.ts`](src/config/site.ts): điện thoại, Zalo, email, địa chỉ, giờ làm việc, Trưởng văn phòng, quyết định thành lập / đăng ký hoạt động, mã số thuế, tỉnh thành đặt trụ sở, đường dẫn nhúng bản đồ.
   Trường nào còn để trống thì website hiển thị "Đang cập nhật" hoặc tự ẩn phần tương ứng.
2. **Rà soát nội dung pháp lý.** Nội dung được biên soạn từ toàn văn Nghị định 151/2026/NĐ-CP và các quy định của Luật Thi hành án dân sự số 106/2025/QH15 được viện dẫn trên trang. Thừa hành viên của văn phòng cần đọc lại toàn bộ trước khi công bố và cập nhật khi quy định thay đổi.
3. **Thay logo.** Biểu trưng la bàn hiện tại là logo tạm, nằm trong `src/components/Logo.astro` và `public/favicon.svg`.
4. **Khai báo tên miền** trong `astro.config.mjs` (hằng số `SITE_URL`) để website tự tạo sitemap và thẻ canonical.

## Chỉnh sửa nội dung

| Muốn sửa | Sửa ở đâu |
|---|---|
| Thông tin liên hệ, thông tin pháp nhân, đội ngũ, biểu chi phí niêm yết | `src/config/site.ts` |
| Tên và mô tả ngắn của bốn dịch vụ | `src/data/services.ts` |
| Nội dung chi tiết từng dịch vụ | `src/pages/dich-vu/*.astro` |
| Câu hỏi thường gặp | `src/data/faq.ts` |
| Bài viết kiến thức | `src/content/kien-thuc/*.md` |
| Màu sắc, phông chữ, kiểu dáng | `src/styles/global.css` (các biến ở đầu tệp) |

### Thêm bài viết mới

Tạo một tệp `.md` trong `src/content/kien-thuc/`. Tên tệp chính là đường dẫn của bài (viết không dấu, nối bằng dấu gạch ngang). Mở đầu tệp bằng phần khai báo:

```md
---
title: 'Tiêu đề bài viết'
description: 'Tóm tắt một đến hai câu.'
date: 2026-12-01
category: 'Vi bằng'
---

## Đề mục đầu tiên

Nội dung bài viết viết bằng Markdown…
```

### Công khai đội ngũ và biểu chi phí

Trong `src/config/site.ts`:

```ts
team: [
  { name: 'Họ và tên', role: 'Trưởng văn phòng – Thừa hành viên', cardNumber: 'Số Thẻ' },
],
fees: [
  { item: 'Tên công việc', price: 'Mức chi phí', note: 'Ghi chú' },
],
```

Khi hai danh sách này có dữ liệu, mục "Đội ngũ" ở trang Giới thiệu và bảng "Biểu chi phí niêm yết" ở trang Chi phí sẽ tự hiện ra.

## Chạy và build

Yêu cầu Node.js 22.23.4 trở lên.

```bash
npm install
```

Xem thử trên máy (tự cập nhật khi sửa tệp), mở http://localhost:4321:

```bash
npm run dev
```

Tạo bản phát hành trong thư mục `dist/`:

```bash
npm run build
```

Xem thử bản phát hành:

```bash
npm run preview
```

## Đưa lên mạng

Tải toàn bộ nội dung thư mục `dist/` lên dịch vụ lưu trữ web (hosting thông thường, Cloudflare Pages, Netlify, Vercel, GitHub Pages…). Với các dịch vụ build tự động, dùng lệnh build `npm run build` và thư mục xuất bản `dist`.

Nếu website chạy trong thư mục con thay vì ở gốc tên miền (ví dụ GitHub Pages dạng `ten.github.io/ten-kho-ma/`), đặt biến môi trường `BASE_PATH=/ten-kho-ma/` khi build.

## Về biểu mẫu liên hệ

Biểu mẫu ở trang Liên hệ không gửi dữ liệu về máy chủ nào: khi bấm nút, trình duyệt mở ứng dụng email của người dùng với nội dung đã điền sẵn, gửi tới địa chỉ khai báo ở `site.email`. Website không lưu trữ thông tin người dùng nhập. Nếu sau này cần nhận yêu cầu trực tiếp trên website, có thể nối biểu mẫu với một dịch vụ nhận biểu mẫu hoặc máy chủ riêng.
