const base = import.meta.env.BASE_URL.replace(/\/$/, '');

/** Tạo đường dẫn nội bộ có kèm đường dẫn gốc (base) của website. */
export const href = (path: string) => `${base}${path.startsWith('/') ? path : `/${path}`}`;

/** So sánh đường dẫn hiện tại với một mục menu để tô sáng mục đang xem. */
export const isActive = (currentPath: string, path: string) => {
  const current = currentPath.replace(base, '') || '/';
  return path === '/' ? current === '/' : current.startsWith(path);
};

/** Định dạng ngày theo kiểu Việt Nam: 24/11/2026 */
export const formatDate = (date: Date) =>
  new Intl.DateTimeFormat('vi-VN', { day: '2-digit', month: '2-digit', year: 'numeric', timeZone: 'UTC' }).format(date);
