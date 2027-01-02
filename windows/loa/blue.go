package loa

import "strings"

// Cong là một ngõ phát hoặc thu đang dùng được.
type Cong struct {
	Info
	Thu  bool // ngõ thu (mic)
	Phat bool // nhạc đang ra ngõ này
}

// MayBT là một loa, tai nghe hay mic Bluetooth đang nối với máy.
type MayBT struct {
	Ten  string `json:"ten"`
	Loa  bool   `json:"loa"`  // phát được nhạc
	Mic  bool   `json:"mic"`  // thu được tiếng
	Phat bool   `json:"phat"` // nhạc đang ra đây
	Goi  bool   `json:"goi"`  // nhạc đang ra ngõ cuộc gọi, tiếng kém
}

// Các tình trạng của bộ Bluetooth trong máy.
const (
	SongKhongRo = iota // chưa hỏi được
	SongBat
	SongTat
	SongKhongCo // máy không có Bluetooth
)

// TenGon bỏ phần Windows thêm vào: "Headphones (2- WS-858 Stereo)" còn "WS-858".
func TenGon(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.Index(s, "("); i >= 0 && strings.HasSuffix(s, ")") {
		s = strings.TrimSpace(s[i+1 : len(s)-1])
	}
	if i := strings.Index(s, "- "); i > 0 && strings.Trim(s[:i], "0123456789") == "" {
		s = s[i+2:]
	}
	for doi := true; doi; {
		doi = false
		for _, d := range []string{" stereo", " hands-free ag audio", " hands-free", " ag audio", " handsfree"} {
			if len(s) > len(d) && strings.EqualFold(s[len(s)-len(d):], d) {
				s, doi = strings.TrimSpace(s[:len(s)-len(d)]), true
			}
		}
	}
	return s
}

// Blue gộp các ngõ tiếng Bluetooth thành từng thiết bị. noi là tên thiết bị âm thanh mà bộ Bluetooth báo đang nối: có máy giao tiếng
// Bluetooth cho chip âm thanh nên ngõ tiếng không ghi là Bluetooth, lúc đó nhận ra nhờ tên.
func Blue(ds []Cong, noi []string) []MayBT {
	out := []MayBT{}
	tim := func(ten string) *MayBT {
		for i := range out {
			if strings.EqualFold(out[i].Ten, ten) {
				return &out[i]
			}
		}
		out = append(out, MayBT{Ten: ten})
		return &out[len(out)-1]
	}
	for _, d := range ds {
		ten := TenGon(d.Name)
		la := CuocGoi(d.Info)
		for _, n := range noi {
			la = la || strings.EqualFold(n, ten)
		}
		if !la {
			continue
		}
		m, goi := tim(ten), has(strings.ToLower(d.Name), "hands-free", "handsfree", "ag audio")
		m.Mic = m.Mic || d.Thu
		m.Loa = m.Loa || !d.Thu && !goi
		if d.Phat {
			m.Phat, m.Goi = true, goi
		}
	}
	for _, n := range noi {
		tim(n)
	}
	return out
}
