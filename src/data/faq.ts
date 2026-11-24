export interface FaqItem {
  q: string;
  /** Câu trả lời, có thể dùng thẻ HTML đơn giản (<strong>, <a>, <br>) */
  a: string;
  group: 'Về văn phòng' | 'Vi bằng' | 'Thi hành án' | 'Chi phí';
  /** Hiển thị ở trang chủ */
  featured?: boolean;
}

export const faq: FaqItem[] = [
  // ───── Về văn phòng ─────
  {
    group: 'Về văn phòng',
    featured: true,
    q: 'Văn phòng thi hành án dân sự có phải là cơ quan nhà nước không?',
    a: 'Không. Văn phòng thi hành án dân sự là <strong>tổ chức hành nghề của Thừa hành viên</strong> (khoản 1 Điều 29 Luật Thi hành án dân sự 2025), hoạt động ngoài công lập và chịu sự quản lý nhà nước của Ủy ban nhân dân cấp tỉnh, Sở Tư pháp. Cơ quan thi hành án dân sự của Nhà nước là hệ thống riêng thuộc Bộ Tư pháp. Hai bên phối hợp với nhau nhưng không phải là một.',
  },
  {
    group: 'Về văn phòng',
    featured: true,
    q: 'Thừa hành viên là ai? Có khác Thừa phát lại trước đây không?',
    a: 'Từ ngày 01/7/2026, khi Luật Thi hành án dân sự số 106/2025/QH15 có hiệu lực, chức danh <strong>Thừa phát lại được đổi tên thành Thừa hành viên</strong> và Văn phòng Thừa phát lại được đổi tên thành văn phòng thi hành án dân sự. Thừa hành viên là người được Nhà nước giao nhiệm vụ thi hành các bản án, quyết định và thực hiện các công việc khác theo quy định của pháp luật. Tổ chức và hoạt động được quy định tại Nghị định 151/2026/NĐ-CP, thay thế Nghị định 08/2020/NĐ-CP.',
  },
  {
    group: 'Về văn phòng',
    q: 'Làm sao biết một Thừa hành viên đang hành nghề hợp pháp?',
    a: 'Thừa hành viên chỉ được hành nghề sau khi được cấp Thẻ Thừa hành viên và phải xuất trình Thẻ, mặc trang phục khi hành nghề. Danh sách Thừa hành viên hành nghề được Sở Tư pháp đăng tải công khai trên Cổng thông tin điện tử của Sở (Điều 13, Điều 14 Nghị định 151/2026/NĐ-CP). Bạn có quyền yêu cầu xem Thẻ trước khi làm việc.',
  },
  {
    group: 'Về văn phòng',
    q: 'Văn phòng thực hiện những công việc gì?',
    a: 'Theo Điều 15 Nghị định 151/2026/NĐ-CP, phạm vi hoạt động gồm: (1) tổ chức thi hành án theo quy định của pháp luật về thi hành án dân sự; (2) xác minh điều kiện thi hành án theo yêu cầu của đương sự và người có quyền lợi, nghĩa vụ liên quan; (3) tống đạt giấy tờ, hồ sơ, tài liệu; (4) lập vi bằng theo yêu cầu của cơ quan, tổ chức, cá nhân.',
  },

  // ───── Vi bằng ─────
  {
    group: 'Vi bằng',
    featured: true,
    q: 'Vi bằng có thay thế được văn bản công chứng không?',
    a: 'Không. Vi bằng <strong>không thay thế văn bản công chứng, văn bản chứng thực, văn bản hành chính khác</strong> (khoản 3 Điều 27 Nghị định 151/2026/NĐ-CP). Vi bằng ghi nhận sự kiện, hành vi có thật mà Thừa hành viên trực tiếp chứng kiến, và là nguồn chứng cứ để Tòa án, cơ quan có thẩm quyền xem xét khi giải quyết vụ việc.',
  },
  {
    group: 'Vi bằng',
    featured: true,
    q: 'Có thể mua bán nhà đất bằng vi bằng không?',
    a: 'Không. Thừa hành viên không được lập vi bằng để xác nhận nội dung, việc ký tên trong hợp đồng, giao dịch thuộc phạm vi công chứng, chứng thực; cũng không được ghi nhận sự kiện, hành vi để chuyển quyền sử dụng, quyền sở hữu đất đai, tài sản không có giấy tờ chứng minh (khoản 4, khoản 5 Điều 28 Nghị định 151/2026/NĐ-CP). Giao dịch nhà đất cần thực hiện đúng hình thức mà pháp luật về đất đai, nhà ở quy định.',
  },
  {
    group: 'Vi bằng',
    q: 'Văn phòng có lập vi bằng ở tỉnh, thành phố khác được không?',
    a: 'Được. Thừa hành viên được lập vi bằng để ghi nhận các sự kiện, hành vi có thật <strong>trên phạm vi toàn quốc</strong>, trừ các trường hợp không được lập vi bằng theo Điều 28 (Điều 26 Nghị định 151/2026/NĐ-CP).',
  },
  {
    group: 'Vi bằng',
    q: 'Cần chuẩn bị gì khi yêu cầu lập vi bằng?',
    a: 'Bạn cần giấy tờ tùy thân (vi bằng ghi họ tên, địa chỉ, số định danh cá nhân của người yêu cầu) và các thông tin, tài liệu liên quan đến sự kiện, hành vi cần ghi nhận, nếu có. Người yêu cầu chịu trách nhiệm về tính chính xác, hợp pháp của thông tin, tài liệu mình cung cấp (khoản 3 Điều 29 Nghị định 151/2026/NĐ-CP).',
  },
  {
    group: 'Vi bằng',
    q: 'Có thể thỏa thuận lập vi bằng từ xa, qua phương tiện điện tử không?',
    a: 'Thỏa thuận về việc lập vi bằng thông qua phương tiện điện tử dưới hình thức thông điệp dữ liệu được coi là thỏa thuận bằng văn bản. Vi bằng cũng có thể được lập bằng văn bản giấy hoặc văn bản điện tử trên môi trường số (khoản 2 Điều 29, khoản 2 Điều 30 Nghị định 151/2026/NĐ-CP). Tuy nhiên, Thừa hành viên vẫn phải <strong>trực tiếp chứng kiến</strong> sự kiện, hành vi được ghi nhận.',
  },
  {
    group: 'Vi bằng',
    q: 'Làm mất vi bằng thì có xin cấp lại được không?',
    a: 'Người yêu cầu và người tham gia lập vi bằng có thể yêu cầu văn phòng đang lưu trữ bản gốc cấp bản sao vi bằng và trả chi phí cấp bản sao (Điều 32 Nghị định 151/2026/NĐ-CP).',
  },

  // ───── Thi hành án ─────
  {
    group: 'Thi hành án',
    featured: true,
    q: 'Tôi có được chọn văn phòng thi hành án dân sự thay vì cơ quan thi hành án dân sự không?',
    a: 'Đương sự có quyền yêu cầu văn phòng thi hành án dân sự tổ chức thi hành án theo quy định của pháp luật. Lưu ý: với cùng một nội dung yêu cầu trong một bản án, quyết định, bạn <strong>chỉ được yêu cầu một nơi</strong> — một văn phòng thi hành án dân sự hoặc một cơ quan thi hành án dân sự (khoản 1 Điều 39 Nghị định 151/2026/NĐ-CP). Hãy liên hệ để được xem xét vụ việc cụ thể có thuộc trường hợp văn phòng được tổ chức thi hành hay không.',
  },
  {
    group: 'Thi hành án',
    q: 'Văn phòng có tự cưỡng chế thi hành án được không?',
    a: 'Thừa hành viên tổ chức việc tự nguyện thi hành án, thỏa thuận thi hành án và có văn bản <strong>đề nghị cơ quan thi hành án dân sự ra quyết định áp dụng biện pháp bảo đảm</strong> (cơ quan này phải ra quyết định trong 24 giờ hoặc từ chối bằng văn bản có nêu lý do). Nếu sau 05 ngày làm việc kể từ khi nhận quyết định áp dụng biện pháp bảo đảm mà người phải thi hành án không tự nguyện thi hành hoặc các bên không thỏa thuận được, hồ sơ được chuyển cho cơ quan thi hành án dân sự tiếp tục tổ chức thi hành (Điều 43, Điều 44 Nghị định 151/2026/NĐ-CP).',
  },
  {
    group: 'Thi hành án',
    q: 'Bản án đang do cơ quan thi hành án dân sự thi hành, tôi có nhờ văn phòng xác minh tài sản được không?',
    a: 'Được. Việc xác minh điều kiện thi hành án của Thừa hành viên cũng được thực hiện đối với các bản án, quyết định do cơ quan thi hành án dân sự hoặc văn phòng thi hành án dân sự khác đang tổ chức thi hành (Điều 33 Nghị định 151/2026/NĐ-CP).',
  },
  {
    group: 'Thi hành án',
    q: 'Thông tin xác minh điều kiện thi hành án có được bảo mật không?',
    a: 'Có. Thông tin xác minh chỉ được sử dụng cho mục đích thi hành bản án, quyết định. Thừa hành viên, văn phòng, người yêu cầu và các bên liên quan đều có trách nhiệm bảo mật thông tin được cung cấp; vi phạm có thể bị xử lý hành chính, hình sự và phải bồi thường thiệt hại (Điều 36 Nghị định 151/2026/NĐ-CP).',
  },

  // ───── Chi phí ─────
  {
    group: 'Chi phí',
    featured: true,
    q: 'Chi phí lập vi bằng là bao nhiêu?',
    a: 'Pháp luật không ấn định một mức cố định: chi phí lập vi bằng do người yêu cầu và văn phòng <strong>thỏa thuận</strong>, gồm thù lao thực hiện công việc, chi phí đi lại, lưu trú, chi phí cho người làm chứng và chi phí khác nếu có (Điều 52, khoản 1 Điều 54 Nghị định 151/2026/NĐ-CP). Chi phí được ghi rõ trong thỏa thuận lập vi bằng trước khi thực hiện.',
  },
  {
    group: 'Chi phí',
    q: 'Chi phí của văn phòng có được công khai không?',
    a: 'Có. Văn phòng thi hành án dân sự có nghĩa vụ công khai lịch làm việc, thủ tục, chi phí thực hiện công việc của Thừa hành viên và nội quy tiếp cơ quan, tổ chức, cá nhân tại trụ sở (điểm a khoản 2 Điều 17 Nghị định 151/2026/NĐ-CP).',
  },
];

export const faqGroups = ['Về văn phòng', 'Vi bằng', 'Thi hành án', 'Chi phí'] as const;
