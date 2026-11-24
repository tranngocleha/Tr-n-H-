export interface Service {
  slug: string;
  title: string;
  /** Tên ngắn dùng trong menu */
  navTitle: string;
  summary: string;
  icon: 'document' | 'send' | 'search' | 'scale';
  basis: string;
  /** Đối tượng thường yêu cầu */
  audience: string;
}

export const services: Service[] = [
  {
    slug: 'lap-vi-bang',
    title: 'Lập vi bằng',
    navTitle: 'Lập vi bằng',
    summary:
      'Thừa hành viên trực tiếp chứng kiến và ghi nhận sự kiện, hành vi có thật thành văn bản — nguồn chứng cứ để Tòa án và cơ quan có thẩm quyền xem xét.',
    icon: 'document',
    basis: 'Điều 26–32 Nghị định 151/2026/NĐ-CP',
    audience: 'Cá nhân, doanh nghiệp, cơ quan, tổ chức',
  },
  {
    slug: 'tong-dat-van-ban',
    title: 'Tống đạt giấy tờ, hồ sơ, tài liệu',
    navTitle: 'Tống đạt giấy tờ',
    summary:
      'Thông báo, giao nhận giấy tờ, hồ sơ, tài liệu của Tòa án nhân dân, Viện kiểm sát nhân dân và cơ quan thi hành án dân sự theo hợp đồng dịch vụ.',
    icon: 'send',
    basis: 'Điều 22–25 Nghị định 151/2026/NĐ-CP',
    audience: 'Tòa án nhân dân, Viện kiểm sát nhân dân, cơ quan thi hành án dân sự',
  },
  {
    slug: 'xac-minh-dieu-kien-thi-hanh-an',
    title: 'Xác minh điều kiện thi hành án',
    navTitle: 'Xác minh điều kiện thi hành án',
    summary:
      'Xác minh tài sản, thu nhập, địa chỉ và các điều kiện thi hành án của người phải thi hành án theo yêu cầu của đương sự, người có quyền lợi, nghĩa vụ liên quan.',
    icon: 'search',
    basis: 'Điều 33–38 Nghị định 151/2026/NĐ-CP',
    audience: 'Đương sự, người có quyền lợi, nghĩa vụ liên quan',
  },
  {
    slug: 'to-chuc-thi-hanh-an',
    title: 'Tổ chức thi hành án theo yêu cầu',
    navTitle: 'Tổ chức thi hành án',
    summary:
      'Tổ chức thi hành bản án, quyết định theo yêu cầu của đương sự thông qua hợp đồng dịch vụ, theo trình tự, thủ tục của pháp luật về thi hành án dân sự.',
    icon: 'scale',
    basis: 'Điều 39–46 Nghị định 151/2026/NĐ-CP',
    audience: 'Người được thi hành án, người phải thi hành án',
  },
];

export const serviceHref = (slug: string) => `/dich-vu/${slug}/`;
