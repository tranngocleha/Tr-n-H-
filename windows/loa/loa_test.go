package loa

import (
	"strings"
	"testing"
)

func TestDetect(t *testing.T) {
	in, jackOff, jackOn := Jack{1, true}, Jack{0, false}, Jack{0, true}
	for _, c := range []struct {
		what string
		d    Info
		mode string
		sure bool
	}{
		{"loa laptop Realtek", Info{Name: "Speakers (Realtek(R) Audio)", Bus: "HDAUDIO", Form: 1, Laptop: true, Jacks: []Jack{in}}, "small", true},
		{"loa laptop, máy không báo giắc", Info{Name: "Loa (Realtek(R) Audio)", Bus: "INTELAUDIO", Form: 1, Laptop: true}, "small", true},
		{"laptop chung ngõ, chưa cắm", Info{Name: "Speakers (Realtek(R) Audio)", Bus: "HDAUDIO", Form: 1, Laptop: true, Jacks: []Jack{in, jackOff}}, "small", true},
		{"laptop chung ngõ, đã cắm tai nghe", Info{Name: "Speakers (Realtek(R) Audio)", Bus: "HDAUDIO", Form: 1, Laptop: true, Jacks: []Jack{in, jackOn}}, "phone", true},
		{"laptop ghi Speaker/Headphone", Info{Name: "Speaker/Headphone (Realtek(R) Audio)", Bus: "HDAUDIO", Form: 1, Laptop: true}, "small", false},
		{"tai nghe cắm giắc", Info{Name: "Headphones (Realtek(R) Audio)", Bus: "HDAUDIO", Form: 3, Laptop: true, Jacks: []Jack{jackOn}}, "phone", true},
		{"tai nghe USB", Info{Name: "Speakers (HyperX Cloud II Headset)", Bus: "USB", Form: 5}, "phone", true},
		{"AirPods", Info{Name: "Headphones (AirPods Pro)", Bus: "BTHENUM", Form: 3}, "phone", true},
		{"loa Bluetooth bị ghi là tai nghe", Info{Name: "Headphones (JBL Flip 6)", Bus: "BTHENUM", Form: 3}, "small", true},
		{"loa Bluetooth lạ", Info{Name: "Speakers (ABC-123)", Bus: "BTHENUM", Form: 1}, "small", false},
		{"màn hình HDMI", Info{Name: "DELL U2419H (NVIDIA High Definition Audio)", Bus: "HDAUDIO", Form: 9}, "small", false},
		{"loa rời cắm máy bàn", Info{Name: "Speakers (Realtek(R) Audio)", Bus: "HDAUDIO", Form: 1, Jacks: []Jack{jackOn}}, "mix", false},
		{"loa rời USB trên laptop", Info{Name: "Speakers (USB Audio Device)", Bus: "USB", Form: 1, Laptop: true}, "mix", false},
		{"dàn 5.1", Info{Name: "Speakers (Realtek(R) Audio)", Bus: "HDAUDIO", Form: 1, Channels: 0x3F}, "big", true},
		{"optical", Info{Name: "Realtek Digital Output", Bus: "HDAUDIO", Form: 8, Laptop: true}, "big", false},
		{"không đọc được gì", Info{Form: -1}, "mix", false},
	} {
		if g := Detect(c.d); g.Mode != c.mode || g.Sure != c.sure {
			t.Errorf("%s: %+v", c.what, g)
		} else if want := c.d.Laptop && strings.HasPrefix(c.what, "l") && g.Mode == "small"; (g.Low == 200) != want {
			t.Errorf("%s: điểm cắt %d", c.what, g.Low)
		}
	}
}
