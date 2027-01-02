//go:build windows

// Package wasapi gọi trực tiếp Core Audio của Windows (không cần cgo).
package wasapi

import (
	"fmt"
	"math"
	"runtime"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Obj là một con trỏ giao diện COM.
type Obj struct{ vt *[64]uintptr }

// HR là mã lỗi HRESULT.
type HR uint32

func (h HR) Error() string { return fmt.Sprintf("mã 0x%08X", uint32(h)) }

// call gọi hàm thứ i trong bảng hàm ảo. uintptrescapes bắt buộc: con trỏ truyền vào phải nằm trên heap.
//
//go:uintptrescapes
//go:noinline
func (o *Obj) call(i int, a ...uintptr) error {
	args := make([]uintptr, 1, 8)
	args[0] = uintptr(unsafe.Pointer(o))
	r, _, _ := syscall.SyscallN(o.vt[i], append(args, a...)...)
	if int32(r) < 0 {
		return HR(r)
	}
	return nil
}

func (o *Obj) Release() {
	if o != nil {
		syscall.SyscallN(o.vt[2], uintptr(unsafe.Pointer(o)))
	}
}

func (o *Obj) query(id *windows.GUID) *Obj {
	var p *Obj
	if o.call(0, uintptr(unsafe.Pointer(id)), uintptr(unsafe.Pointer(&p))) != nil {
		return nil
	}
	return p
}

func guid(s string) *windows.GUID {
	g, err := windows.GUIDFromString(s)
	if err != nil {
		panic(err)
	}
	return &g
}

var (
	clsidEnum     = guid("{BCDE0395-E52F-467C-8E3D-C4579291692E}")
	iidEnum       = guid("{A95664D2-9614-4F35-A746-DE8DB63617E6}")
	iidClient     = guid("{1CB9AD4C-DBFA-4C32-B178-C2F568A703B2}")
	iidRender     = guid("{F294ACFC-3146-4483-A7BF-ADDCA7C260E2}")
	iidCapture    = guid("{C8ADBD64-E71E-48A0-A4DE-185C395CD317}")
	iidManager2   = guid("{77AA99A0-1BD6-484F-8BC7-2C654C9A9B6F}")
	iidControl2   = guid("{BFB7FF88-7239-4FC9-8FA2-07C950BE9C6D}")
	iidChannelVol = guid("{1C158861-B533-4B30-B1CF-E853E51C59B8}")
	iidUnknown    = guid("{00000000-0000-0000-C000-000000000046}")
	iidAgile      = guid("{94EA2B94-E9CC-49E0-C0FF-EE64CA8F5B90}")
	iidHandler    = guid("{41D949AB-9862-444A-80F6-C261334DA5EB}")

	ole32      = windows.NewLazySystemDLL("ole32.dll")
	mmdev      = windows.NewLazySystemDLL("Mmdevapi.dll")
	avrt       = windows.NewLazySystemDLL("avrt.dll")
	coCreate   = ole32.NewProc("CoCreateInstance")
	coFree     = ole32.NewProc("CoTaskMemFree")
	activateIf = mmdev.NewProc("ActivateAudioInterfaceAsync")
	mmcss      = avrt.NewProc("AvSetMmThreadCharacteristicsW")
)

// Init gắn luồng hiện tại vào COM (MTA).
func Init() { runtime.LockOSThread(); windows.CoInitializeEx(0, windows.COINIT_MULTITHREADED) }

// Realtime xin Windows ưu tiên luồng hiện tại cho âm thanh.
func Realtime() {
	if mmcss.Find() == nil {
		name, idx := windows.StringToUTF16Ptr("Pro Audio"), new(uint32)
		mmcss.Call(uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(idx)))
	}
}

func Enumerator() (*Obj, error) {
	var p *Obj
	r, _, _ := coCreate.Call(uintptr(unsafe.Pointer(clsidEnum)), 0, 0x17, uintptr(unsafe.Pointer(iidEnum)), uintptr(unsafe.Pointer(&p)))
	if int32(r) < 0 {
		return nil, HR(r)
	}
	return p, nil
}

// DefaultDevice trả về thiết bị phát mặc định cho nhạc.
func DefaultDevice(en *Obj) (*Obj, error) {
	var d *Obj
	err := en.call(4, 0, 1, uintptr(unsafe.Pointer(&d)))
	return d, err
}

func takeString(p *uint16) string {
	if p == nil {
		return ""
	}
	defer coFree.Call(uintptr(unsafe.Pointer(p)))
	return windows.UTF16PtrToString(p)
}

func DeviceID(d *Obj) string {
	var p *uint16
	if d.call(5, uintptr(unsafe.Pointer(&p))) != nil {
		return ""
	}
	return takeString(p)
}

func activate(d *Obj, id *windows.GUID) (*Obj, error) {
	var p *Obj
	err := d.call(3, uintptr(unsafe.Pointer(id)), 0x17, 0, uintptr(unsafe.Pointer(&p)))
	return p, err
}

type format struct {
	Tag, Ch     uint16
	Rate, Bytes uint32
	Align, Bits uint16
	Extra       uint16
	_           [22]byte
}

const (
	flagLoopback = 0x00020000
	flagEvent    = 0x00040000
	flagConvert  = 0x80000000 | 0x08000000 // AUTOCONVERTPCM | SRC_DEFAULT_QUALITY
)

// Stream là một luồng phát hoặc bắt tiếng, float 32-bit stereo.
type Stream struct {
	client, svc *Obj
	event       windows.Handle
	Rate, Buf   int
	Ch, Ky      int // số kênh (0 nghĩa là 2); chu kỳ của thiết bị, tính bằng khung
}

func (s *Stream) kenh() int {
	if s.Ch == 0 {
		return 2
	}
	return s.Ch
}

func (s *Stream) open(flags uintptr, hns int64, svc *windows.GUID) error {
	f := &format{Tag: 3, Ch: 2, Rate: uint32(s.Rate), Bytes: uint32(s.Rate * 8), Align: 8, Bits: 32}
	if err := s.client.call(3, 0, flags, uintptr(hns), 0, uintptr(unsafe.Pointer(f)), 0); err != nil {
		return fmt.Errorf("Initialize: %w", err)
	}
	ev, err := windows.CreateEvent(nil, 0, 0, nil)
	if err != nil {
		return err
	}
	s.event = ev
	if err := s.client.call(13, uintptr(ev)); err != nil {
		return fmt.Errorf("SetEventHandle: %w", err)
	}
	if err := s.client.call(14, uintptr(unsafe.Pointer(svc)), uintptr(unsafe.Pointer(&s.svc))); err != nil {
		return fmt.Errorf("GetService: %w", err)
	}
	return nil
}

func (s *Stream) Start() error { return s.client.call(10) }

func (s *Stream) Close() {
	if s == nil {
		return
	}
	s.client.call(11)
	s.svc.Release()
	s.client.Release()
	if s.event != 0 {
		windows.CloseHandle(s.event)
	}
}

func (s *Stream) Wait(d time.Duration) {
	windows.WaitForSingleObject(s.event, uint32(d/time.Millisecond))
}

// OpenRender mở luồng phát ở đúng tần số mẫu của thiết bị.
func OpenRender(d *Obj) (*Stream, error) {
	c, err := activate(d, iidClient)
	if err != nil {
		return nil, err
	}
	s := &Stream{client: c, Rate: 48000}
	var mix *format
	if c.call(8, uintptr(unsafe.Pointer(&mix))) == nil && mix != nil {
		s.Rate = int(mix.Rate)
		coFree.Call(uintptr(unsafe.Pointer(mix)))
	}
	if err := s.open(flagEvent|flagConvert, 300000, iidRender); err != nil {
		s.Close()
		return nil, err
	}
	var n uint32
	if err := c.call(4, uintptr(unsafe.Pointer(&n))); err != nil {
		s.Close()
		return nil, err
	}
	s.Buf = int(n)
	s.KhongHa()
	return s, nil
}

// Padding là số khung đang chờ phát.
func (s *Stream) Padding() (int, error) {
	var n uint32
	err := s.client.call(6, uintptr(unsafe.Pointer(&n)))
	return int(n), err
}

// Write đưa n khung cho fill điền (xen kẽ trái/phải).
func (s *Stream) Write(n int, fill func([]float32)) error {
	var p *float32
	if err := s.svc.call(3, uintptr(n), uintptr(unsafe.Pointer(&p))); err != nil {
		return err
	}
	fill(unsafe.Slice(p, n*s.kenh()))
	return s.svc.call(4, uintptr(n), 0)
}

// Read đọc hết các gói đang chờ; x nil nghĩa là im lặng.
func (s *Stream) Read(got func(x []float32, n int)) error {
	for {
		var n, fl uint32
		var p *float32
		if err := s.svc.call(5, uintptr(unsafe.Pointer(&n))); err != nil {
			return err
		}
		if n == 0 {
			return nil
		}
		if err := s.svc.call(3, uintptr(unsafe.Pointer(&p)), uintptr(unsafe.Pointer(&n)), uintptr(unsafe.Pointer(&fl)), 0, 0); err != nil {
			return err
		}
		if fl&2 != 0 || p == nil {
			got(nil, int(n))
		} else {
			got(unsafe.Slice(p, int(n)*s.kenh()), int(n))
		}
		if err := s.svc.call(4, uintptr(n)); err != nil {
			return err
		}
	}
}

/* ---- bắt tiếng theo tiến trình (Windows 10 2004 trở lên) ---- */

type handler struct {
	vt *[4]uintptr
	ev atomic.Uintptr
}

var done = &handler{vt: &[4]uintptr{
	syscall.NewCallback(func(this *handler, id *windows.GUID, out *uintptr) uintptr {
		if *id == *iidUnknown || *id == *iidAgile || *id == *iidHandler {
			*out = uintptr(unsafe.Pointer(this))
			return 0
		}
		*out = 0
		return 0x80004002
	}),
	syscall.NewCallback(func(this *handler) uintptr { return 2 }),
	syscall.NewCallback(func(this *handler) uintptr { return 1 }),
	syscall.NewCallback(func(this *handler, op uintptr) uintptr {
		windows.SetEvent(windows.Handle(this.ev.Load()))
		return 0
	}),
}}

type activation struct{ typ, pid, mode uint32 }
type propBlob struct {
	vt   uint16
	_    [6]byte
	size uint32
	_    uint32
	p    *activation
}

// OpenCapture bắt tiếng của cây tiến trình pid (exclude=false) hoặc của mọi thứ trừ cây đó (exclude=true).
func OpenCapture(pid uint32, exclude bool, rate int) (*Stream, error) {
	if err := activateIf.Find(); err != nil {
		return nil, err
	}
	pv := &propBlob{vt: 65, size: 12, p: &activation{typ: 1, pid: pid}}
	if exclude {
		pv.p.mode = 1
	}
	ev, err := windows.CreateEvent(nil, 0, 0, nil)
	if err != nil {
		return nil, err
	}
	done.ev.Store(uintptr(ev)) // không đóng: Windows có thể báo xong muộn
	path := windows.StringToUTF16Ptr(`VAD\Process_Loopback`)
	var op *Obj
	r, _, _ := activateIf.Call(uintptr(unsafe.Pointer(path)), uintptr(unsafe.Pointer(iidClient)), uintptr(unsafe.Pointer(pv)), uintptr(unsafe.Pointer(done)), uintptr(unsafe.Pointer(&op)))
	if int32(r) < 0 {
		return nil, fmt.Errorf("ActivateAudioInterfaceAsync: %w", HR(r))
	}
	defer op.Release()
	if w, _ := windows.WaitForSingleObject(ev, 5000); w != 0 {
		return nil, fmt.Errorf("Windows không trả lời yêu cầu bắt tiếng")
	}
	runtime.KeepAlive(pv)
	var hr uint32
	var c *Obj
	if err := op.call(3, uintptr(unsafe.Pointer(&hr)), uintptr(unsafe.Pointer(&c))); err != nil {
		return nil, err
	}
	if int32(hr) < 0 || c == nil {
		return nil, fmt.Errorf("kích hoạt bắt tiếng: %w", HR(hr))
	}
	s := &Stream{client: c, Rate: rate}
	if err := s.open(flagLoopback|flagEvent|flagConvert, 2000000, iidCapture); err != nil {
		s.Close()
		return nil, err
	}
	return s, nil
}

/* ---- hệ số âm lượng của từng ứng dụng ---- */

// Session là phiên âm thanh của một ứng dụng trên một thiết bị.
type Session struct {
	ctl, ctl2, ch *Obj
	Pid           uint32
	ID            string
}

func (s *Session) Close() { s.ch.Release(); s.ctl2.Release(); s.ctl.Release() }

// Expired cho biết ứng dụng đã đóng phiên này.
func (s *Session) Expired() bool {
	var v int32
	return s.ctl.call(3, uintptr(unsafe.Pointer(&v))) != nil || v == 2
}
func (s *Session) Active() bool {
	var v int32
	return s.ctl.call(3, uintptr(unsafe.Pointer(&v))) == nil && v == 1
}

// Gains trả về hệ số từng kênh. Chúng độc lập với thanh trượt trong Volume Mixer.
func (s *Session) Gains() []float32 {
	var n uint32
	if s.ch.call(3, uintptr(unsafe.Pointer(&n))) != nil || n == 0 || n > 32 {
		return nil
	}
	v := make([]float32, n)
	if s.ch.call(7, uintptr(n), uintptr(unsafe.Pointer(&v[0]))) != nil {
		return nil
	}
	return v
}

// SetGains đặt mọi kênh về g.
func (s *Session) SetGains(g float32) error {
	v := s.Gains()
	if v == nil {
		return fmt.Errorf("không đọc được kênh")
	}
	for i := range v {
		v[i] = g
	}
	return s.ch.call(6, uintptr(len(v)), uintptr(unsafe.Pointer(&v[0])), 0)
}

// Near cho biết phiên đang ở đúng mức g (sai số 20%).
func (s *Session) Near(g float32) bool {
	v := s.Gains()
	return v != nil && math.Abs(float64(v[0]/g-1)) < .2
}

// Sessions liệt kê các phiên trên mọi thiết bị phát đang hoạt động.
func Sessions(en *Obj) (out []*Session, err error) {
	var col *Obj
	if err = en.call(3, 0, 1, uintptr(unsafe.Pointer(&col))); err != nil {
		return
	}
	defer col.Release()
	var nd uint32
	col.call(3, uintptr(unsafe.Pointer(&nd)))
	for i := uint32(0); i < nd; i++ {
		var d *Obj
		if col.call(4, uintptr(i), uintptr(unsafe.Pointer(&d))) != nil {
			continue
		}
		m, e := activate(d, iidManager2)
		d.Release()
		if e != nil {
			continue
		}
		var se *Obj
		if m.call(5, uintptr(unsafe.Pointer(&se))) == nil {
			var n int32
			se.call(3, uintptr(unsafe.Pointer(&n)))
			for j := int32(0); j < n; j++ {
				s := &Session{}
				if se.call(4, uintptr(j), uintptr(unsafe.Pointer(&s.ctl))) != nil {
					continue
				}
				s.ctl2, s.ch = s.ctl.query(iidControl2), s.ctl.query(iidChannelVol)
				if s.ctl2 == nil || s.ch == nil {
					s.Close()
					continue
				}
				s.ctl2.call(14, uintptr(unsafe.Pointer(&s.Pid)))
				var p *uint16
				if s.ctl2.call(13, uintptr(unsafe.Pointer(&p))) == nil {
					s.ID = takeString(p)
				}
				out = append(out, s)
			}
			se.Release()
		}
		m.Release()
	}
	return
}
