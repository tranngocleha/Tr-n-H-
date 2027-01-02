package loa

import (
	"reflect"
	"testing"
)

func TestTenGon(t *testing.T) {
	for v, ra := range map[string]string{
		"Headphones (WS-858 Stereo)": "WS-858", "Headset (2- WS-858 Hands-Free AG Audio)": "WS-858", "Tai nghe (JBL Flip 6)": "JBL Flip 6",
		"Speakers (Loa (phòng khách) Stereo)": "Loa (phòng khách)", "Headphones (WH-1000XM4)": "WH-1000XM4", "Stereo": "Stereo", "": "",
	} {
		if g := TenGon(v); g != ra {
			t.Errorf("%q: %q, cần %q", v, g, ra)
		}
	}
}

func TestBlue(t *testing.T) {
	loa := Cong{Info: Info{Name: "Headphones (WS-858 Stereo)", Bus: "BTHENUM"}}
	goi := Cong{Info: Info{Name: "Headset (WS-858 Hands-Free AG Audio)", Bus: "BTHHFENUM"}}
	mic, may, usb := goi, Cong{Info: Info{Name: "Speakers (Realtek(R) Audio)", Bus: "HDAUDIO"}}, Cong{Info: Info{Name: "Microphone (USB PnP)", Bus: "USB"}, Thu: true}
	chip := Cong{Info: Info{Name: "Headphones (WS-858)", Bus: "INTELAUDIO"}, Phat: true}
	mic.Thu = true
	phat := func(c Cong) Cong { c.Phat = true; return c }
	for ten, x := range map[string]struct {
		ds  []Cong
		noi []string
		ra  []MayBT
	}{
		"không có gì":                  {[]Cong{phat(may), usb}, nil, []MayBT{}},
		"nhạc ra mic có loa":           {[]Cong{phat(loa), goi, may, mic, usb}, []string{"WS-858"}, []MayBT{{"WS-858", true, true, true, false}}},
		"nối rồi, nhạc ra loa máy":     {[]Cong{loa, phat(may), mic}, nil, []MayBT{{"WS-858", true, true, false, false}}},
		"ra ngõ cuộc gọi":              {[]Cong{loa, phat(goi), mic}, nil, []MayBT{{"WS-858", true, true, true, true}}},
		"chỉ có mic":                   {[]Cong{phat(may), mic}, nil, []MayBT{{"WS-858", false, true, false, false}}},
		"chip âm thanh lo Bluetooth":   {[]Cong{chip}, []string{"WS-858"}, []MayBT{{"WS-858", true, false, true, false}}},
		"đã nối nhưng chưa có ngõ":     {[]Cong{phat(may)}, []string{"JBL"}, []MayBT{{"JBL", false, false, false, false}}},
		"hai thiết bị, không lẫn nhau": {[]Cong{phat(loa), {Info: Info{Name: "Headphones (JBL)", Bus: "BTHENUM"}}}, nil, []MayBT{{"WS-858", true, false, true, false}, {"JBL", true, false, false, false}}},
	} {
		if g := Blue(x.ds, x.noi); !reflect.DeepEqual(g, x.ra) {
			t.Errorf("%s: %+v, cần %+v", ten, g, x.ra)
		}
	}
}
