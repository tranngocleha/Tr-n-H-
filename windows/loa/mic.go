package loa

import "strings"

// ChonMic chọn mic để thu giọng ngoài phòng, -1 nếu không có. Mic Bluetooth bị bỏ qua: mở nó ra thì Windows hạ loa Bluetooth xuống mức cuộc gọi.
// Cổng thu ảo cũng bỏ qua vì đó là tiếng của máy chứ không phải của phòng. Danh sách để mic mặc định đứng đầu.
func ChonMic(ds []Info) int {
	for i, d := range ds {
		n := strings.ToLower(d.Name)
		if strings.HasPrefix(strings.ToUpper(d.Bus), "BTH") || has(n, "hands-free", "handsfree", "bluetooth", "ag audio", "airpod", "buds", "stereo mix", "stereomix", "what u hear", "loopback", "virtual", "cable output") {
			continue
		}
		return i
	}
	return -1
}
