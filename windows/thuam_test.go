//go:build windows

package main

import (
	"math"
	"testing"
)

func TestNhanhDoiTanSo(t *testing.T) {
	for _, rate := range []int{48000, 44100, 96000} {
		e := newEngine()
		b := e.moNhanh()
		b.Start()
		var ra []float32
		for so := 0; so < 2*rate; {
			n := 100 + so%441
			x := make([]float32, 2*n)
			for i := range n {
				v := float32(.5 * math.Sin(2*math.Pi*440*float64(so+i)/float64(rate)))
				x[2*i], x[2*i+1] = v, -v
			}
			e.nhanh.them(x, rate)
			so += n
			b.Read(func(x []float32, n int) { ra = append(ra, x[:2*n]...) })
		}
		b.Close()
		if n := len(ra) / 2; n < 2*ghiRate-20 || n > 2*ghiRate+1000 || e.nhanh != nil {
			t.Errorf("%d Hz: %d khung", rate, n)
		}
		// so với hình sin lý tưởng cùng tần số, pha bất kỳ
		var a, c, tong, du float64
		for i := 1000; i < 89800; i++ {
			v, p := float64(ra[2*i]), 2*math.Pi*440*float64(i)/ghiRate
			a, c, tong = a+v*math.Sin(p), c+v*math.Cos(p), tong+v*v
			if ra[2*i] != -ra[2*i+1] {
				t.Fatal("lẫn hai kênh")
			}
		}
		du = tong - (a*a+c*c)*2/88800
		if db := 10 * math.Log10(math.Abs(du)/tong); db > -60 {
			t.Errorf("%d Hz: méo %.1f dB", rate, db)
		}
	}
}
