package loa

import "strings"

// ChonMic chọn mic để thu giọng ngoài phòng, -1 nếu không có. Mic Bluetooth bị bỏ qua: mở nó ra thì Windows hạ loa Bluetooth xuống mức cuộc gọi.
// Cổng thu ảo cũng bỏ qua vì đó là tiếng của máy chứ không phải của phòng. Danh sách để mic mặc định đứng đầu.
func ChonMic(ds []Info) int {
	for i, d := range ds {
		n := strings.ToLower(d.Name)
		if CuocGoi(d) || has(n, "bluetooth", "airpod", "buds", "stereo mix", "stereomix", "what u hear", "loopback", "virtual", "cable output") {
			continue
		}
		return i
	}
	return -1
}

// CuocGoi: cổng này là Bluetooth. Mic Bluetooth đang mở, hoặc loa mang tên "Hands-Free", nghĩa là cả thiết bị đang ở chế độ cuộc gọi: một kênh, mất tiếng cao và tiếng trầm.
func CuocGoi(d Info) bool {
	n := strings.ToLower(d.Name)
	return strings.HasPrefix(strings.ToUpper(d.Bus), "BTH") || has(n, "hands-free", "handsfree", "ag audio")
}
