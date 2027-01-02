//go:build windows

package wasapi

import (
	"unsafe"

	"loaxin/loa"
)

/* ---- thu âm ---- */

const flagGhi = flagEvent | flagConvert

func openGhi(d *Obj, flags uintptr, rate int) (*Stream, error) {
	c, err := activate(d, iidClient)
	if err != nil {
		return nil, err
	}
	s := &Stream{client: c, Rate: rate}
	if err := s.open(flags, 10000000, iidCapture); err != nil { // đệm 1 giây: ghi đĩa có khựng cũng không mất tiếng
		s.Close()
		return nil, err
	}
	return s, nil
}

// OpenLoopback bắt đúng những gì đang ra thiết bị phát d.
func OpenLoopback(d *Obj, rate int) (*Stream, error) { return openGhi(d, flagGhi|flagLoopback, rate) }

// OpenCaptureDevice mở một mic.
func OpenCaptureDevice(d *Obj, rate int) (*Stream, error) { return openGhi(d, flagGhi, rate) }

// Mics liệt kê các mic đang cắm, mic mặc định đứng đầu. Người gọi phải Release từng cái.
func Mics(en *Obj) (ds []*Obj, in []loa.Info) {
	them := func(d *Obj) {
		i := Describe(d)
		for _, x := range in {
			if x.ID == i.ID {
				d.Release()
				return
			}
		}
		ds, in = append(ds, d), append(in, i)
	}
	var d, col *Obj
	if en.call(4, 1, 0, uintptr(unsafe.Pointer(&d))) == nil && d != nil {
		them(d)
	}
	if en.call(3, 1, 1, uintptr(unsafe.Pointer(&col))) != nil || col == nil {
		return
	}
	defer col.Release()
	var n uint32
	col.call(3, uintptr(unsafe.Pointer(&n)))
	for i := uint32(0); i < n && i < 32; i++ {
		var d *Obj
		if col.call(4, uintptr(i), uintptr(unsafe.Pointer(&d))) == nil && d != nil {
			them(d)
		}
	}
	return
}

// MicBan trả về tên mic Bluetooth đang được một chương trình nào đó mở, rỗng nếu không có.
func MicBan(en *Obj) (ten string) {
	ds, in := Mics(en)
	for i, d := range ds {
		if ten == "" && loa.CuocGoi(in[i]) && dangMo(d) {
			ten = in[i].Name
		}
		d.Release()
	}
	return
}

func dangMo(d *Obj) (mo bool) {
	m, err := activate(d, iidManager2)
	if err != nil {
		return
	}
	defer m.Release()
	var se *Obj
	if m.call(5, uintptr(unsafe.Pointer(&se))) != nil || se == nil {
		return
	}
	defer se.Release()
	var n int32
	se.call(3, uintptr(unsafe.Pointer(&n)))
	for j := int32(0); j < n && !mo; j++ {
		var c *Obj
		if se.call(4, uintptr(j), uintptr(unsafe.Pointer(&c))) != nil || c == nil {
			continue
		}
		var v int32
		mo = c.call(3, uintptr(unsafe.Pointer(&v))) == nil && v == 1
		c.Release()
	}
	return
}
