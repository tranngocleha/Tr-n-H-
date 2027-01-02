package pipe

import (
	"math"
	"math/rand"
	"testing"
)

// Mô phỏng mic và loa chạy bằng hai đồng hồ, gói tới sớm muộn khác nhau. Trả về tiếng ra loa và độ trễ (giây) đo từng giây.
func hatThu(t *testing.T, vao, ra, kyVao, kyRa int, ppm, rung float64, khung func(sec float64) float64) (*Giong, []float64, []float64) {
	r := rand.New(rand.NewSource(1))
	g := NewGiong(vao, ra, .0015, func(v, l, rr []float64) { copy(l, v); copy(rr, v) })
	f := func(s float64) float64 { return .5 * math.Sin(2*math.Pi*3*s*s) } // tần số tăng dần: dò trễ không nhầm chu kỳ
	var out []float64
	dang, so := 0, 0
	tv, tr := 0., .003
	const het = 40.
	for tr < het {
		lucVao := tv + float64(kyVao)/float64(vao) + math.Abs(r.NormFloat64())*rung + khung(tv)
		if lucVao <= tr {
			x := make([]float32, kyVao)
			for i := range x {
				x[i] = float32(f(float64(so) / float64(vao) / (1 + ppm/1e6)))
				so++
			}
			g.Vao(x, dang)
			n := min(g.Con(), 4*kyRa+ra/50-dang)
			b := make([]float32, 2*n)
			g.Lay(b, n, 2)
			for i := range n {
				out = append(out, float64(b[2*i]))
			}
			dang += n
			tv = float64(so) / float64(vao) / (1 + ppm/1e6)
			continue
		}
		if dang >= kyRa {
			dang -= kyRa
		} else {
			for range kyRa - dang { // loa hết tiếng: chỗ trống là im lặng
				out = append(out, 0)
			}
			dang = 0
		}
		tr += float64(kyRa) / float64(ra)
	}
	return g, out, nil
}

func TestGiongLienMachDuHaiDongHoLech(t *testing.T) {
	khong := func(float64) float64 { return 0 }
	for _, c := range []struct {
		vao, ra, kv, kr int
		ppm, rung       float64
	}{{48000, 48000, 480, 480, 0, .0002}, {48000, 48000, 480, 480, 300, .0003}, {48000, 48000, 128, 128, -300, .0003}, {44100, 48000, 441, 480, 200, .0003}, {48000, 44100, 480, 448, -200, .0005}, {16000, 48000, 160, 480, 100, .0003}} {
		g, out, _ := hatThu(t, c.vao, c.ra, c.kv, c.kr, c.ppm, c.rung, khong)
		if g.Hut > 8 {
			t.Errorf("%+v: hụt %d lần", c, g.Hut)
		}
		if ms := (g.Cho + float64(0)) / g.ra * 1000; ms > 16 {
			t.Errorf("%+v: còn chờ %.1f ms", c, ms)
		}
		// nửa sau phải trơn: không có bước nhảy nào to hơn độ dốc lớn nhất của tín hiệu
		to, doc := 0., 2*math.Pi*6*40/float64(c.ra)*.5*1.6
		for i := len(out) / 2; i < len(out); i++ {
			to = math.Max(to, math.Abs(out[i]-out[i-1]))
		}
		if to > doc {
			t.Errorf("%+v: có chỗ đứt, bước %.3f > %.3f", c, to, doc)
		}
		t.Logf("%+v: hụt %d, giữ %.1f ms, chờ %.1f ms", c, g.Hut, g.le/g.ra*1000, g.Cho/g.ra*1000)
	}
}

func TestGiongMayKhungThiTreTroLaiNhuCu(t *testing.T) { // máy khựng 80 ms ở giây 15
	g, _, _ := hatThu(t, 48000, 48000, 480, 480, 0, .0002, func(s float64) float64 {
		if s > 15 && s < 15.005 {
			return .08
		}
		return 0
	})
	if ms := g.Cho / g.ra * 1000; ms > 18 {
		t.Fatalf("sau khi khựng còn chờ %.1f ms", ms)
	}
}
