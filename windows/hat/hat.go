// Package hat sửa bản nhạc đang phát cho hợp để hát karaoke: to nhỏ từng phần, bớt giọng ca sĩ,
// chừa chỗ cho giọng, đổi tông, dò tông. Chép đúng từng bước của lớp NenHat trong index.html.
package hat

import "math"

var (
	truong = [12]float64{5, 2, 3.5, 2, 4.5, 4, 2, 4.5, 2, 3.5, 1.5, 4}
	thu    = [12]float64{5, 2, 3.5, 4.5, 2, 4, 2, 4.5, 3.5, 2, 1.5, 4}
	daiG   = [7]float64{110, 250, 560, 1400, 3500, 7000, 12000}
)

// Params: Tong tính bằng nửa cung, Ca 0..1, Tram, Nen, Sang, Chua tính bằng dB.
type Params struct {
	Tong float64 `json:"tong"`
	Ca   float64 `json:"ca"`
	Tram float64 `json:"tram"`
	Nen  float64 `json:"nen"`
	Sang float64 `json:"sang"`
	Chua float64 `json:"chua"`
	Bat  bool    `json:"bat"`
	Nghe bool    `json:"nghe"`
}

// Do là những gì đo được để vẽ phòng mix.
type Do struct {
	Muc  [4]float64 `json:"muc"` // năng lượng của trống bass, ca sĩ, nhạc nền, tiếng sáng
	Dai  [6]float64 `json:"dai"` // năng lượng từng dải của giọng
	Tong int        `json:"tong"`
	Chac float64    `json:"chac"`
	Tach float64    `json:"tach"` // bài này tách được ca sĩ tới mức nào
}

type NenHat struct {
	fs, hz                          float64
	n, m, s, h                      int
	wa, ws, cs, sn                  []float64
	xl, xr, yl, yr                  []float64
	ni, xong                        int
	rp                              float64
	re, im                          []float64
	a, b, c, d, e, f, g, hh         []float64
	ya, yb, yc, yd                  []float64
	pm, ps, p, pc, gc, gn, cham, tl []float64
	vt, vs, vc, vg                  []float64
	xoay                            bool
	bt                              [24]float64
	moi, sm, sc                     float64
	daiB                            [25]int
	daiG                            [7]int
	co, dang, set                   bool
	t, q                            Params
	tron, r, chua                   float64
	dem, cho, nap, crN, im0         int
	cr                              [12]float64
	Do
}

func muot(f, a, b float64) float64 {
	return kep(math.Log2(f/a)/math.Log2(b/a), 0, 1)
}
func kep(x, a, b float64) float64 { return math.Max(a, math.Min(b, x)) }

func New(fs float64) *NenHat {
	n := 4096
	if fs > 60000 {
		n = 8192
	}
	x := &NenHat{fs: fs, hz: fs / float64(n), n: n, m: n / 8, s: n / 2, h: n/2 + 1, r: 1}
	N, S := float64(n), float64(x.s)
	F := func() []float64 { return make([]float64, x.h) }
	x.wa, x.ws, x.cs, x.sn = make([]float64, n), make([]float64, x.s), make([]float64, n/2), make([]float64, n/2)
	for i := range x.wa {
		if v := float64(i); i < n-x.s/2 {
			x.wa[i] = math.Sin(math.Pi * (v + .5) / (2*N - S))
		} else {
			x.wa[i] = math.Cos(math.Pi * (v - N + S/2 + .5) / S)
		}
	}
	for i := range x.ws {
		v := math.Sin(math.Pi * (float64(i) + .5) / S)
		x.ws[i] = .5 * v * v / x.wa[n-x.s+i]
	}
	for k := range x.cs {
		x.cs[k], x.sn[k] = math.Cos(2*math.Pi*float64(k)/N), math.Sin(2*math.Pi*float64(k)/N)
	}
	x.xl, x.xr, x.yl, x.yr = make([]float64, 4*n), make([]float64, 4*n), make([]float64, 2*n), make([]float64, 2*n)
	x.re, x.im = make([]float64, n), make([]float64, n)
	for _, p := range []*[]float64{&x.a, &x.b, &x.c, &x.d, &x.e, &x.f, &x.g, &x.hh, &x.ya, &x.yb, &x.yc, &x.yd, &x.pm, &x.ps, &x.p, &x.pc, &x.gc, &x.gn, &x.cham, &x.tl, &x.vt, &x.vs, &x.vc, &x.vg} {
		*p = F()
	}
	for k := 0; k < x.h; k++ {
		f := float64(k)*x.hz + 1
		x.gc[k], x.gn[k] = 1, 1
		x.vt[k], x.vs[k] = 1-muot(f, 110, 210), muot(f, 6500, 10000)
		x.vc[k] = (1 - x.vt[k]) * (1 - x.vs[k])
		x.vg[k] = muot(f, 250, 1000) * (1 - .75*muot(f, 3500, 8000))
	}
	for i := range x.daiB {
		x.daiB[i] = tron(150 * math.Pow(60, float64(i)/24) / x.hz)
	}
	for i := range x.daiG {
		x.daiG[i] = tron(daiG[i] / x.hz)
	}
	x.Tong = -1
	return x
}

// tron làm tròn như Math.round của JavaScript.
func tron(v float64) int { return int(math.Floor(v + .5)) }

func (x *NenHat) Set(p Params) {
	x.t = p
	if !x.set {
		x.q, x.set = p, true
	}
}

func (x *NenHat) fft(re, im []float64) {
	n := x.n
	for i, j := 1, 0; i < n; i++ {
		b := n >> 1
		for ; j&b != 0; b >>= 1 {
			j ^= b
		}
		j ^= b
		if i < j {
			re[i], re[j], im[i], im[j] = re[j], re[i], im[j], im[i]
		}
	}
	for l := 2; l <= n; l <<= 1 {
		h, st := l>>1, n/l
		for i := 0; i < n; i += l {
			ra, ia, rb, ib := re[i:i+h], im[i:i+h], re[i+h:i+l], im[i+h:i+l]
			for k := range ra {
				c, s := x.cs[k*st], -x.sn[k*st]
				u, v := float64(rb[k]*c)-float64(ib[k]*s), float64(rb[k]*s)+float64(ib[k]*c)
				rb[k], ib[k] = ra[k]-u, ia[k]-v
				ra[k] += u
				ia[k] += v
			}
		}
	}
}

func (x *NenHat) pho(z int, a, b, c, d []float64) {
	n, re, im, mk := x.n, x.re, x.im, len(x.xl)-1
	for i := range re {
		j := (z - n + i) & mk
		re[i], im[i] = x.xl[j]*x.wa[i], x.xr[j]*x.wa[i]
	}
	x.fft(re, im)
	for k := 0; k < x.h; k++ {
		j := (n - k) & (n - 1)
		a[k], b[k], c[k], d[k] = .5*(re[k]+re[j]), .5*(im[k]-im[j]), .5*(im[k]+im[j]), .5*(re[j]-re[k])
	}
}

func (x *NenHat) khung(r float64, bat bool) {
	n, m, s, h := x.n, x.m, x.s, x.h
	a, b, c, d, pm, ps, P := x.a, x.b, x.c, x.d, x.pm, x.ps, x.p
	x.dem++
	x.pho(x.ni, a, b, c, d)
	q0, tm, ts := 4/float64(n)/float64(n), 0., 0.
	for k := 0; k < h; k++ {
		mr, mi, sr, si := .5*(a[k]+c[k]), .5*(b[k]+d[k]), .5*(a[k]-c[k]), .5*(b[k]-d[k])
		u, v := (mr*mr+mi*mi)*q0, (sr*sr+si*si)*q0
		x.pc[k] = P[k]
		P[k] = u + v
		pm[k] += (u - pm[k]) * .6
		ps[k] += (v - ps[k]) * .6
		if x.vc[k] > .5 {
			tm += u
			ts += v
		}
	}
	x.sm += (tm - x.sm) * .01
	x.sc += (ts - x.sc) * .01
	x.Tach = kep((x.sc/(x.sm+1e-12)-.002)/.006, 0, 1)
	len_ := 0
	for j := range x.bt {
		e := 1e-10
		for k := x.daiB[j]; k < x.daiB[j+1]; k++ {
			e += P[k]
		}
		if e > 2.8*x.bt[j] {
			len_++
		}
		x.bt[j] += (e - x.bt[j]) * .35
	}
	trong, t, p, kc := len_ >= 12, &x.t, &x.q, .025
	if t.Chua > x.chua {
		kc = .16
	}
	x.chua += (t.Chua - x.chua) * kc
	p.Ca += (t.Ca - p.Ca) * .15
	p.Tram += (t.Tram - p.Tram) * .15
	p.Nen += (t.Nen - p.Nen) * .15
	p.Sang += (t.Sang - p.Sang) * .15
	gt, gg, gs := math.Pow(10, p.Tram/20), math.Pow(10, p.Nen/20), math.Pow(10, p.Sang/20)
	lc, bo, sach := .11512925464970228*x.chua, math.Min(1, p.Ca)*x.Tach, 1-.6*kep((p.Ca-.8)/.2, 0, 1)
	var Q [4]float64
	for k := 0; k < h; k++ {
		u, v := max(k-1, 0), min(k+1, h-1)
		y, z := pm[u]+2*pm[k]+pm[v]+1e-16, ps[u]+2*ps[k]+ps[v]
		con, mo := math.Min(1, 1.1*math.Sqrt(z/y))*sach, 0.
		if trong {
			mo = kep(.15*P[k]/(x.cham[k]+1e-12)-.5, 0, .85)
		}
		x.tl[k] = math.Max(mo, x.tl[k]*.75)
		x.cham[k] += (P[k] - x.cham[k]) * .25
		giu, w, ch, cn := con+(1-con)*x.tl[k], x.vc[k], 1., 1.
		nn := gt*x.vt[k] + gg*w + gs*x.vs[k]
		if lc != 0 {
			ch = math.Exp(-lc * x.vg[k])
			cn = math.Sqrt(ch)
		}
		g, kg := nn*ch*(1-w*bo*(1-math.Max(.04, giu))), .5
		if g > x.gc[k] {
			kg = .7
		}
		x.gc[k] += (g - x.gc[k]) * kg
		x.gn[k] += (nn*cn - x.gn[k]) * .5
		A, B := pm[k]*x.gc[k]*x.gc[k], ps[k]*x.gn[k]*x.gn[k]
		cl := nn * ch * (1 - bo*(1-math.Max(.04, x.tl[k])))
		rieng := math.Min(A, pm[k]*cl*cl*(1-con)) * w // ca sĩ gốc còn lại bao nhiêu
		Q[0] += (A + B) * x.vt[k]
		Q[1] += rieng
		Q[2] += (A+B)*w - rieng
		Q[3] += (A + B) * x.vs[k]
	}
	for j, v := range Q {
		k := .06
		if v > x.Muc[j] {
			k = .3
		}
		x.Muc[j] += (v - x.Muc[j]) * k
	}
	for j := range x.Dai {
		v := 0.
		for k := x.daiG[j]; k < x.daiG[j+1]; k++ {
			v += pm[k]*x.gc[k]*x.gc[k] + ps[k]*x.gn[k]*x.gn[k]
		}
		x.Dai[j] += (v - x.Dai[j]) * .03
	}
	if t.Nghe && x.dem%4 == 0 {
		x.doTong()
	}
	if !bat {
		x.xoay = false
		return
	}
	ya, yb, yc, yd, re, im := x.ya, x.yb, x.yc, x.yd, x.re, x.im
	for k := 0; k < h; k++ {
		gc, gn := x.gc[k], x.gn[k]
		mr, mi, sr, si := .5*(a[k]+c[k])*gc, .5*(b[k]+d[k])*gc, .5*(a[k]-c[k])*gn, .5*(b[k]-d[k])*gn
		a[k], b[k], c[k], d[k] = mr+sr, mi+si, mr-sr, mi-si
	}
	if r != 1 {
		x.khoaPha()
	} else {
		x.xoay = false
		copy(ya, a)
		copy(yb, b)
		copy(yc, c)
		copy(yd, d)
	}
	for k := 0; k < h; k++ {
		re[k], im[k] = ya[k]-yd[k], -(yb[k] + yc[k])
		if k > 0 && k < n/2 {
			re[n-k], im[n-k] = ya[k]+yd[k], yb[k]-yc[k]
		}
	}
	x.fft(re, im)
	mk, o := len(x.yl)-1, x.xong
	for i := s - m; i < s; i++ {
		x.yl[(o+i)&mk], x.yr[(o+i)&mk] = 0, 0
	}
	for i := 0; i < s; i++ {
		j, w := (o+i)&mk, x.ws[i]/float64(n)
		x.yl[j] += re[n-s+i] * w
		x.yr[j] -= im[n-s+i] * w
	}
	x.xong += m
}

func (x *NenHat) khoaPha() {
	h, a, b, c, d, e, f, g, hh, ya, yb, yc, yd, P := x.h, x.a, x.b, x.c, x.d, x.e, x.f, x.g, x.hh, x.ya, x.yb, x.yc, x.yd, x.p
	x.pho(x.ni-x.m, e, f, g, hh)
	tang, tong := 0., 1e-12
	for k := 8; k < h; k++ {
		u, v := math.Sqrt(P[k]), math.Sqrt(x.pc[k])
		if u > v {
			tang += u - v
		}
		tong += u
	}
	moi := tang / tong
	danh := moi > .42 && moi > 1.25*x.moi
	x.moi = moi
	dat, dau, bd := !x.xoay, 0, 0
	if x.xoay {
		dau = tron(160 / x.hz)
	}
	for k := 1; k < h; {
		p := k
		for p < h-1 && !(P[p] >= P[p-1] && P[p] > P[p+1] && (p < 2 || P[p] >= P[p-2]) && (p > h-3 || P[p] >= P[p+2])) {
			p++
		}
		z := p + 1
		for z < h-1 && P[z] > P[z+1] {
			z++
		}
		if p >= h-1 {
			z = h - 1
		}
		u, v := 1., 0.
		if !dat && !(danh && p >= dau) {
			X, Y, M, N := yc[p], yd[p], g[p], hh[p]
			if a[p]*a[p]+b[p]*b[p] >= c[p]*c[p]+d[p]*d[p] {
				X, Y, M, N = ya[p], yb[p], e[p], f[p]
			}
			u, v = X*M+Y*N, Y*M-X*N
			if s := math.Sqrt(u*u + v*v); s > 1e-18 {
				u /= s
				v /= s
			} else {
				u, v = 1, 0
			}
		}
		for j := bd; j <= z; j++ {
			ya[j], yb[j], yc[j], yd[j] = a[j]*u-b[j]*v, a[j]*v+b[j]*u, c[j]*u-d[j]*v, c[j]*v+d[j]*u
		}
		bd, k = z+1, z+1
	}
	for j := bd; j < h; j++ {
		ya[j], yb[j], yc[j], yd[j] = a[j], b[j], c[j], d[j]
	}
	x.xoay = true
}

func (x *NenHat) doTong() {
	P, hz, d, z := x.p, x.hz, tron(180/x.hz), tron(2100/x.hz)
	E := 0.
	for k := d; k < z; k++ {
		E += P[k]
	}
	if E < 1e-7 {
		if x.im0++; x.im0 > 50 {
			x.cr, x.crN, x.Tong, x.Chac = [12]float64{}, 0, -1, 0
		}
		return
	}
	x.im0 = 0
	var n [12]float64
	for k := d; k < z; k++ {
		if P[k] < E*2e-3 || P[k] < P[k-1] || P[k] <= P[k+1] {
			continue
		}
		u, y, w := math.Log(P[k-1]+1e-20), math.Log(P[k]), math.Log(P[k+1]+1e-20)
		m := 69 + 12*math.Log2((float64(k)+.5*(u-w)/(u-2*y+w))*hz/440)
		q := tron(m)
		if l := 1 - 2*math.Abs(m-float64(q)); l > 0 {
			n[((q%12)+12)%12] += l * math.Pow(P[k]/E, .3)
		}
	}
	x.crN++
	k := 1 / float64(min(1400, x.crN))
	for i := range n {
		x.cr[i] += (n[i] - x.cr[i]) * k
	}
	if x.crN < 90 {
		return
	}
	tb, s2, nhat, nhi, ai := 0., 1e-12, -9., -9., -1
	for _, v := range x.cr {
		tb += v / 12
	}
	for _, v := range x.cr {
		s2 += (v - tb) * (v - tb)
	}
	for j := 0; j < 24; j++ {
		hinh, s, v := &thu, 0., 0.
		if j < 12 {
			hinh = &truong
		}
		for i := range x.cr {
			g := hinh[(i-j+24)%12] - 3.208
			s += g * (x.cr[i] - tb)
			v += g * g
		}
		s /= math.Sqrt(s2 * v)
		if j == x.Tong {
			s += .03
		}
		if s > nhat {
			nhat, nhi, ai = s, nhat, j
		} else if s > nhi {
			nhi = s
		}
	}
	x.Tong, x.Chac = ai, kep((nhat-nhi)*8, 0, 1)*kep((nhat-.45)*4, 0, 1)
}

func xoa(v ...[]float64) {
	for _, a := range v {
		clear(a)
	}
}

// Process sửa thẳng trên l, r.
func (x *NenHat) Process(l, r []float64) {
	t := &x.t
	if !x.set {
		return
	}
	chay := t.Bat || x.tron > 0
	if !chay && !t.Nghe {
		x.co = false
		return
	}
	mx, my, bt := len(x.xl)-1, len(x.yl)-1, 1/(x.fs*.03)
	if !t.Bat {
		bt = -bt
	}
	if !x.co {
		xoa(x.xl, x.xr)
		x.co, x.cho, x.dang = true, x.m, false
	}
	dich := math.Pow(2, t.Tong/12)
	for i := range l {
		il, ir := l[i], r[i]
		x.xl[x.ni&mx], x.xr[x.ni&mx] = il, ir
		x.ni++
		if !chay {
			if x.cho--; x.cho <= 0 {
				x.cho = x.m
				x.khung(1, false)
			}
			x.dang = false
			continue
		}
		if !x.dang {
			xoa(x.yl, x.yr)
			x.dang, x.xong, x.rp, x.xoay, x.nap, x.r = true, x.s, float64(x.s-1), false, x.s, dich
		}
		if x.rp+2 >= float64(x.xong) {
			if math.Abs(dich-x.r) < 1e-4 {
				x.r = dich
			} else {
				x.r += (dich - x.r) * .5
			}
			if x.r == 1 {
				x.rp = math.Floor(x.rp + .5)
			}
			x.khung(x.r, true)
		}
		x.rp += x.r
		j := int(x.rp)
		f := x.rp - float64(j)
		if x.nap > 0 {
			x.nap--
			continue
		}
		x.tron = kep(x.tron+bt, 0, 1)
		w := x.tron
		l[i] = il + (doc(x.yl, j, my, f)-il)*w
		r[i] = ir + (doc(x.yr, j, my, f)-ir)*w
	}
}

func doc(y []float64, j, m int, f float64) float64 {
	b := y[j&m]
	if f == 0 {
		return b
	}
	a, c, d := y[(j-1)&m], y[(j+1)&m], y[(j+2)&m]
	return b + .5*f*(c-a+f*(2*a-5*b+4*c-d+f*(3*(b-c)+d-a)))
}
