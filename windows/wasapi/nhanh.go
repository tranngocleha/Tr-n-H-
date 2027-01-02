//go:build windows

package wasapi

import (
	"fmt"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

/* ---- luồng độ trễ thấp cho mic karaoke ---- */

var (
	iidClient2 = guid("{726778CD-F60A-4EDA-82DE-E47610CD78AA}")
	iidClient3 = guid("{7ED4EE07-8E67-4CD4-8C1A-2B7A5987AD42}")
	iidControl = guid("{F4B1A599-7266-4319-A8CA-E70ACB11E8CD}")
)

type clientProps struct {
	size    uint32
	offload int32
	loai    int32
	opt     uint32
}

// KhongHa dặn Windows đừng tự hạ tiếng của ứng dụng này khi có mic hay cuộc gọi đang mở.
func (s *Stream) KhongHa() {
	var c *Obj
	if s.client.call(14, uintptr(unsafe.Pointer(iidControl)), uintptr(unsafe.Pointer(&c))) != nil || c == nil {
		return
	}
	defer c.Release()
	if c2 := c.query(iidControl2); c2 != nil {
		c2.call(16, 1)
		c2.Release()
	}
}

// laFloat: định dạng trộn của Windows luôn là số thực 32-bit, nhưng kiểm lại cho chắc.
func laFloat(f *format) bool {
	b := (*[40]byte)(unsafe.Pointer(f))
	return f.Bits == 32 && f.Ch > 0 && (f.Tag == 3 || f.Tag == 0xFFFE && f.Extra >= 22 && b[24] == 3 && b[25] == 0)
}

// openNhanh mở thiết bị ở đúng định dạng của nó, với chu kỳ ngắn nhất từ khoảng 2,6 ms trở lên.
// tho: lấy tiếng chưa qua bộ lọc ồn, khử vọng, tự chỉnh mức mà trình điều khiển gắn sẵn (chúng làm giọng hát méo và chậm).
func openNhanh(d *Obj, svc *windows.GUID, tho, ngan bool) (*Stream, error) {
	c, err := activate(d, iidClient)
	if err != nil {
		return nil, err
	}
	s := &Stream{client: c}
	fail := func(ten string, err error) (*Stream, error) {
		s.Close()
		return nil, fmt.Errorf("%s: %w", ten, err)
	}
	if tho {
		if c2 := c.query(iidClient2); c2 != nil {
			p := &clientProps{size: 16, opt: 1}
			if c2.call(16, uintptr(unsafe.Pointer(p))) != nil { // thiết bị không có chế độ thô
				p.opt = 0
				c2.call(16, uintptr(unsafe.Pointer(p)))
			}
			c2.Release()
		}
	}
	var mix *format
	if err := c.call(8, uintptr(unsafe.Pointer(&mix))); err != nil || mix == nil {
		return fail("GetMixFormat", err)
	}
	defer coFree.Call(uintptr(unsafe.Pointer(mix)))
	if !laFloat(mix) {
		return fail("định dạng", fmt.Errorf("không phải số thực 32-bit"))
	}
	s.Rate, s.Ch = int(mix.Rate), int(mix.Ch)
	mo := false
	if c3 := c.query(iidClient3); ngan && c3 != nil {
		var def, fund, lo, hi uint32
		if c3.call(18, uintptr(unsafe.Pointer(mix)), uintptr(unsafe.Pointer(&def)), uintptr(unsafe.Pointer(&fund)), uintptr(unsafe.Pointer(&lo)), uintptr(unsafe.Pointer(&hi))) == nil && fund > 0 && lo < def {
			ky := lo
			for ky < mix.Rate*26/10000 && ky+fund < def {
				ky += fund
			}
			if err := c3.call(20, flagEvent, uintptr(ky), uintptr(unsafe.Pointer(mix)), 0); err != nil {
				c3.Release()
				return fail("InitializeSharedAudioStream", err)
			}
			s.Ky, mo = int(ky), true
		}
		c3.Release()
	} else if c3 != nil {
		c3.Release()
	}
	if !mo {
		if err := c.call(3, 0, flagEvent, 0, 0, uintptr(unsafe.Pointer(mix)), 0); err != nil {
			return fail("Initialize", err)
		}
		var def, lo int64
		if s.Ky = s.Rate / 100; c.call(9, uintptr(unsafe.Pointer(&def)), uintptr(unsafe.Pointer(&lo))) == nil && def > 0 {
			s.Ky = int(def * int64(s.Rate) / 10000000)
		}
	}
	if s.event, err = windows.CreateEvent(nil, 0, 0, nil); err != nil {
		return fail("CreateEvent", err)
	}
	if err := c.call(13, uintptr(s.event)); err != nil {
		return fail("SetEventHandle", err)
	}
	if err := c.call(14, uintptr(unsafe.Pointer(svc)), uintptr(unsafe.Pointer(&s.svc))); err != nil {
		return fail("GetService", err)
	}
	var n uint32
	if err := c.call(4, uintptr(unsafe.Pointer(&n))); err != nil {
		return fail("GetBufferSize", err)
	}
	s.Buf = int(n)
	return s, nil
}

func moNhanh(d *Obj, svc *windows.GUID, tho bool) (s *Stream, err error) {
	if s, err = openNhanh(d, svc, tho, true); err != nil {
		s, err = openNhanh(d, svc, tho, false)
	}
	return
}

// MicNhanh mở mic d.
func MicNhanh(d *Obj) (*Stream, error) { return moNhanh(d, iidCapture, true) }

// LoaNhanh mở một luồng phát riêng cho giọng trên thiết bị d.
func LoaNhanh(d *Obj) (*Stream, error) {
	s, err := moNhanh(d, iidRender, false)
	if err == nil {
		s.KhongHa()
	}
	return s, err
}

// Cho chờ tới khi một trong các luồng có việc.
func Cho(t time.Duration, ss ...*Stream) {
	h := make([]windows.Handle, len(ss))
	for i, s := range ss {
		h[i] = s.event
	}
	windows.WaitForMultipleObjects(h, false, uint32(t/time.Millisecond))
}
