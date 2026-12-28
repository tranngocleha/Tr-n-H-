//go:build windows

package wasapi

import (
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"

	"loaxin/loa"
)

/* ---- nhận biết thiết bị phát ---- */

type propKey struct {
	id  windows.GUID
	pid uint32
}
type propVariant struct {
	vt uint16
	_  [6]byte
	v  uintptr
	_  uintptr
}
type jackDesc struct {
	mapping, color uint32
	conn, geo, gen int32
	port, plugged  int32
	_              [4]uint32
}

const (
	fmtDevice   = "{A45C254E-DF1C-4EFD-8020-67D146A850E0}"
	fmtEndpoint = "{1DA5D803-D492-4EDD-8C23-E0C0FFEE7F0E}"
)

var (
	keyName  = &propKey{*guid(fmtDevice), 14}
	keyBus   = &propKey{*guid(fmtDevice), 24}
	keyForm  = &propKey{*guid(fmtEndpoint), 0}
	keyChans = &propKey{*guid(fmtEndpoint), 3}

	iidTopology  = guid("{2A07407E-6497-4A18-9787-32F79BD0D98F}")
	iidPart      = guid("{AE2DE0E4-5BCA-4F2D-AA46-5D13F8FDB3A9}")
	iidJack      = guid("{4509F757-2D46-4637-8E62-CE7DB944F57B}")
	iidVolume    = guid("{5CDF2C82-841E-4546-9722-0CF74078229A}")
	variantClear = ole32.NewProc("PropVariantClear")
	powerCaps    = windows.NewLazySystemDLL("powrprof.dll").NewProc("GetPwrCapabilities")
)

func prop(st *Obj, k *propKey) (text string, num uint32, ok bool) {
	v := &propVariant{}
	if st.call(5, uintptr(unsafe.Pointer(k)), uintptr(unsafe.Pointer(v))) != nil {
		return
	}
	defer variantClear.Call(uintptr(unsafe.Pointer(v)))
	switch v.vt {
	case 31: // VT_LPWSTR
		if p := *(**uint16)(unsafe.Pointer(&v.v)); p != nil {
			return windows.UTF16PtrToString(p), 0, true
		}
	case 19: // VT_UI4
		return "", uint32(v.v), true
	}
	return
}

// jacks hỏi trình điều khiển xem thiết bị là loa gắn liền hay giắc cắm; nhiều máy không trả lời.
func jacks(d *Obj) (out []loa.Jack) {
	top, err := activate(d, iidTopology)
	if err != nil {
		return
	}
	defer top.Release()
	var con, peer *Obj
	if top.call(4, 0, uintptr(unsafe.Pointer(&con))) != nil || con == nil {
		return
	}
	defer con.Release()
	if con.call(8, uintptr(unsafe.Pointer(&peer))) != nil || peer == nil {
		return
	}
	defer peer.Release()
	part := peer.query(iidPart)
	if part == nil {
		return
	}
	defer part.Release()
	var j *Obj
	if part.call(13, 0x17, uintptr(unsafe.Pointer(iidJack)), uintptr(unsafe.Pointer(&j))) != nil || j == nil {
		return
	}
	defer j.Release()
	var n uint32
	if j.call(3, uintptr(unsafe.Pointer(&n))) != nil {
		return
	}
	for i := uint32(0); i < n && i < 16; i++ {
		x := &jackDesc{}
		if j.call(4, uintptr(i), uintptr(unsafe.Pointer(x))) == nil {
			out = append(out, loa.Jack{Port: int(x.port), Connected: x.plugged != 0})
		}
	}
	return
}

var laptop = sync.OnceValue(func() bool { // máy có nắp gập
	if powerCaps.Find() != nil {
		return false
	}
	b := new([256]byte)
	r, _, _ := powerCaps.Call(uintptr(unsafe.Pointer(b)))
	return r&0xFF != 0 && b[2] != 0
})

// Describe đọc mọi thứ Windows biết về thiết bị phát d.
func Describe(d *Obj) loa.Info {
	in := loa.Info{ID: DeviceID(d), Form: -1, Laptop: laptop(), Jacks: jacks(d)}
	var st *Obj
	if d.call(4, 0, uintptr(unsafe.Pointer(&st))) != nil || st == nil {
		return in
	}
	defer st.Release()
	in.Name, _, _ = prop(st, keyName)
	in.Bus, _, _ = prop(st, keyBus)
	if _, v, ok := prop(st, keyForm); ok {
		in.Form = int(v)
	}
	_, in.Channels, _ = prop(st, keyChans)
	return in
}

// Volume đọc âm lượng Windows của thiết bị (0..1), chỉ đọc chứ không đổi; -1 nếu không đọc được hoặc đang tắt tiếng.
func Volume(d *Obj) float64 {
	o, err := activate(d, iidVolume)
	if err != nil {
		return -1
	}
	defer o.Release()
	var v float32
	var mute int32
	if o.call(9, uintptr(unsafe.Pointer(&v))) != nil || o.call(15, uintptr(unsafe.Pointer(&mute))) != nil || mute != 0 {
		return -1
	}
	return float64(v)
}
