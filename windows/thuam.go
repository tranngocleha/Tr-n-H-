//go:build windows

package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"golang.org/x/sys/windows"

	"loaxin/ghi"
	"loaxin/loa"
	w "loaxin/wasapi"
)

/*
Thu âm: bắt đúng tiếng đang ra loa (nhạc đã xử lý, và giọng nếu đang bật mic trong ứng dụng) rồi lưu file WAV vào thư mục Nhạc.
"Cả giọng hát" thu thêm mic của máy, dành cho người hát bằng mic có loa riêng; dừng thu thì ghép giọng vào nhạc (xem gói ghi).
Mọi thứ nằm trên máy, không gửi đi đâu.
*/

const (
	ghiRate = 48000
	ghiMax  = 3 * 3600 // giây
)

// ghiTT là trạng thái gửi cho giao diện.
type ghiTT struct {
	Dang  bool    `json:"dang"`           // đang thu
	Ghep  float64 `json:"ghep"`           // đang ghép giọng: 0..1, -1 = không
	Giay  float64 `json:"giay"`           // đã thu bao lâu
	Nhac  float64 `json:"nhac"`           // mức nhạc và mức giọng vừa qua, 0..1
	Giong float64 `json:"giong"`          // -1 = không thu giọng
	Mic   string  `json:"mic,omitempty"`  // tên mic đang dùng
	File  string  `json:"file,omitempty"` // bản thu vừa xong
	Lan   int     `json:"lan"`            // tăng mỗi lần có file mới
	Hat   bool    `json:"hat"`            // bản thu có giọng, chỉnh lại được
	Khop  bool    `json:"khop"`           // đã khớp được nhịp giọng với nhạc
	Them  float64 `json:"them"`           // giọng to thêm (dB)
	Lui   float64 `json:"lui"`            // giọng muộn thêm (giây)
	Loi   string  `json:"loi,omitempty"`
	Nhan  string  `json:"nhan,omitempty"` // lời nhắn không phải lỗi
}

type ghiAm struct {
	mu   sync.Mutex
	tt   ghiTT
	thuc sync.WaitGroup // việc thu hoặc ghép đang chạy
	dung chan struct{}

	eng         *engine
	tam, path   string // thư mục tạm, file kết quả
	nhac, giong *ghi.Tho
	muc         ghi.Muc
}

func newGhi(dir string, eng *engine) *ghiAm {
	g := &ghiAm{eng: eng, tam: filepath.Join(dir, "thu-tam"), tt: ghiTT{Ghep: -1, Giong: -1}}
	os.RemoveAll(g.tam) // file tạm của lần chạy trước
	return g
}

func (g *ghiAm) state() ghiTT {
	g.mu.Lock()
	defer g.mu.Unlock()
	t := g.tt
	g.tt.Nhac *= .6
	if g.tt.Giong > 0 {
		g.tt.Giong *= .6
	}
	return t
}
func (g *ghiAm) sua(f func(t *ghiTT)) { g.mu.Lock(); f(&g.tt); g.mu.Unlock() }

// thuMuc là thư mục lưu bản thu: Nhạc\HinatechMusic.
func (g *ghiAm) thuMuc() (string, error) {
	p, err := windows.KnownFolderPath(windows.FOLDERID_Music, 0)
	if err != nil {
		if p, err = os.UserHomeDir(); err != nil {
			return "", err
		}
	}
	p = filepath.Join(p, "HinatechMusic")
	return p, os.MkdirAll(p, 0o755)
}

func tenFile(bai string) string {
	bai = strings.Map(func(r rune) rune {
		if r < 32 || strings.ContainsRune(`<>:"/\|?*`, r) {
			return ' '
		}
		return r
	}, bai)
	r := []rune(strings.Join(strings.Fields(bai), " "))
	if len(r) > 60 {
		r = r[:60]
	}
	ten := "Thu âm"
	if s := strings.Trim(string(r), " ."); s != "" {
		ten += " - " + s
	}
	return ten + " - " + time.Now().Format("02-01-2006 15h04m05") + ".wav"
}

func (g *ghiAm) handle(rw http.ResponseWriter, r *http.Request) {
	var in struct {
		Viec, Ten string
		Giong     bool
		Them, Lui float64
	}
	b, _ := io.ReadAll(io.LimitReader(r.Body, 4096))
	if json.Unmarshal(b, &in) != nil {
		http.Error(rw, "sai dữ liệu", 400)
		return
	}
	switch in.Viec {
	case "thu":
		g.batDau(in.Ten, in.Giong)
	case "dung":
		g.ngung()
	case "chinh":
		g.chinh(max(-15, min(15, in.Them)), max(-.6, min(.6, in.Lui)))
	case "moi": // bỏ bản vừa xong khỏi màn hình, file vẫn còn trong thư mục
		g.sua(func(t *ghiTT) {
			if !t.Dang && t.Ghep < 0 {
				t.File, t.Hat, t.Loi, t.Nhan = "", false, "", ""
			}
		})
	case "mo":
		g.mo()
	default:
		http.Error(rw, "lệnh lạ", 400)
	}
}

// nghe trả bản thu cho giao diện phát lại.
func (g *ghiAm) nghe(rw http.ResponseWriter, r *http.Request) {
	g.mu.Lock()
	p, ok := g.path, g.tt.File != ""
	g.mu.Unlock()
	if !ok {
		http.NotFound(rw, r)
		return
	}
	f, err := os.Open(p)
	if err != nil {
		http.NotFound(rw, r)
		return
	}
	defer f.Close()
	rw.Header().Set("Content-Type", "audio/wav")
	rw.Header().Set("Cache-Control", "no-store")
	http.ServeContent(rw, r, "", time.Time{}, f)
}

func (g *ghiAm) mo() {
	dir, err := g.thuMuc()
	g.mu.Lock()
	p, co := g.path, g.tt.File != ""
	g.mu.Unlock()
	c := exec.Command("explorer.exe")
	c.SysProcAttr = &syscall.SysProcAttr{CmdLine: `explorer.exe "` + dir + `"`}
	if _, e := os.Stat(p); co && e == nil {
		c.SysProcAttr.CmdLine = `explorer.exe /select,"` + p + `"`
	}
	if err == nil {
		err = c.Start()
	}
	if err != nil {
		log.Print("không mở được thư mục bản thu: ", err)
		return
	}
	go c.Wait()
}

func (g *ghiAm) batDau(bai string, hat bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.tt.Dang || g.tt.Ghep >= 0 {
		return
	}
	g.boTam()
	g.tt = ghiTT{Ghep: -1, Giong: -1, Lan: g.tt.Lan}
	dir, err := g.thuMuc()
	if err != nil {
		g.tt.Loi = "Không tạo được thư mục lưu bản thu: " + err.Error()
		return
	}
	g.path = filepath.Join(dir, tenFile(bai))
	dung := make(chan struct{})
	g.tt.Dang, g.dung = true, dung
	g.thuc.Add(1)
	go func() {
		defer g.thuc.Done()
		if err := g.thu(hat, dung); err != nil {
			log.Print("thu âm: ", err)
			g.sua(func(t *ghiTT) {
				t.Loi = "Không thu được: " + err.Error()
				if errors.Is(err, windows.ERROR_DISK_FULL) || errors.Is(err, windows.ERROR_HANDLE_DISK_FULL) {
					t.Loi = "Ổ đĩa đã đầy nên phải dừng thu. Hãy xóa bớt file rồi thu lại."
				}
			})
		}
		g.sua(func(t *ghiTT) { t.Dang, t.Ghep = false, -1 })
	}()
}

func (g *ghiAm) ngung() {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.tt.Dang && g.dung != nil {
		close(g.dung)
		g.dung = nil
	}
}

// boTam xóa file tạm của bản thu trước; gọi khi đang giữ khóa và không còn việc nào chạy.
func (g *ghiAm) boTam() {
	for _, t := range []*ghi.Tho{g.nhac, g.giong} {
		if t != nil {
			t.Dong()
		}
	}
	g.nhac, g.giong = nil, nil
	os.RemoveAll(g.tam)
}

// dong lưu nốt bản đang thu khi thoát ứng dụng.
func (g *ghiAm) dong() {
	g.ngung()
	g.thuc.Wait()
	g.mu.Lock()
	g.boTam()
	g.mu.Unlock()
}

// nguon là một luồng tiếng thu được: loa, mic, hoặc nhánh lấy từ bộ xử lý.
type nguon interface {
	Start() error
	Wait(time.Duration)
	Read(func(x []float32, n int)) error
	Close()
}

// nhanh là nhánh lấy thẳng từ bộ xử lý, đổi về 48 kHz.
type nhanh struct {
	e    *engine
	mu   sync.Mutex
	dem  []float32
	rate float64
	moi  chan struct{}
	cuoi [6]float32 // ba khung cuối của lần trước, để nội suy liền mạch
	o    float64
}

func (e *engine) moNhanh() *nhanh { return &nhanh{e: e, rate: ghiRate, moi: make(chan struct{}, 1)} }

func (t *nhanh) dat(b *nhanh) { t.e.mu.Lock(); t.e.nhanh = b; t.e.mu.Unlock() }
func (t *nhanh) Start() error { t.dat(t); return nil }
func (t *nhanh) Close()       { t.dat(nil) }
func (t *nhanh) Wait(d time.Duration) {
	select {
	case <-t.moi:
	case <-time.After(d):
	}
}

// them nhận tiếng vừa xử lý xong; gọi từ luồng phát nên phải thật nhanh.
func (t *nhanh) them(x []float32, rate int) {
	t.mu.Lock()
	t.rate = float64(rate)
	if len(t.dem) < 20*rate {
		t.dem = append(t.dem, x...)
	}
	t.mu.Unlock()
	select {
	case t.moi <- struct{}{}:
	default:
	}
}

func (t *nhanh) Read(got func(x []float32, n int)) error {
	t.mu.Lock()
	x, buoc := t.dem, t.rate/ghiRate
	t.dem = nil
	t.mu.Unlock()
	if len(x) == 0 {
		return nil
	}
	if buoc == 1 {
		got(x, len(x)/2)
		return nil
	}
	x = append(t.cuoi[:len(t.cuoi):len(t.cuoi)], x...)
	n, ra := len(x)/2, make([]float32, 0, int(float64(len(x))/buoc)+2)
	for ; int(t.o)+3 < n; t.o += buoc {
		i := int(t.o)
		f := float32(t.o - float64(i))
		for c := range 2 {
			a, b, d, e := x[2*i+c], x[2*i+2+c], x[2*i+4+c], x[2*i+6+c]
			ra = append(ra, b+.5*f*(d-a+f*(2*a-5*b+4*d-e+f*(3*(b-d)+e-a))))
		}
	}
	t.o -= float64(n - 3)
	copy(t.cuoi[:], x[2*(n-3):])
	got(ra, len(ra)/2)
	return nil
}

// luong chạy một nguồn tiếng tới khi dừng: mo mở luồng, got nhận từng mẩu. Nguồn mất (đổi loa, rút mic) thì mở lại,
// chỗ trống được lấp im lặng theo đồng hồ để nhạc và giọng vẫn cùng nhịp.
func luong(dung <-chan struct{}, t0 time.Time, mo func() (nguon, func() bool, error), got func(x []float32, n int) error) error {
	var so int64
	var hong, lan error
	lap := func(toi int64) {
		for so < toi && hong == nil {
			n := min(toi-so, ghiRate/10)
			hong = got(nil, int(n))
			so += n
		}
	}
	for lanMo := 0; ; lanMo++ {
		s, doi, err := mo()
		if err == nil {
			err = s.Start()
			for xem := time.Now(); err == nil && hong == nil; {
				select {
				case <-dung:
					s.Close()
					return nil
				default:
				}
				s.Wait(100 * time.Millisecond)
				err = s.Read(func(x []float32, n int) {
					if hong == nil {
						hong = got(x, n)
						so += int64(n)
					}
				})
				if can := int64(time.Since(t0).Seconds() * ghiRate); so < can-ghiRate*6/10 { // không có gói nào: không ứng dụng nào đang phát
					lap(can - ghiRate/5)
				}
				if time.Since(xem) > time.Second {
					xem = time.Now()
					if doi != nil && doi() {
						break
					}
				}
			}
			s.Close()
		}
		if hong != nil {
			return hong
		}
		if err != nil {
			if lanMo == 0 {
				return err
			}
			lan = err
			log.Print("thu âm, mở lại: ", lan)
		}
		select {
		case <-dung:
			return nil
		case <-time.After(300 * time.Millisecond):
		}
	}
}

func dinh(x []float32) float64 {
	m := 0.
	for _, v := range x {
		m = max(m, math.Abs(float64(v)))
	}
	return min(1, m)
}

func (g *ghiAm) thu(hat bool, dung chan struct{}) error {
	w.Init()
	en, err := w.Enumerator()
	if err != nil {
		return err
	}
	defer en.Release()

	var mic *w.Obj
	if hat {
		ds, in := w.Mics(en)
		k := loa.ChonMic(in)
		for i, d := range ds {
			if i != k {
				d.Release()
			}
		}
		if k >= 0 {
			mic = ds[k]
			defer mic.Release()
			g.sua(func(t *ghiTT) { t.Mic = in[k].Name })
		} else {
			hat = false
			g.sua(func(t *ghiTT) {
				t.Nhan = "Không thấy mic nào của máy (mic Bluetooth không dùng được vì nó làm nhạc kém đi), nên chỉ thu nhạc."
			})
		}
	}

	var ra *ghi.Wav
	if hat {
		if err := os.MkdirAll(g.tam, 0o755); err != nil {
			return err
		}
		n, err := ghi.TaoTho(filepath.Join(g.tam, "nhac"), 2)
		if err != nil {
			return err
		}
		v, err := ghi.TaoTho(filepath.Join(g.tam, "giong"), 1)
		if err != nil {
			n.Dong()
			return err
		}
		g.mu.Lock()
		g.nhac, g.giong = n, v
		g.mu.Unlock()
	} else if ra, err = ghi.TaoWav(g.path, ghiRate); err != nil {
		return err
	}

	t0, im := time.Now(), make([]float32, ghiRate/5*2)
	thoi := make(chan struct{}) // dừng cả hai luồng khi người dùng bấm dừng, hoặc luồng nhạc hỏng
	xong := make(chan error, 2)
	var mong sync.WaitGroup
	if hat {
		mong.Add(1)
		mono := make([]float32, 0, ghiRate/5)
		go func() {
			defer mong.Done()
			w.Init()
			err := luong(thoi, t0, func() (nguon, func() bool, error) { s, err := moMic(mic, ghiRate); return s, nil, err }, func(x []float32, n int) error {
				if x == nil {
					x = im
					for n*2 > len(x) {
						if err := g.giong.Ghi(im[:len(im)/2]); err != nil {
							return err
						}
						n -= len(im) / 2
					}
					return g.giong.Ghi(im[:n])
				}
				mono = mono[:0]
				for i := 0; i < n; i++ {
					mono = append(mono, (x[2*i]+x[2*i+1])/2)
				}
				m := dinh(mono)
				g.sua(func(t *ghiTT) { t.Giong = max(t.Giong, m, 0) })
				return g.giong.Ghi(mono)
			})
			if err != nil {
				log.Print("mic để thu: ", err)
				g.sua(func(t *ghiTT) {
					t.Giong, t.Nhan = -1, "Windows không cho mở mic nên bản này chỉ có nhạc. Vào Cài đặt, Quyền riêng tư, Micrô, rồi bật cho ứng dụng trên máy tính."
				})
			}
		}()
	}
	go func() {
		w.Init()
		ghiNhac := func(x []float32) error {
			if ra != nil {
				return ra.Ghi(x)
			}
			return g.nhac.Ghi(x)
		}
		xong <- luong(thoi, t0, func() (nguon, func() bool, error) {
			d, err := w.DefaultDevice(en)
			if err != nil {
				return nil, nil, err
			}
			defer d.Release()
			id := w.DeviceID(d)
			var s nguon
			if l, e := moNhac(d, ghiRate); e == nil {
				s = l
			} else { // trình điều khiển không cho bắt tiếng ra loa: lấy thẳng nhạc từ bộ xử lý
				log.Print("không bắt được tiếng ra loa, thu từ bộ xử lý: ", e)
				s, err = g.eng.moNhanh(), nil
			}
			return s, func() bool { // đổi sang loa khác thì thu theo loa mới
				d, err := w.DefaultDevice(en)
				if err != nil {
					return true
				}
				defer d.Release()
				return w.DeviceID(d) != id
			}, err
		}, func(x []float32, n int) error {
			m := 0.
			if x == nil {
				for n*2 > len(im) {
					if err := ghiNhac(im); err != nil {
						return err
					}
					n -= len(im) / 2
				}
				x = im[:2*n]
			} else {
				m = dinh(x)
			}
			giay := time.Since(t0).Seconds()
			if giay > ghiMax {
				g.ngung()
				g.sua(func(t *ghiTT) {
					t.Nhan = "Một bản thu dài tối đa 3 giờ nên đã tự dừng và lưu lại."
				})
			}
			g.sua(func(t *ghiTT) { t.Nhac, t.Giay = max(t.Nhac, m), giay })
			return ghiNhac(x)
		})
	}()

	var loi error
	select {
	case <-dung:
		close(thoi)
		loi = <-xong
	case loi = <-xong:
		close(thoi)
	}
	mong.Wait()

	if ra != nil {
		err := ra.Dong()
		if loi != nil && ra.N() == 0 {
			os.Remove(g.path)
			return loi
		}
		g.coFile(false)
		return errors.Join(loi, err)
	}
	if loi != nil && g.nhac.N == 0 {
		return loi
	}
	return errors.Join(loi, g.ghep())
}

func (g *ghiAm) coFile(hat bool) {
	g.sua(func(t *ghiTT) { t.Dang, t.Ghep, t.File, t.Hat, t.Lan = false, -1, filepath.Base(g.path), hat, t.Lan+1 })
}

// ghep khớp nhịp, lọc nhạc lọt vào mic rồi trộn giọng vào nhạc.
func (g *ghiAm) ghep() error {
	g.sua(func(t *ghiTT) { t.Dang, t.Ghep = false, 0 })
	t0 := time.Now()
	k := ghi.TimKhop(g.nhac, g.giong, ghiRate)
	sach, err := ghi.TaoTho(filepath.Join(g.tam, "sach"), 1)
	if err != nil {
		return err
	}
	g.muc, err = ghi.Loc(g.nhac, g.giong, sach, ghiRate, k, func(x float64) { g.sua(func(t *ghiTT) { t.Ghep = x * .9 }) })
	if err != nil {
		sach.Dong()
		return err
	}
	g.mu.Lock()
	g.giong.Dong()
	g.giong, g.tt.Khop = sach, k.Chac
	g.mu.Unlock()
	log.Printf("ghép giọng: %+v, mức %+v, %.0f s nhạc, mất %.1f s", k, g.muc, float64(g.nhac.N)/ghiRate, time.Since(t0).Seconds())
	if g.muc.Giong < -85 {
		g.sua(func(t *ghiTT) {
			t.Nhan = "Mic của máy không nghe thấy gì nên bản này chỉ có nhạc. Kiểm tra mic có bị tắt trong Windows không."
		})
	}
	if err := ghi.Tron(g.nhac, g.giong, g.path, ghiRate, g.muc, 0, 0); err != nil {
		return err
	}
	g.coFile(true)
	return nil
}

// chinh trộn lại bản vừa thu với giọng to/nhỏ hơn hoặc sớm/muộn hơn.
func (g *ghiAm) chinh(them, lui float64) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.tt.Dang || g.tt.Ghep >= 0 || !g.tt.Hat || g.giong == nil {
		return
	}
	g.tt.Ghep, g.tt.Them, g.tt.Lui = .5, them, lui
	g.thuc.Add(1)
	go func() {
		defer g.thuc.Done()
		if err := ghi.Tron(g.nhac, g.giong, g.path, ghiRate, g.muc, them, lui); err != nil {
			log.Print("trộn lại: ", err)
			g.sua(func(t *ghiTT) { t.Ghep, t.Loi = -1, fmt.Sprintf("Không lưu được bản chỉnh: %v", err) })
			return
		}
		g.coFile(true)
	}()
}
