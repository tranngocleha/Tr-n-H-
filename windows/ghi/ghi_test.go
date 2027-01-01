package ghi

import (
	"encoding/binary"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
)

const fsT = 48000

// bài nhạc và giọng hát tự tạo: nốt đổi đều, có tiếng gõ; giọng chỉ hát ở phần ba đầu và cuối
func baiThu(giay int) (nhac, giong []float64) {
	r, n := rand.New(rand.NewSource(3)), giay*fsT
	nhac, giong = make([]float64, n), make([]float64, n)
	var f [4]float64
	pg, lp := 0., 0.
	for i := range n {
		if i%(fsT/3) == 0 {
			for j := range f {
				f[j] = 130 * math.Pow(2, float64(r.Intn(30))/12)
			}
		}
		t, e := float64(i)/fsT, math.Exp(-float64(i%(fsT/3))/9000)
		for _, v := range f {
			for h := 1.; h < 6; h++ {
				nhac[i] += .05 / h * e * math.Sin(2*math.Pi*v*h*t)
			}
		}
		lp += (r.NormFloat64() - lp) * .5
		nhac[i] += .1 * lp * math.Exp(-float64(i%(fsT/3))/900)
		fg := 260 * (1 + .25*math.Sin(t*1.7) + .02*math.Sin(2*math.Pi*5.5*t))
		pg += fg / fsT
		if i*3/n != 1 {
			for h := 1.; h < 9; h++ {
				giong[i] += .05 / h * (.6 + .4*math.Sin(t*6)) * math.Sin(2*math.Pi*pg*h)
			}
		}
	}
	return
}

// mic nghe giọng, nhạc dội trong phòng, ồn nền; đồng hồ lệch `lech`
func micThu(nhac, giong []float64, tre, lech, lot float64) []float32 {
	r, n := rand.New(rand.NewSource(5)), len(nhac)
	lay := func(x []float64, i int) float64 {
		if i < 0 || i >= n {
			return 0
		}
		return x[i]
	}
	var doi [60]struct { // tiếng dội trong phòng: nhiều tia nhỏ dần
		k int
		v float64
	}
	for i := range doi {
		k := int(r.ExpFloat64() * 1800)
		doi[i].k, doi[i].v = k, r.NormFloat64()*.15*math.Exp(-float64(k)/2500)
	}
	vang := make([]float64, n+1)
	for i := range n {
		vang[i] = nhac[i]
		for _, d := range doi {
			vang[i] += d.v * lay(nhac, i-d.k)
		}
	}
	nghe := func(i int) float64 { return .2 * (lay(giong, i) + lot*lay(vang, i)) }
	o := make([]float32, n+fsT)
	for j := range o {
		x := (float64(j) - tre) / (1 + lech)
		i := int(math.Floor(x))
		f := x - float64(i)
		o[j] = float32(nghe(i)*(1-f) + nghe(i+1)*f + r.NormFloat64()*.0003)
	}
	return o
}

func tho(t *testing.T, ten string, ch int, x []float32) *Tho {
	f, err := TaoTho(filepath.Join(t.TempDir(), ten), ch)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { f.Dong() })
	for len(x) > 0 { // ghi từng mẩu như khi thu thật
		k := min(len(x), 960*ch)
		if err := f.Ghi(x[:k]); err != nil {
			t.Fatal(err)
		}
		x = x[k:]
	}
	return f
}

func haiKenh(x []float64) []float32 {
	o := make([]float32, 0, 2*len(x))
	for _, v := range x {
		o = append(o, float32(v), float32(v))
	}
	return o
}

func TestKhopNhip(t *testing.T) {
	nhac, giong := baiThu(60)
	A := tho(t, "a", 2, haiKenh(nhac))
	for _, c := range []struct{ tre, lech, lot float64 }{{.05, 0, 1}, {.31, 120e-6, 1}, {-.08, -80e-6, .3}, {1.2, 0, .5}} {
		k := TimKhop(A, tho(t, "b", 1, micThu(nhac, giong, c.tre*fsT, c.lech, c.lot)), fsT)
		for _, i := range []float64{0, float64(len(nhac))} {
			if sai := (k.Tre + k.Lech*i - c.tre*fsT - c.lech*i) / fsT * 1000; !k.Chac || math.Abs(sai) > 1.5 {
				t.Errorf("%+v: %+v, tại %.0f sai %.2f ms", c, k, i, sai)
			}
		}
	}
	if k := TimKhop(A, tho(t, "b", 1, micThu(nhac, giong, 3000, 0, 0)), fsT); k.Chac || k.Tre != .05*fsT { // đeo tai nghe: mic không nghe thấy nhạc
		t.Errorf("không có nhạc trong mic mà vẫn báo khớp: %+v", k)
	}
}

func TestLocVaTron(t *testing.T) {
	nhac, giong := baiThu(30)
	A, M := tho(t, "a", 2, haiKenh(nhac)), micThu(nhac, giong, 9000, 0, 1)
	k := TimKhop(A, tho(t, "b", 1, M), fsT)
	G := tho(t, "g", 1, nil)
	m, err := Loc(A, tho(t, "b", 1, M), G, fsT, k, nil)
	if err != nil || G.N != A.N {
		t.Fatal(err, G.N, A.N)
	}
	nl := func(a, b int, f func(i int) float64) float64 {
		e := 1e-12
		for i := a; i < b; i++ {
			e += f(i) * f(i)
		}
		return 10 * math.Log10(e/float64(b-a))
	}
	g := func(i int) float64 { return G.at(int64(i), 0) }
	tho := func(i int) float64 { return float64(M[i+9000]) }
	if b := nl(11*fsT, 19*fsT, tho) - nl(11*fsT, 19*fsT, g); b < 10 {
		t.Errorf("lúc không hát, nhạc lọt vào mic chỉ bớt %.1f dB", b)
	}
	if b := nl(fsT, 9*fsT, g) - nl(fsT, 9*fsT, func(i int) float64 { return .2 * giong[i] }); b < -3 || b > 2 {
		t.Errorf("giọng bị đổi mức %.1f dB", b)
	}
	p := filepath.Join(t.TempDir(), "ra.wav")
	if err := Tron(A, G, p, fsT, m, 0, 0); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(p)
	if len(b) != 44+4*len(nhac) || string(b[:4]) != "RIFF" || binary.LittleEndian.Uint32(b[40:]) != uint32(4*len(nhac)) {
		t.Fatalf("file WAV sai: %d byte", len(b))
	}
	ra := func(i int) float64 { return float64(int16(binary.LittleEndian.Uint16(b[44+4*i:]))) / 32768 }
	dinh := 0.
	for i := range nhac {
		dinh = max(dinh, math.Abs(ra(i)))
	}
	if dinh > .985 {
		t.Errorf("đỉnh %.3f, dễ vỡ tiếng", dinh)
	}
	them := nl(fsT, 9*fsT, ra) - nl(fsT, 9*fsT, func(i int) float64 { return nhac[i] }) // giọng ngang nhạc thì cả bài to thêm rõ
	if them < 1 || them > 6 {
		t.Errorf("phần có hát to hơn nhạc %.1f dB", them)
	}
}

func TestWavConMoDuocKhiTatNgang(t *testing.T) {
	p := filepath.Join(t.TempDir(), "x.wav")
	w, err := TaoWav(p, fsT)
	if err != nil {
		t.Fatal(err)
	}
	x := make([]float32, 9600)
	for i := range x {
		x[i] = 1.5 // quá mức thì chạm trần, không lộn dấu
	}
	for range 60 { // 6 giây, chưa đóng
		if err := w.Ghi(x); err != nil {
			t.Fatal(err)
		}
	}
	b, _ := os.ReadFile(p)
	if n := binary.LittleEndian.Uint32(b[40:]); n < 3*fsT*4 || int(n) > len(b)-44 {
		t.Errorf("đầu file báo %d byte, file có %d", n, len(b)-44)
	}
	if v := int16(binary.LittleEndian.Uint16(b[44:])); v != 32767 {
		t.Errorf("mẫu quá mức thành %d", v)
	}
	if err := w.Dong(); err != nil {
		t.Fatal(err)
	}
	b, _ = os.ReadFile(p)
	if n := binary.LittleEndian.Uint32(b[40:]); int(n) != len(b)-44 || n != 60*9600*2 {
		t.Errorf("đóng xong: %d byte, file %d", n, len(b))
	}
}
