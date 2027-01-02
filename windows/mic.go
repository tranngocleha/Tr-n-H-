//go:build windows

package main

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"math"
	"net/http"
	"sync"
	"time"

	"loaxin/dsp"
	"loaxin/loa"
	"loaxin/pipe"
	w "loaxin/wasapi"
)

/*
Hát karaoke bằng mic cắm vào máy. Mic đi thẳng: lấy từ Windows ở chế độ thô → xử lý → luồng phát riêng có độ trễ thấp nhất mà
thiết bị cho phép. Nhạc không đi qua đường này nên mở hay tắt mic không đụng gì tới nhạc.
*/
type micTT struct {
	Mo  bool       `json:"mo"`
	Ten string     `json:"ten"`
	Tre float64    `json:"tre"` // ước lượng từ lúc hát tới lúc ra loa, ms
	Hut int        `json:"hut"`
	Loi string     `json:"loi,omitempty"` // mic vừa bị ngắt: lý do
	M   *dsp.MicDo `json:"m,omitempty"`
}

type micMay struct {
	e     *engine
	lenh  sync.Mutex // mỗi lúc chỉ làm một lệnh
	mu    sync.Mutex
	tt    micTT
	m     *dsp.Mic
	p     dsp.MicP
	moi   bool
	mn    float64 // độ to của nhạc do trang tự phát
	mnLuc time.Time
	dung  chan struct{}
	xong  chan struct{}
}

var (
	micNhanh = w.MicNhanh
	loaNhanh = w.LoaNhanh
)

type micCai struct {
	ID  string `json:"id"`
	Ten string `json:"ten"`
}

func (k *micMay) state() *micTT {
	k.mu.Lock()
	defer k.mu.Unlock()
	if !k.tt.Mo && k.tt.Loi == "" {
		return nil
	}
	t := k.tt
	if k.m != nil {
		d := k.m.Do()
		t.M = &d
	}
	return &t
}

func (k *micMay) handle(rw http.ResponseWriter, r *http.Request) {
	var in struct {
		Viec, ID string
		Dem      int
		P        *dsp.MicP
		Mn       *float64
	}
	b, err := io.ReadAll(io.LimitReader(r.Body, 1<<14))
	if err != nil || json.Unmarshal(b, &in) != nil {
		http.Error(rw, "sai dữ liệu", 400)
		return
	}
	var ra any = struct{}{}
	switch in.Viec {
	case "ds":
		c := make(chan []micCai)
		go func() { c <- dsMic() }()
		ra = <-c
	case "mo":
		k.lenh.Lock()
		err := k.batDau(in.ID, in.Dem, in.P)
		k.lenh.Unlock()
		if err != nil {
			log.Print("mic: ", err)
			ma := "khac"
			var h w.HR
			if errors.As(err, &h) {
				switch uint32(h) {
				case 0x80070005:
					ma = "quyen"
				case 0x8889000A:
					ma = "ban"
				}
			}
			if errors.Is(err, errHetMic) {
				ma = "khong"
			}
			ra = map[string]string{"loi": err.Error(), "ma": ma}
		}
	case "tat":
		k.lenh.Lock()
		k.ngung()
		k.lenh.Unlock()
	case "chinh":
		k.mu.Lock()
		if in.P != nil {
			in.P.Sua()
			k.p, k.moi = *in.P, true
		}
		if in.Mn != nil {
			k.mn, k.mnLuc = *in.Mn, time.Now()
		}
		k.mu.Unlock()
	}
	rw.Header().Set("Content-Type", "application/json")
	json.NewEncoder(rw).Encode(ra)
}

var errHetMic = errors.New("không thấy mic nào")

func dsMic() []micCai {
	w.Init()
	en, err := w.Enumerator()
	if err != nil {
		return nil
	}
	defer en.Release()
	ds, in := w.Mics(en)
	o := make([]micCai, 0, len(in))
	for i, d := range ds {
		o = append(o, micCai{in[i].ID, in[i].Name})
		d.Release()
	}
	return o
}

func (k *micMay) ngung() {
	if k.dung == nil {
		return
	}
	close(k.dung)
	select {
	case <-k.xong:
	case <-time.After(3 * time.Second):
	}
	k.dung = nil
	k.mu.Lock()
	k.tt, k.m = micTT{}, nil
	k.mu.Unlock()
}

func (k *micMay) batDau(id string, dem int, p *dsp.MicP) error {
	k.ngung()
	k.mu.Lock()
	if p != nil {
		p.Sua()
		k.p, k.moi = *p, true
	}
	k.tt = micTT{}
	k.mu.Unlock()
	k.dung, k.xong = make(chan struct{}), make(chan struct{})
	mo := make(chan error, 1)
	go k.chay(id, dem, k.dung, k.xong, mo)
	select {
	case err := <-mo:
		if err != nil {
			k.dung = nil
		}
		return err
	case <-time.After(8 * time.Second):
		k.ngung()
		return errors.New("mic không trả lời")
	}
}

// chay giữ mic mở cho tới khi dừng: đổi loa thì mở lại trên loa mới, rút mic thì báo rồi thôi.
func (k *micMay) chay(id string, dem int, dung, xong chan struct{}, mo chan error) {
	defer close(xong)
	w.Init()
	w.Realtime()
	en, err := w.Enumerator()
	if err != nil {
		mo <- err
		return
	}
	defer en.Release()
	dau, hong := true, 0
	for {
		t0 := time.Now()
		err := k.hat(en, id, dem, dung, func() {
			if dau {
				dau = false
				mo <- nil
			}
		})
		select {
		case <-dung:
			return
		default:
		}
		if dau {
			mo <- err
			return
		}
		log.Print("mic, mở lại: ", err)
		if hong++; time.Since(t0) > 5*time.Second {
			hong = 0
		}
		if hong > 4 || errors.Is(err, errHetMic) {
			k.mu.Lock()
			k.tt, k.m = micTT{Loi: err.Error()}, nil
			k.mu.Unlock()
			return
		}
		select {
		case <-dung:
			return
		case <-time.After(250 * time.Millisecond):
		}
	}
}

func timMic(en *w.Obj, id string) (*w.Obj, string, error) {
	ds, in := w.Mics(en)
	j := -1
	for i := range in {
		if in[i].ID == id {
			j = i
		}
	}
	if j < 0 && id == "" {
		if j = loa.ChonMic(in); j < 0 && len(in) > 0 {
			j = 0
		}
	}
	for i, d := range ds {
		if i != j {
			d.Release()
		}
	}
	if j < 0 {
		return nil, "", errHetMic
	}
	return ds[j], in[j].Name, nil
}

func (k *micMay) hat(en *w.Obj, id string, dem int, dung chan struct{}, duoc func()) error {
	d, ten, err := timMic(en, id)
	if err != nil {
		return err
	}
	defer d.Release()
	in, err := micNhanh(d)
	if err != nil {
		return err
	}
	defer in.Close()
	dev, err := w.DefaultDevice(en)
	if err != nil {
		return err
	}
	devID := w.DeviceID(dev)
	out, err := loaNhanh(dev)
	dev.Release()
	if err != nil {
		return err
	}
	defer out.Close()

	m := dsp.NewMic(float64(out.Rate))
	m.Diu()
	k.mu.Lock()
	k.m, k.moi = m, true
	k.tt = micTT{Mo: true, Ten: ten}
	k.mu.Unlock()
	so := 0
	g := pipe.NewGiong(in.Rate, out.Rate, []float64{.003, .008, .02}[max(0, min(2, dem))], func(v, l, r []float64) {
		k.mu.Lock() // màn hình chỉ giữ khóa vài phần triệu giây, 20 lần mỗi giây
		if k.moi {
			m.Set(k.p)
			k.moi = false
		}
		if so%24 == 0 {
			m.Nhac(k.nhac())
		}
		so++
		m.Block(v, l, r)
		k.mu.Unlock()
	})
	log.Printf("mic %q: %d Hz, %d kênh, chu kỳ %d; loa %d Hz, chu kỳ %d, đệm %d", ten, in.Rate, in.Ch, in.Ky, out.Rate, out.Ky, out.Buf)
	mono := make([]float32, 0, 4096)
	if err := in.Start(); err != nil {
		return err
	}
	phat, xem, co := false, time.Now(), time.Now()
	defer func() {
		log.Printf("mic đóng: hụt %d, giữ %.1f ms, chờ %.1f ms", g.Hut, g.Le()/float64(out.Rate)*1000, g.Cho/float64(out.Rate)*1000)
	}()
	for {
		select {
		case <-dung:
			return nil
		default:
		}
		w.Cho(100*time.Millisecond, in, out)
		dang := 0
		if phat {
			if dang, err = out.Padding(); err != nil {
				return err
			}
		}
		mono = mono[:0]
		err := in.Read(func(x []float32, n int) {
			if x == nil {
				mono = append(mono, make([]float32, n)...)
				return
			}
			for i := 0; i < n; i++ {
				s := float32(0)
				for _, v := range x[i*in.Ch : (i+1)*in.Ch] {
					s += v
				}
				mono = append(mono, s/float32(in.Ch))
			}
		})
		if err != nil {
			return err
		}
		if len(mono) > 0 {
			co = time.Now()
			g.Vao(mono, dang)
		} else if time.Since(co) > 2*time.Second {
			return errors.New("mic ngừng gửi tiếng")
		}
		if n := min(g.Con(), out.Buf-dang); n > 0 {
			if err := out.Write(n, func(x []float32) { g.Lay(x, n, out.Ch) }); err != nil {
				return err
			}
			if !phat {
				if err := out.Start(); err != nil {
					return err
				}
				phat = true
				duoc()
			}
		}
		if time.Since(xem) > 700*time.Millisecond {
			xem = time.Now()
			cur, err := w.DefaultDevice(en)
			if err != nil {
				return err
			}
			cu := w.DeviceID(cur)
			cur.Release()
			if cu != devID {
				return errDevice
			}
			khung := func(n, rate int) float64 { return float64(n) / float64(rate) * 1000 }
			k.mu.Lock()
			k.tt.Hut = g.Hut
			k.tt.Tre = math.Round(khung(in.Ky, in.Rate) + khung(out.Ky+m.Tre()+64, out.Rate) + g.Cho/float64(out.Rate)*1000)
			k.mu.Unlock()
		}
	}
}

// nhac là độ to của nhạc đang ra loa, gọi khi đang giữ khóa.
func (k *micMay) nhac() (float64, bool) {
	v, co := k.e.mucNhac()
	if time.Since(k.mnLuc) < 800*time.Millisecond {
		if !co || k.mn > v {
			v, co = k.mn, true
		}
	}
	return v, co
}
