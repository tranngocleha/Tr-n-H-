/**
 * THÔNG TIN VĂN PHÒNG — chỉnh sửa tại MỘT nơi duy nhất này.
 *
 * Mọi trang (đầu trang, chân trang, trang Liên hệ, nút gọi nhanh, dữ liệu SEO)
 * đều lấy thông tin từ đây. Trường nào để trống ('') thì website hiển thị
 * "Đang cập nhật" hoặc tự ẩn phần tương ứng — không có thông tin giả nào được hiển thị.
 */

export interface TeamMember {
  /** Họ và tên */
  name: string;
  /** Chức danh, ví dụ: "Trưởng văn phòng – Thừa hành viên" */
  role: string;
  /** Số Thẻ Thừa hành viên (nếu muốn công khai) */
  cardNumber?: string;
}

export interface FeeRow {
  /** Tên công việc, ví dụ: "Lập vi bằng ghi nhận hiện trạng nhà" */
  item: string;
  /** Mức chi phí niêm yết, ví dụ: "Từ 2.000.000 đ" */
  price: string;
  /** Ghi chú thêm (không bắt buộc) */
  note?: string;
}

export const site = {
  /** Tên đầy đủ của văn phòng */
  name: 'Văn phòng Thi hành án dân sự Tây Nam',
  /** Tên riêng, dùng trong logo */
  brand: 'Tây Nam',
  /** Mô tả ngắn dùng cho công cụ tìm kiếm và mạng xã hội */
  description:
    'Văn phòng Thi hành án dân sự Tây Nam — tổ chức hành nghề của Thừa hành viên: lập vi bằng, tống đạt giấy tờ, xác minh điều kiện thi hành án và tổ chức thi hành án theo yêu cầu.',

  // ───── Liên hệ ─────
  /** Số điện thoại hiển thị, ví dụ: '0900 000 000' */
  phone: '',
  /** Số Zalo (chỉ gồm chữ số), ví dụ: '0900000000' */
  zalo: '',
  /** Email nhận yêu cầu, ví dụ: 'lienhe@tenmien.vn' */
  email: '',
  /** Địa chỉ trụ sở đầy đủ */
  address: '',
  /** Giờ làm việc, ví dụ: 'Thứ Hai – Thứ Sáu: 7h30 – 17h00; Thứ Bảy: 7h30 – 11h30' */
  workingHours: '',
  /** Đường dẫn nhúng Google Maps (lấy ở Google Maps → Chia sẻ → Nhúng bản đồ → sao chép phần src) */
  mapEmbedUrl: '',
  /** Trang Facebook của văn phòng (đường dẫn đầy đủ) */
  facebook: '',

  // ───── Thông tin pháp lý của văn phòng ─────
  /** Họ tên Trưởng văn phòng */
  headOfOffice: '',
  /** Số, ngày quyết định cho phép thành lập / giấy đăng ký hoạt động */
  license: '',
  /** Mã số thuế */
  taxCode: '',
  /** Tỉnh, thành phố nơi đặt trụ sở (dùng để nêu địa bàn tống đạt) */
  province: '',

  // ───── Nội dung tùy chọn ─────
  /** Danh sách Thừa hành viên, thư ký nghiệp vụ. Để rỗng thì mục "Đội ngũ" tự ẩn. */
  team: [] as TeamMember[],
  /** Bảng chi phí niêm yết. Để rỗng thì trang Chi phí chỉ nêu nguyên tắc tính chi phí. */
  fees: [] as FeeRow[],
};

/** Dòng chữ hiển thị thay cho thông tin chưa điền */
export const PENDING = 'Đang cập nhật';

/** Trả về giá trị, hoặc "Đang cập nhật" nếu chưa điền */
export const orPending = (value: string) => (value.trim() ? value : PENDING);

/** Đường dẫn gọi điện từ số điện thoại hiển thị */
export const telHref = (phone: string) => `tel:${phone.replace(/[^\d+]/g, '')}`;

/** Đường dẫn mở Zalo */
export const zaloHref = (zalo: string) => `https://zalo.me/${zalo.replace(/\D/g, '')}`;
