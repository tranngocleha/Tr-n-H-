package dsp

import (
	"math"
	"math/cmplx"
)

// PhoTB: năng lượng trung bình (dB) của n dải đều nhau theo quãng tám, từ 20 Hz tới 20 kHz; y là kết quả FFT.
func PhoTB(y []complex128, rate float64, n int) []int {
	N, o := float64(len(y)), make([]int, n)
	at := func(i int) float64 { return 20 * math.Pow(1000, float64(i)/float64(n)) / rate * N }
	for i := range o {
		a := max(1, int(math.Round(at(i))))
		b, s := min(max(a, int(at(i+1))), len(y)/2-1), 0.
		for j := a; j <= b; j++ {
			m := cmplx.Abs(y[j]) / N
			s += m * m
		}
		o[i] = int(math.Round(10 * math.Log10(s/float64(max(1, b-a+1))+1e-14)))
	}
	return o
}

// FFT tại chỗ, độ dài là lũy thừa của 2.
func FFT(a []complex128) {
	n := len(a)
	for i, j := 1, 0; i < n; i++ {
		b := n >> 1
		for ; j&b != 0; b >>= 1 {
			j ^= b
		}
		j ^= b
		if i < j {
			a[i], a[j] = a[j], a[i]
		}
	}
	for s := 2; s <= n; s <<= 1 {
		st := cmplx.Rect(1, -2*math.Pi/float64(s))
		for i := 0; i < n; i += s {
			t := complex(1, 0)
			for k := 0; k < s/2; k++ {
				u, v := a[i+k], a[i+k+s/2]*t
				a[i+k], a[i+k+s/2] = u+v, u-v
				t *= st
			}
		}
	}
}
