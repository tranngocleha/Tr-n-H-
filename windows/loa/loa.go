// Package loa đoán thiết bị phát là tai nghe, loa nhỏ không có sub hay loa lớn, từ những gì Windows báo.
package loa

import "strings"

// Info là những gì đọc được từ Windows; mục nào không đọc được thì để giá trị rỗng.
type Info struct {
	ID, Name string
	Bus      string // HDAUDIO, INTELAUDIO, USB, BTHENUM...
	Form     int    // EndpointFormFactor, -1 = không rõ
	Channels uint32 // mặt nạ kênh loa thật, 0 = không rõ
	Jacks    []Jack
	Laptop   bool
}

// Jack là một cổng ra: Port 0 = giắc cắm, 1 = loa gắn liền, 2 = cả hai, 3 = không rõ.
type Jack struct {
	Port      int
	Connected bool
}

// Guess là kết quả đoán. Mode: phone, small, big hoặc mix (không chắc: giữ trầm thật và thêm bass ảo).
type Guess struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Mode string `json:"mode"`
	Sure bool   `json:"sure"`
	Why  string `json:"why"`
	Low  int    `json:"low"` // loa phát rõ từ khoảng bao nhiêu Hz, 0 = không biết
}

func has(s string, words ...string) bool {
	for _, w := range words {
		if strings.Contains(s, w) {
			return true
		}
	}
	return false
}

func Detect(d Info) Guess {
	g := func(mode string, sure bool, why string) Guess {
		return Guess{ID: d.ID, Name: d.Name, Mode: mode, Sure: sure, Why: why}
	}
	n, bus := strings.ToLower(d.Name), strings.ToUpper(d.Bus)
	bt := strings.HasPrefix(bus, "BTH")
	phones := has(n, "headphone", "headset", "earphone", "earbud", "earpod", "airpod", "buds", "tai nghe")
	onboard := has(bus, "HDAUDIO", "INTELAUDIO", "SOUNDWIRE") || bus == "" && has(n, "realtek", "conexant", "synaptics", "cirrus", "idt high", "high definition audio")

	if has(n, "subwoofer", "soundbar", "partybox", "boombox", "home theater", "home cinema") || d.Channels&8 != 0 {
		return g("big", true, "dàn loa có loa trầm")
	}
	// Windows hay ghi mọi thiết bị Bluetooth là "Headphones", nên phải xét tên loa trước
	if has(n, "soundlink", "jbl go", "jbl flip", "jbl clip", "jbl charge", "ue boom", "wonderboom", "srs-x", "loa bluetooth", "bluetooth speaker", "portable speaker") || bt && d.Form == 3 && has(n, "speaker") {
		return g("small", true, "loa Bluetooth nhỏ, không có sub")
	}
	integrated, plugged := false, false
	for _, j := range d.Jacks {
		integrated = integrated || j.Port == 1 || j.Port == 2
	}
	for _, j := range d.Jacks { // Windows luôn báo "đang cắm" khi máy không dò được giắc, nên chỉ tin khi có cả loa gắn liền
		plugged = plugged || integrated && len(d.Jacks) > 1 && j.Port == 0 && j.Connected
	}
	speakerToo := has(n, "speaker", "loa") // "Speakers / Headphones": một ngõ dùng chung
	switch {
	case d.Form == 3 || d.Form == 5 || d.Form == 6 || phones && !speakerToo:
		return g("phone", true, "tai nghe")
	case plugged:
		return g("phone", true, "tai nghe cắm vào máy")
	case d.Form == 9:
		return g("small", false, "loa trong màn hình hoặc TV, thường không có sub")
	case d.Form == 8 || d.Form == 7:
		return g("big", false, "ngõ ra số, thường nối với dàn loa")
	case integrated, d.Laptop && onboard:
		r := g("small", !phones, "loa gắn trong máy, không có sub")
		if d.Laptop {
			r.Low = 200 // loa laptop mỏng, bên dưới mức này gần như không ra tiếng
		}
		return r
	case bt:
		return g("small", false, "loa Bluetooth, thường không có sub")
	}
	return g("mix", false, "loa rời, Windows không cho biết có sub hay không")
}
