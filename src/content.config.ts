import { defineCollection } from 'astro:content';
import { glob } from 'astro/loaders';
import { z } from 'astro/zod';

/**
 * Bài viết "Kiến thức pháp luật".
 * Mỗi bài là một tệp .md trong thư mục src/content/kien-thuc/ — tên tệp chính là đường dẫn của bài.
 */
const kienThuc = defineCollection({
  loader: glob({ pattern: '**/*.md', base: './src/content/kien-thuc' }),
  schema: z.object({
    /** Tiêu đề bài viết */
    title: z.string(),
    /** Tóm tắt 1–2 câu, hiển thị ở danh sách bài và kết quả tìm kiếm */
    description: z.string(),
    /** Ngày đăng, dạng 2026-11-24 */
    date: z.coerce.date(),
    /** Ngày cập nhật gần nhất (không bắt buộc) */
    updated: z.coerce.date().optional(),
    /** Chuyên mục */
    category: z.string().default('Kiến thức'),
  }),
});

export const collections = { 'kien-thuc': kienThuc };
