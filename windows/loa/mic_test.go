package loa

import "testing"

func TestChonMic(t *testing.T) {
	bt, trong, usb, ao := Info{Name: "Headset (WS-858 Hands-Free AG Audio)", Bus: "BTHHFENUM"}, Info{Name: "Microphone Array (Realtek(R) Audio)", Bus: "HDAUDIO"}, Info{Name: "Microphone (USB PnP Sound Device)", Bus: "USB"}, Info{Name: "Stereo Mix (Realtek(R) Audio)", Bus: "HDAUDIO"}
	for _, c := range []struct {
		ds  []Info
		moi int
	}{{nil, -1}, {[]Info{bt}, -1}, {[]Info{bt, trong}, 1}, {[]Info{usb, trong}, 0}, {[]Info{ao, bt, usb}, 2}} {
		if k := ChonMic(c.ds); k != c.moi {
			t.Errorf("%v: chọn %d, đúng ra %d", c.ds, k, c.moi)
		}
	}
}
