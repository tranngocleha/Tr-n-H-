//go:build windows

package main

import (
	"errors"
	"fmt"
	"log"
	"math"
	"math/cmplx"
	"os"
	"os/exec"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"loaxin/dsp"
	"loaxin/hat"
	"loaxin/loa"
	"loaxin/pipe"
	w "loaxin/wasapi"
)

/*
Cách hoạt động, không cần driver:
 1. hạ hệ số kênh của mọi ứng dụng xuống -50 dB, nên tiếng gốc gần như không ra loa;
 2. bắt tiếng của mọi ứng dụng trừ chính mình, bù lại đúng 50 dB (Windows trộn bằng số thực 32-bit nên không mất chi tiết);
 3. xử lý rồi phát ra thiết bị mặc định.

Khi thoát, hệ số kênh được trả về 1.
*/
const (
	duck     = 0.003162278
	toneAmp  = 0.002 // -54 dB ở 100 Hz: tai không nghe thấy
	toneFreq = 100
	specN    = 8192
	bandsN   = 80
)

// thay được khi thử nghiệm (xem thu.go)
var (
	openCapture = w.OpenCapture
	selfTest    func(*w.Obj) (float64, error)
	moNhac      = w.OpenLoopback
	moMic       = w.OpenCaptureDevice
)

func init() { selfTest = calibrate }

type status struct {
	On   bool   `json:"on"`
	Apps int    `json:"apps"`
	Err  string `json:"err,omitempty"`
	Cg   string `json:"cg,omitempty"` // loa Bluetooth đang bị hạ xuống mức cuộc gọi: tên mic gây ra
}

type engine struct {
	mu     sync.Mutex
	st     status
	params *dsp.Params
	mix    hat.Params // phòng mix karaoke
	mixDo  hat.Do
	dirty  bool
	meter  dsp.Meter
	auto   [5]float64
	dev    loa.Guess // thiết bị đang phát
	bt     bool      // thiết bị đó là Bluetooth
	vol    float64   // âm lượng Windows 0..1, -1 = không đọc được
	spec   [specN]float64
	vao    [specN]float64 // tiếng chưa xử lý, để tự chỉnh Equalizer
	specI  int
	rate   int
	smooth [specN / 2]float64
	muc    float64   // độ to của nhạc lần đo gần nhất, dB
	mucLuc time.Time // lúc đo
	nhanh  *nhanh    // nơi nhận bản sao tiếng ra loa khi thu âm, nil = không thu

	first    chan struct{} // đóng khi nhận thông số đầu tiên
	quit     chan struct{}
	finished chan struct{}
	stopOnce sync.Once
}

func newEngine() *engine {
	return &engine{vol: -1, meter: dsp.Meter{G: 1}, rate: 48000, first: make(chan struct{}), quit: make(chan struct{}), finished: make(chan struct{})}
}

func (e *engine) set(p dsp.Params, mix hat.Params) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.params == nil {
		close(e.first)
	}
	e.params, e.mix, e.dirty = &p, mix, true
}
func (e *engine) status(f func(*status)) {
	e.mu.Lock()
	f(&e.st)
	e.mu.Unlock()
}

// look nhận biết lại thiết bị phát (cắm, rút tai nghe thì kết quả đổi theo).
func (e *engine) look(dev *w.Obj) {
	in, vol := w.Describe(dev), w.Volume(dev)
	g := loa.Detect(in)
	e.mu.Lock()
	old := e.dev
	e.dev, e.vol, e.bt = g, vol, loa.CuocGoi(in)
	e.mu.Unlock()
	if g != old {
		log.Printf("nhận biết: %+v -> %s, chắc chắn: %v (%s)", in, g.Mode, g.Sure, g.Why)
	}
}
func (e *engine) device() loa.Guess {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.dev
}

// mucNhac là độ to của nhạc đang ra loa; co = false nghĩa là chưa đo được.
func (e *engine) mucNhac() (v float64, co bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.muc, e.st.On && time.Since(e.mucLuc) < time.Second
}

func (e *engine) blue() bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.bt
}

func (e *engine) volume() float64 {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.vol
}

// stop dừng và chờ trả lại âm lượng cho các ứng dụng.
func (e *engine) stop() {
	e.stopOnce.Do(func() { close(e.quit) })
	select {
	case <-e.finished:
	case <-time.After(4 * time.Second):
	}
}
func (e *engine) sleep(d time.Duration) bool {
	select {
	case <-e.quit:
		return false
	case <-time.After(d):
		return true
	}
}

func (e *engine) run() {
	defer close(e.finished)
	w.Init()
	select {
	case <-e.quit:
		return
	case <-e.first:
	}
	fail := func(msg string, err error) {
		log.Print(msg, " | ", err)
		e.status(func(s *status) { *s = status{Err: fmt.Sprintf("%s (%v)", msg, err)} })
	}
	if v := windows.RtlGetVersion(); v.BuildNumber < 19041 {
		fail("Xử lý toàn máy cần Windows 10 bản 2004 trở lên hoặc Windows 11. Bạn vẫn mở file nhạc trong ứng dụng này được", fmt.Errorf("bản %d", v.BuildNumber))
		return
	}
	en, err := w.Enumerator()
	if err != nil {
		fail("Không mở được hệ thống âm thanh của Windows", err)
		return
	}
	defer en.Release()
	restore(en) // phòng khi lần trước tắt đột ngột
	defer restore(en)

	calibrated, gain, limit := false, 1., 0.
	for {
		dev, err := w.DefaultDevice(en)
		if err != nil {
			fail("Không thấy loa hay tai nghe nào, đang chờ bạn cắm vào", err)
			if !e.sleep(2 * time.Second) {
				return
			}
			continue
		}
		e.look(dev)
		if !calibrated {
			r, err := selfTest(en)
			log.Printf("tự kiểm tra: tỉ lệ %.6f (mức hạ %.6f), lỗi %v", r, duck, err)
			switch {
			case err != nil:
			case r > duck*.7 && r < duck*1.4:
				gain, limit = 1/r, r
			case r > .7 && r < 1.4:
				gain, limit = 1, 0
			default:
				err = fmt.Errorf("mức đo được %.5f", r)
			}
			if err != nil {
				dev.Release()
				fail("Máy này chưa xử lý toàn hệ thống được nên ứng dụng không can thiệp. Bạn vẫn mở file nhạc trong ứng dụng này được", err)
				return
			}
			calibrated = true
		}
		err = e.play(en, dev, gain, limit)
		dev.Release()
		if err == nil {
			return
		}
		if errors.Is(err, errStuck) {
			fail("Có một ứng dụng không cho giảm tiếng nên đã trả lại âm thanh gốc. Đóng ứng dụng đó rồi mở lại HinatechMusic", err)
			return
		}
		log.Print("mở lại luồng: ", err)
		if !e.sleep(300 * time.Millisecond) {
			return
		}
	}
}

var (
	errStuck  = errors.New("bị chặn liên tục")
	errDevice = errors.New("đã đổi thiết bị phát")
)

// play chạy tới khi thoát (nil) hoặc cần mở lại (lỗi).
func (e *engine) play(en, dev *w.Obj, gain, limit float64) error {
	out, err := w.OpenRender(dev)
	if err != nil {
		return err
	}
	defer out.Close()
	in, err := openCapture(uint32(os.Getpid()), true, out.Rate)
	if err != nil {
		return err
	}
	defer in.Close()
	devID, p := w.DeviceID(dev), pipe.New(out.Rate, gain, limit)
	log.Printf("phát ở %d Hz, đệm %d khung, thiết bị %s", out.Rate, out.Buf, devID)
	e.mu.Lock()
	e.rate, e.dirty = out.Rate, true
	e.mu.Unlock()

	stop, fails := make(chan struct{}), make(chan error, 2)
	var wg sync.WaitGroup
	worker := func(s *w.Stream, step func() error) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			w.Init()
			w.Realtime()
			err := s.Start()
			for err == nil {
				select {
				case <-stop:
					return
				default:
				}
				s.Wait(100 * time.Millisecond)
				err = step()
			}
			fails <- err
		}()
	}
	worker(in, func() error { return in.Read(p.Push) })
	worker(out, e.renderer(out, p))

	d := &ducker{held: map[string]*w.Session{}, tree: map[uint32]bool{}}
	defer func() { // tắt tiếng của mình trước, rồi mới trả tiếng gốc
		close(stop)
		wg.Wait()
		g, j, t, ms := p.Stats()
		log.Printf("thống kê: hụt %d, nhảy %d, chặn %d, đệm %.0f ms", g, j, t, ms)
		d.release()
		restore(en)
		e.status(func(s *status) { s.On, s.Apps = false, 0 })
	}()
	lastMuted, checked, cg := 0., time.Now(), ""
	for tick := 0; ; tick++ {
		apps := d.update(en)
		e.status(func(s *status) { *s = status{On: true, Apps: apps, Cg: cg} })
		if time.Since(checked) > 4*time.Second {
			m := p.Muted()
			if m-lastMuted > 3 {
				return errStuck
			}
			lastMuted, checked = m, time.Now()
		}
		if tick%20 == 0 { // mic Bluetooth đang mở thì loa Bluetooth chỉ còn tiếng cỡ cuộc gọi, bộ xử lý không cứu được: báo cho người nghe
			cu := cg
			if cg = ""; e.blue() {
				cg = w.MicBan(en)
			}
			if cg != cu {
				log.Printf("mic Bluetooth đang mở: %q", cg)
			}
		}
		if tick%7 == 0 {
			cur, err := w.DefaultDevice(en)
			if err != nil {
				return err
			}
			id := w.DeviceID(cur)
			if id == devID {
				e.look(cur)
			}
			cur.Release()
			if id != devID {
				return errDevice
			}
		}
		select {
		case <-e.quit:
			return nil
		case err := <-fails:
			return err
		case <-time.After(150 * time.Millisecond):
		}
	}
}

func (e *engine) renderer(out *w.Stream, p *pipe.Pipe) func() error {
	const N = 128
	proc, mix := dsp.New(float64(out.Rate)), hat.New(float64(out.Rate))
	var l, r, vao [N]float64
	pos := N
	goal := min(out.Buf, out.Rate/50+N) // giữ khoảng 20 ms chờ phát
	return func() error {
		pad, err := out.Padding()
		if err != nil {
			return err
		}
		n := goal - pad
		if n <= 0 {
			return nil
		}
		return out.Write(n, func(x []float32) {
			for i := 0; i < n; i++ {
				if pos == N {
					e.mu.Lock()
					if e.dirty {
						proc.Set(*e.params)
						mix.Set(e.mix)
						e.dirty = false
					}
					e.mu.Unlock()
					p.Pull(l[:], r[:])
					for j := range l {
						vao[j] = (l[j] + r[j]) / 2
					}
					mix.Process(l[:], r[:])
					proc.Process(l[:], r[:])
					e.mu.Lock()
					m := &proc.M
					e.meter = dsp.Meter{L: max(e.meter.L, m.L), R: max(e.meter.R, m.R), G: min(e.meter.G, m.G)}
					*m = dsp.Meter{G: 1}
					e.auto, e.mixDo = proc.AutoGain, mix.Do
					for j := range l {
						e.spec[e.specI] = (l[j] + r[j]) / 2
						e.vao[e.specI] = vao[j]
						e.specI = (e.specI + 1) % specN
					}
					e.mu.Unlock()
					pos = 0
				}
				x[2*i], x[2*i+1] = float32(l[pos]), float32(r[pos])
				pos++
			}
			e.mu.Lock()
			b := e.nhanh
			e.mu.Unlock()
			if b != nil {
				b.them(x[:2*n], out.Rate)
			}
		})
	}
}

/* ---- hạ và trả tiếng gốc ---- */

type ducker struct {
	held map[string]*w.Session // phải giữ tham chiếu để trả mức cũ cả khi ứng dụng vừa đóng
	tree map[uint32]bool
}

func (d *ducker) update(en *w.Obj) (apps int) {
	list, err := w.Sessions(en)
	if err != nil {
		return 0
	}
	fresh := false
	for _, s := range list {
		if _, ok := d.tree[s.Pid]; !ok {
			fresh = true
		}
	}
	if fresh {
		d.tree = map[uint32]bool{}
		parents := processes()
		for _, s := range list {
			d.tree[s.Pid] = mine(s.Pid, parents)
		}
	}
	seen := map[uint32]bool{}
	for _, s := range list {
		if d.tree[s.Pid] { // giao diện và chính mình
			if s.Near(duck) {
				s.SetGains(1)
			}
			s.Close()
			continue
		}
		if s.Expired() {
			s.Close()
			continue
		}
		if !s.Near(duck) {
			if err := s.SetGains(duck); err != nil {
				log.Printf("không hạ được tiếng của tiến trình %d: %v", s.Pid, err)
			}
		}
		if s.Active() && s.Pid != 0 && !seen[s.Pid] {
			seen[s.Pid] = true
			apps++
		}
		if d.held[s.ID] != nil {
			s.Close()
		} else {
			d.held[s.ID] = s
		}
	}
	for id, s := range d.held {
		if s.Expired() {
			s.SetGains(1)
			s.Close()
			delete(d.held, id)
		}
	}
	return
}

func (d *ducker) release() {
	for id, s := range d.held {
		s.SetGains(1)
		s.Close()
		delete(d.held, id)
	}
}

// restore trả mức cho mọi phiên còn ở đúng mức hạ của HinatechMusic. Không cần nhớ gì từ lần chạy trước.
func restore(en *w.Obj) {
	list, err := w.Sessions(en)
	if err != nil {
		return
	}
	for _, s := range list {
		if s.Near(duck) {
			s.SetGains(1)
		}
		s.Close()
	}
}

func processes() map[uint32]uint32 {
	m := map[uint32]uint32{}
	h, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return m
	}
	defer windows.CloseHandle(h)
	pe := windows.ProcessEntry32{Size: uint32(unsafe.Sizeof(windows.ProcessEntry32{}))}
	for err = windows.Process32First(h, &pe); err == nil; err = windows.Process32Next(h, &pe) {
		m[pe.ProcessID] = pe.ParentProcessID
	}
	return m
}
func mine(pid uint32, parent map[uint32]uint32) bool {
	me := uint32(os.Getpid())
	for i := 0; i < 32 && pid != 0; i++ {
		if pid == me {
			return true
		}
		pid = parent[pid]
	}
	return false
}

/* ---- tự kiểm tra ---- */

func self(args ...string) *exec.Cmd {
	exe, _ := os.Executable()
	c := exec.Command(exe, args...)
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return c
}

// calibrate cho một tiến trình con phát tiếng rất nhỏ, hạ nó xuống rồi đo xem bắt được bao nhiêu.
func calibrate(en *w.Obj) (float64, error) {
	c := self("--tone")
	if err := c.Start(); err != nil {
		return 0, err
	}
	defer func() { c.Process.Kill(); c.Wait() }()
	var s *w.Session
	for t := time.Now(); s == nil && time.Since(t) < 4*time.Second; time.Sleep(50 * time.Millisecond) {
		list, err := w.Sessions(en)
		if err != nil {
			return 0, err
		}
		for _, x := range list {
			if s == nil && int(x.Pid) == c.Process.Pid {
				s = x
			} else {
				x.Close()
			}
		}
	}
	if s == nil {
		return 0, errors.New("không thấy phiên âm thanh thử")
	}
	defer s.Close()
	defer s.SetGains(1)
	if err := s.SetGains(duck); err != nil {
		return 0, err
	}
	if !s.Near(duck) {
		return 0, errors.New("Windows không giữ mức đã hạ")
	}
	const rate = 48000
	in, err := openCapture(uint32(c.Process.Pid), false, rate)
	if err != nil {
		return 0, err
	}
	defer in.Close()
	if err := in.Start(); err != nil {
		return 0, err
	}
	n, skip, want := 0, rate*3/10, rate*4/10
	var re, im float64
	for t := time.Now(); n < skip+want && time.Since(t) < 3*time.Second; {
		in.Wait(100 * time.Millisecond)
		err := in.Read(func(x []float32, k int) {
			for i := 0; i < k; i++ {
				if n >= skip && n < skip+want && x != nil {
					sn, cs := math.Sincos(2 * math.Pi * toneFreq * float64(n) / rate)
					re += float64(x[2*i]) * cs
					im += float64(x[2*i]) * sn
				}
				n++
			}
		})
		if err != nil {
			return 0, err
		}
	}
	if n < skip+want {
		return 0, fmt.Errorf("chỉ bắt được %d khung", n)
	}
	return 2 * math.Hypot(re, im) / float64(want) / toneAmp, nil
}

// tone là tiến trình con dùng cho calibrate.
func tone() {
	w.Init()
	en, err := w.Enumerator()
	if err != nil {
		os.Exit(1)
	}
	dev, err := w.DefaultDevice(en)
	if err != nil {
		os.Exit(1)
	}
	s, err := w.OpenRender(dev)
	if err != nil || s.Start() != nil {
		os.Exit(1)
	}
	i := 0
	for t := time.Now(); time.Since(t) < 10*time.Second; {
		s.Wait(100 * time.Millisecond)
		pad, err := s.Padding()
		if err != nil {
			os.Exit(1)
		}
		if n := s.Buf - pad; n > 0 {
			s.Write(n, func(x []float32) {
				for k := 0; k < n; k++ {
					v := float32(toneAmp * math.Sin(2*math.Pi*toneFreq*float64(i)/float64(s.Rate)))
					x[2*k], x[2*k+1] = v, v
					i++
				}
			})
		}
	}
}

// bringBack trả lại âm lượng sau khi bộ xử lý dừng, kể cả khi nó bị sập.
func bringBack() {
	w.Init()
	en, err := w.Enumerator()
	if err != nil {
		return
	}
	for i := 0; i < 5; i++ {
		restore(en)
		time.Sleep(300 * time.Millisecond)
	}
}

/* ---- phổ cho màn hình ---- */

func (e *engine) snapshot() (st status, m dsp.Meter, auto [5]float64, mix hat.Do, bands, vao []int) {
	x, y := make([]complex128, specN), make([]complex128, specN)
	e.mu.Lock()
	st, m, auto, mix, e.meter = e.st, e.meter, e.auto, e.mixDo, dsp.Meter{G: 1}
	rate := float64(e.rate)
	for i := range x {
		z := 2 * math.Pi * float64(i) / specN
		cua, j := .42-.5*math.Cos(z)+.08*math.Cos(2*z), (e.specI+i)%specN
		x[i], y[i] = complex(e.spec[j]*cua, 0), complex(e.vao[j]*cua, 0)
	}
	e.mu.Unlock()
	dsp.FFT(x)
	dsp.FFT(y)
	s, hz := 1e-12, rate/specN // độ to thật của nhạc ở dải 150–8000 Hz, để karaoke cân giọng theo
	for i := int(math.Ceil(150 / hz)); float64(i)*hz <= 8000 && i < specN/2; i++ {
		a := cmplx.Abs(x[i]) / specN
		s += a * a
	}
	m.N = math.Round(100*math.Log10(s*2/.3046)) / 10
	e.mu.Lock()
	e.muc, e.mucLuc = m.N, time.Now()
	e.mu.Unlock()
	for i := range e.smooth {
		e.smooth[i] = e.smooth[i]*.7 + cmplx.Abs(x[i])/specN*.3
	}
	bands = make([]int, bandsN)
	at := func(f float64) float64 { return 20 * math.Pow(1000, f/bandsN) / rate * specN }
	for i := range bands {
		a, b, v := at(float64(i)), at(float64(i+1)), 0.
		if b-a < 2 {
			c := (a + b) / 2
			j := int(c)
			v = e.smooth[j] + (e.smooth[j+1]-e.smooth[j])*(c-float64(j))
		} else {
			for j := int(a); float64(j) <= b && j < len(e.smooth); j++ {
				v = max(v, e.smooth[j])
			}
		}
		bands[i] = int(20 * math.Log10(v+1e-10))
	}
	return st, m, auto, mix, bands, dsp.PhoTB(y, rate, bandsN)
}
