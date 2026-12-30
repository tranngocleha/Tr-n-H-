package dsp

import (
	"math"
	"math/rand"
	"testing"
)

func TestPhoTB(t *testing.T) {
	const N = 8192
	r, o := rand.New(rand.NewSource(1)), make([]float64, 80)
	for k := 0; k < 40; k++ { // tiếng ồn trắng: mọi dải phải bằng nhau
		y := make([]complex128, N)
		for i := range y {
			y[i] = complex(r.NormFloat64()*.1, 0)
		}
		FFT(y)
		for i, v := range PhoTB(y, 48000, 80) {
			o[i] += math.Pow(10, float64(v)/10) / 40
		}
	}
	for i, v := range o {
		if db := 10 * math.Log10(v/(.01/N)); math.Abs(db) > 1.6 {
			t.Errorf("dải %d lệch %.1f dB", i, db)
		}
	}
	for _, f := range []float64{40, 100, 1000, 9000} { // một nốt phải nằm đúng dải
		y := make([]complex128, N)
		for i := range y {
			z := 2 * math.Pi * float64(i) / N
			y[i] = complex(math.Sin(2*math.Pi*f*float64(i)/44100)*(.42-.5*math.Cos(z)+.08*math.Cos(2*z)), 0)
		}
		FFT(y)
		p, m := PhoTB(y, 44100, 80), 0
		for i := range p {
			if p[i] > p[m] {
				m = i
			}
		}
		if want := 80 * math.Log(f/20) / math.Log(1000); math.Abs(float64(m)+.5-want) > 1.6 {
			t.Errorf("%v Hz rơi vào dải %d, đáng lẽ %.1f", f, m, want)
		}
	}
	for _, v := range PhoTB(make([]complex128, N), 192000, 80) {
		if v != -140 {
			t.Fatal("im lặng phải là -140 dB", v)
		}
	}
}
