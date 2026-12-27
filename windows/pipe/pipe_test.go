package pipe

import (
	"math"
	"testing"
)

// mô phỏng hai đồng hồ lệch nhau ppm phần triệu, trả về tín hiệu ra
func sim(p *Pipe, sec, ppm float64, src func(int) float32) []float64 {
	var out []float64
	in, capAcc := 0, 0.
	l, r := make([]float64, 480), make([]float64, 480)
	for i := 0; i < int(sec*100); i++ {
		for capAcc += 480 * (1 + ppm/1e6); capAcc >= 480; capAcc -= 480 {
			x := make([]float32, 960)
			for k := 0; k < 480; k++ {
				v := src(in)
				x[2*k], x[2*k+1] = v, v
				in++
			}
			p.Push(x, 480)
		}
		p.Pull(l, r)
		out = append(out, l...)
	}
	return out
}

func TestKhongLechDongHoThiGiuNguyen(t *testing.T) {
	src := func(i int) float32 { return float32(.003 * math.Sin(float64(i)*.3)) }
	out := sim(New(48000, 1/.003, .003), 5, 0, src)
	bad := 0
	for i := 48000; i < len(out); i++ {
		// tìm độ trễ cố định
		if i == 48000 {
			for d := 0; d < 4000; d++ {
				if math.Abs(out[i]-float64(src(i-d))/.003) < 1e-9 && math.Abs(out[i+1]-float64(src(i+1-d))/.003) < 1e-9 {
					t.Logf("trễ %.1f ms", float64(d)/48)
					for j := i; j < len(out); j++ {
						if math.Abs(out[j]-float64(src(j-d))/.003) > 1e-9 {
							bad++
						}
					}
					if bad > 0 {
						t.Fatalf("%d mẫu sai", bad)
					}
					return
				}
			}
		}
	}
	t.Fatal("không khớp tín hiệu gốc")
}

func TestLechDongHoKhongDutTieng(t *testing.T) {
	for _, ppm := range []float64{-300, 300, 1500} {
		out := sim(New(48000, 1, 0), 60, ppm, func(i int) float32 { return float32(.5 * math.Sin(2*math.Pi*1000*float64(i)/48000)) })
		// tiếng sin sạch thì x[n+1]+x[n-1] = 2cos(w)x[n]
		worst, c := 0., 2*math.Cos(2*math.Pi*1000/48000)
		for i := 96000; i < len(out)-1; i++ {
			worst = math.Max(worst, math.Abs(out[i+1]+out[i-1]-c*out[i]))
		}
		t.Logf("%v ppm: sai số %.2g", ppm, worst)
		if worst > 1e-3 {
			t.Fatalf("%v ppm: đứt tiếng, sai số %g", ppm, worst)
		}
	}
}

func TestChanTiengNoKhiUngDungChuaBiHa(t *testing.T) {
	const duck = .00316
	p := New(48000, 1/duck, duck)
	out := sim(p, 3, 0, func(i int) float32 {
		v := .5 * math.Sin(float64(i)*.05)
		if i > 48000 && i < 57600 { // 200 ms đầu của ứng dụng mới: còn nguyên âm lượng
			return float32(v)
		}
		return float32(v * duck)
	})
	pk := 0.
	for _, v := range out {
		pk = math.Max(pk, math.Abs(v))
	}
	if pk > .5001 || p.Trips != 1 {
		t.Fatalf("đỉnh %g, số lần chặn %d", pk, p.Trips)
	}
	if e := math.Abs(out[len(out)-1]) + math.Abs(out[len(out)-20]); e < 1e-3 {
		t.Fatal("không phát lại sau khi chặn")
	}
}

func TestHetTiengRoiCoLai(t *testing.T) {
	p := New(48000, 1, 0)
	l, r := make([]float64, 480), make([]float64, 480)
	for i := 0; i < 50; i++ {
		p.Pull(l, r)
	}
	if out := sim(p, 1, 0, func(int) float32 { return .3 }); math.Abs(out[len(out)-1]-.3) > 1e-6 {
		t.Fatal("không phát lại")
	}
}

func TestGoiToiKhongDeuThiTuNoiDem(t *testing.T) {
	p := New(48000, 1, 0)
	l, r := make([]float64, 480), make([]float64, 480)
	n, late := 0, 0
	for i := 0; i < 3000; i++ {
		if i%6 == 5 { // cứ 60 ms mới có một cục 60 ms
			x := make([]float32, 2880*2)
			for k := range x {
				x[k] = float32(.5 * math.Sin(2*math.Pi*1000*float64(n+k/2)/48000))
			}
			n += 2880
			p.Push(x, 2880)
		}
		p.Pull(l, r)
		if i > 1000 && !p.run {
			late++
		}
	}
	g, _, _, ms := p.Stats()
	t.Logf("hụt %d lần, đệm còn %.0f ms", g, ms)
	if late > 0 || g == 0 {
		t.Fatalf("vẫn hụt sau 10 giây (%d)", late)
	}
}
