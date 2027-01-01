package ghi

import (
	"math"
	"math/cmplx"
	"slices"

	"loaxin/dsp"
)

/*
Hát bằng mic có loa riêng thì giọng không đi qua máy tính, nên phải thu bằng mic của máy. Mic đó nghe cả giọng lẫn nhạc từ loa,
lại trễ hơn nhạc gốc (loa Bluetooth trễ 0,1 đến 0,4 giây). Cách ghép:
 1. Khop: so nhạc gốc với nhạc lọt vào mic để biết mic trễ bao nhiêu, và hai đồng hồ lệch nhau bao nhiêu;
 2. Loc: kéo tiếng mic về đúng nhịp, bớt phần nhạc lọt vào, còn lại giọng;
 3. Tron: cộng giọng với nhạc gốc, giọng ngang mức nhạc.
*/

// Khop là kết quả so nhịp: khung i của nhạc ứng với khung i + Tre + Lech*i của mic.
type Khop struct {
	Tre, Lech float64
	Chac      bool // tìm thấy nhạc trong tiếng mic
}

const (
	giam   = 4       // so nhịp ở 1/4 tần số mẫu cho nhanh
	dai    = 1 << 16 // độ dài một lần so
	som    = .3      // mic có thể sớm hơn nhạc tới đây (giây)
	treMax = 1.8
)

// TimKhop so nhịp ở nhiều chỗ trong bài rồi lấy kết quả mà đa số đồng ý.
func TimKhop(nhac, mic *Tho, rate int) Khop {
	fs, a, b := float64(rate)/giam, make([]complex128, dai), make([]complex128, dai)
	lui, buoc := int64(som*fs), max(int64(2.5*fs), nhac.N/giam/60)
	lay := func(t *Tho, x []complex128, tu int64, n int) {
		clear(x)
		for i := range n {
			s := 0.
			for j := range int64(giam) {
				s += t.giua((tu+int64(i))*giam + j)
			}
			x[i] = complex(s, 0)
		}
		dsp.FFT(x)
	}
	lo, hi := int(200/fs*dai), int(4500/fs*dai)
	m := int((som + treMax) * fs)
	var cho []int64
	var ve [][]float32 // mỗi chỗ trong bài: độ giống nhau theo từng mức trễ, chia cho mức trung bình của chỗ đó
	tong := make([]float64, m)
	for tu := int64(0); (tu+dai/4)*giam < nhac.N; tu += buoc {
		lay(nhac, a, tu, dai/2)
		lay(mic, b, tu-lui, dai)
		c := make([]complex128, dai)
		for i := lo; i < hi; i++ {
			if z := cmplx.Conj(a[i]) * b[i]; z != 0 {
				c[i] = cmplx.Conj(z / complex(math.Pow(cmplx.Abs(z), .8), 0)) // lấy chủ yếu pha: tiếng vang trong phòng không làm nhòe đỉnh
			}
		}
		dsp.FFT(c)
		e, v := 0., make([]float32, m)
		for i := range m {
			e += real(c[i]) * real(c[i])
		}
		if e < 1e-12 {
			continue
		}
		for i := range m {
			x := real(c[i]) / math.Sqrt(e/float64(m))
			v[i] = float32(x)
			tong[i] += x * math.Abs(x) // cộng mọi chỗ lại: nhạc lọt vào rất nhỏ vẫn nổi lên đúng một mức trễ
		}
		cho, ve = append(cho, tu), append(ve, v)
	}
	kq := Khop{Tre: .05 * float64(rate)} // không thấy nhạc trong mic (đeo tai nghe): độ trễ hay gặp của loa và mic có dây
	if len(ve) == 0 {
		return kq
	}
	// hai đồng hồ lệch nhau nên đỉnh xê dịch chút ít: gộp trong khoảng vài mili giây
	gop, rong := make([]float64, m), int(.002*fs)
	dinh, e := 0, 0.
	for i := rong; i < m-rong; i++ {
		for j := i - rong; j <= i+rong; j++ {
			gop[i] += max(0, tong[j])
		}
		if gop[i] > gop[dinh] {
			dinh = i
		}
	}
	xa := slices.Clone(gop[rong : m-rong])
	slices.Sort(xa)
	e = xa[len(xa)/2]
	type diem struct{ x, tre float64 }
	var ds []diem
	for j, v := range ve {
		k := max(1, dinh-int(.03*fs))
		for i := k; i < min(m-1, dinh+int(.03*fs)); i++ {
			if v[i] > v[k] {
				k = i
			}
		}
		if v[k] < 5 || v[k] < v[k-1] || v[k] < v[k+1] {
			continue
		}
		y0, y1, y2 := float64(v[k-1]), float64(v[k]), float64(v[k+1])
		ds = append(ds, diem{float64(cho[j]) * giam, (float64(int64(k)-lui) + .5*(y0-y2)/(y0-2*y1+y2)) * giam})
	}
	// chỉ tin khi vài chỗ khác nhau trong bài cùng báo một độ trễ
	gan := func(i, j int) bool {
		return j >= 0 && j < len(ds) && math.Abs(ds[i].tre-ds[j].tre) < .003*float64(rate)
	}
	var tin []diem
	for i := range ds {
		if gan(i, i-1) || gan(i, i-2) || gan(i, i+1) || gan(i, i+2) {
			tin = append(tin, ds[i])
		}
	}
	if len(ve) > 3 {
		ds = tin
	}
	giua := func(f func(d diem) float64) float64 {
		v := make([]float64, len(ds))
		for i, d := range ds {
			v[i] = f(d)
		}
		slices.Sort(v)
		return v[len(v)/2]
	}
	if it := min(3, (len(ve)+1)/2); len(ds) < it || gop[dinh] < 8*e {
		return kq
	}
	kq = Khop{Tre: giua(func(d diem) float64 { return d.tre }), Chac: true}
	if n := len(ds); n >= 6 && ds[n-1].x-ds[0].x > 40*float64(rate) { // độ lệch đồng hồ: trung vị độ dốc của các cặp điểm xa nhau
		var doc []float64
		for i := range n / 2 {
			doc = append(doc, (ds[i+n/2].tre-ds[i].tre)/(ds[i+n/2].x-ds[i].x))
		}
		slices.Sort(doc)
		if d := doc[len(doc)/2]; math.Abs(d) < 4e-4 {
			kq.Lech = d
			kq.Tre = giua(func(p diem) float64 { return p.tre - d*p.x })
		}
	}
	return kq
}

// Muc là độ to (dB) của nhạc và giọng ở những đoạn to.
type Muc struct{ Nhac, Giong float64 }

const cua, nhay = 2048, 512

// Loc ghi ra tiếng mic đã kéo về đúng nhịp nhạc và bớt nhạc lọt vào.
func Loc(nhac, mic, ra *Tho, rate int, k Khop, bao func(float64)) (Muc, error) {
	w := make([]float64, cua)
	for i := range w {
		w[i] = math.Sqrt(.5 - .5*math.Cos(2*math.Pi*(float64(i)+.5)/cua))
	}
	giong := func(i int64) float64 { // nội suy bậc ba tại vị trí lẻ
		x := float64(i)*(1+k.Lech) + k.Tre
		j := math.Floor(x)
		t, n := x-j, int64(j)
		a, b, c, d := mic.giua(n-1), mic.giua(n), mic.giua(n+1), mic.giua(n+2)
		return b + .5*t*(c-a+t*(2*a-5*b+4*c-d+t*(3*(b-c)+d-a)))
	}
	const nb = cua/2 + 1
	X, Y := make([]complex128, cua), make([]complex128, cua)
	pho := func(tu int64) {
		for i := range cua {
			X[i], Y[i] = complex(w[i]*nhac.giua(tu+int64(i)), 0), complex(w[i]*giong(tu+int64(i)), 0)
		}
		dsp.FFT(X)
		dsp.FFT(Y)
	}
	nl := func(z complex128) float64 { return real(z)*real(z) + imag(z)*imag(z) }

	// nghe thử nhiều khúc ngắn rải khắp bài: mỗi tần số, nhạc lọt vào mic bao nhiêu phần, nền phòng ồn bao nhiêu
	var lot, on [nb]float64
	N := nhac.N
	if khuc := min(60, N/(cua*16)+1); k.Chac {
		ti, nen := make([][]float64, nb), make([][]float64, nb)
		for s := range khuc {
			var vang [nb]float64
			for j := range int64(24) {
				pho(N*s/khuc + j*nhay)
				for i := range nb {
					vang[i] = max(nl(X[i]), .78*vang[i])
					if v := nl(Y[i]); j >= 6 {
						ti[i], nen[i] = append(ti[i], v/(vang[i]+1e-9)), append(nen[i], v)
					}
				}
			}
		}
		for i := range nb {
			slices.Sort(ti[i])
			slices.Sort(nen[i])
			lot[i], on[i] = ti[i][len(ti[i])*35/100], nen[i][len(nen[i])/20]
		}
	}

	// lọc từng khung, chồng lên nhau
	var vang, g [nb]float64
	tich, khoi := make([]float64, cua+nhay), make([]float32, 0, nhay)
	h1, h2, h3, h4 := 0., 0., 0., 0.
	c := math.Tan(math.Pi * 90 / float64(rate)) // bỏ tiếng ù dưới 90 Hz
	q0 := 1 / (1 + math.Sqrt2*c + c*c)
	q1, q2 := 2*(c*c-1)*q0, (1-math.Sqrt2*c+c*c)*q0
	var toN, toG []float64
	eN, eG, dem := 0., 0., 0
	for tu := int64(-cua + nhay); tu < N; tu += nhay {
		pho(tu)
		for i := range nb {
			vang[i] = max(nl(X[i]), .78*vang[i])
		}
		gt := 0.
		for i := range nb {
			tren, duoi := 0., 1e-12 // gộp vài ô cạnh nhau cho đỡ lách tách
			for j := max(0, i-1-i/24); j <= min(nb-1, i+1+i/24); j++ {
				tren += 3*lot[j]*vang[j] + 1.5*on[j]
				duoi += nl(Y[j])
			}
			gt = math.Sqrt(max(.006, 1-tren/duoi))
			if gt > g[i] {
				g[i] += (gt - g[i]) * .8
			} else {
				g[i] += (gt - g[i]) * .45
			}
		}
		for i := range cua {
			v := Y[i]
			if i < nb {
				v *= complex(g[i], 0)
			} else {
				v *= complex(g[cua-i], 0)
			}
			Y[i] = cmplx.Conj(v)
		}
		dsp.FFT(Y)
		for i := range cua {
			tich[i] += real(Y[i]) * w[i] / cua * 2 * nhay / cua
		}
		khoi = khoi[:0]
		for i := range nhay {
			if at := tu + int64(i); at >= 0 && at < N {
				x := tich[i]
				y := q0*(x-2*h1+h2) - q1*h3 - q2*h4
				h2, h1, h4, h3 = h1, x, h3, y
				khoi = append(khoi, float32(y))
				m := nhac.giua(at)
				eN, eG, dem = eN+m*m, eG+y*y, dem+1
			}
		}
		copy(tich, tich[nhay:])
		if dem > rate*2/5 {
			toN, toG = append(toN, eN/float64(dem)), append(toG, eG/float64(dem))
			eN, eG, dem = 0, 0, 0
		}
		if len(khoi) > 0 {
			if err := ra.Ghi(khoi); err != nil {
				return Muc{}, err
			}
		}
		if bao != nil && tu&0xffff == 0 {
			bao(float64(max(0, tu)) / float64(N))
		}
	}
	to := func(v []float64) float64 {
		if len(v) == 0 {
			return -120
		}
		slices.Sort(v)
		return 10 * math.Log10(v[len(v)*85/100]+1e-12)
	}
	return Muc{to(toN), to(toG)}, nil
}

// Tron cộng giọng vào nhạc: them (dB) so với mức tự cân, lui (giây) đẩy giọng muộn đi.
func Tron(nhac, giong *Tho, path string, rate int, m Muc, them, lui float64) error {
	g := math.Pow(10, max(-20, min(36, m.Nhac-m.Giong+1))/20+them/20)
	if m.Nhac < -70 { // hát không có nhạc
		g = math.Pow(10, (min(40, -20-m.Giong)+them)/20)
	}
	if m.Giong < -85 { // mic không thu được gì: đừng khuếch đại tiếng ồn
		g = 0
	}
	d := int64(lui * float64(rate))
	dinh := 0.
	for i := range nhac.N {
		v := g * giong.at(i-d, 0)
		dinh = max(dinh, math.Abs(nhac.at(i, 0)+v), math.Abs(nhac.at(i, 1)+v))
	}
	a := max(.63, min(1, .95/(dinh+1e-9))) // hạ cả bài tối đa 4 dB cho vừa; đỉnh nào còn vượt thì bo tròn
	tron := func(x float64) float32 {
		if y := math.Abs(x); y > .8 {
			x = math.Copysign(.8+.17*math.Tanh((y-.8)/.17), x)
		}
		return float32(x)
	}
	out, err := TaoWav(path, rate)
	if err != nil {
		return err
	}
	x := make([]float32, 0, 8192)
	for i := range nhac.N {
		v := g * giong.at(i-d, 0)
		x = append(x, tron(a*(nhac.at(i, 0)+v)), tron(a*(nhac.at(i, 1)+v)))
		if len(x) == cap(x) || i == nhac.N-1 {
			if err := out.Ghi(x); err != nil {
				out.Dong()
				return err
			}
			x = x[:0]
		}
	}
	return out.Dong()
}
