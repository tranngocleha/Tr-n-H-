import { defineConfig } from 'astro/config';
import sitemap from '@astrojs/sitemap';

// Tên miền chính thức của website, ví dụ: 'https://tenmien.vn'.
// Để trống khi chưa có tên miền. Khi điền, sitemap và thẻ canonical sẽ tự được tạo.
const SITE_URL = process.env.SITE_URL || '';

// Đường dẫn gốc. Giữ '/' khi chạy trên tên miền riêng.
// Chỉ đổi (ví dụ '/ten-kho-ma/') khi chạy trong thư mục con, như GitHub Pages.
const BASE_PATH = process.env.BASE_PATH || '/';

export default defineConfig({
  site: SITE_URL || undefined,
  base: BASE_PATH,
  trailingSlash: 'always',
  integrations: SITE_URL ? [sitemap()] : [],
});
