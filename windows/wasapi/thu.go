//go:build windows && thu

package wasapi

import "unsafe"

func OpenMic(rate int) (*Stream, error) {
	en, err := Enumerator()
	if err != nil {
		return nil, err
	}
	var d *Obj
	if err := en.call(4, 1, 0, uintptr(unsafe.Pointer(&d))); err != nil {
		return nil, err
	}
	c, err := activate(d, iidClient)
	if err != nil {
		return nil, err
	}
	s := &Stream{client: c, Rate: rate}
	return s, s.open(flagEvent|flagConvert, 1000000, iidCapture)
}

// OwnSession lấy hệ số kênh của chính luồng s.
func OwnSession(s *Stream) *Session {
	o := &Session{}
	s.client.call(14, uintptr(unsafe.Pointer(iidChannelVol)), uintptr(unsafe.Pointer(&o.ch)))
	return o
}
