package dsp

import "math"

/*
Mic karaoke: chép đúng từng bước của lớp Mic trong index.html. Trên Windows mic chạy ngay trong bộ máy, không đi vòng
qua trang giao diện, nên giọng ra loa nhanh hơn nhiều. Sửa bên này thì phải sửa cả bên kia (mic_test.go so từng mẫu).
*/

var (
	giongNguoi = [22]float64{54.4, 57.7, 56.8, 60.2, 60.3, 59, 62.1, 62.1, 60.5, 56.8, 53.7, 53, 52, 48.7, 48.1, 46.8, 45.6, 44.5, 44.3, 43.7, 43.4, 41.3}
	daiGiong   = [7]float64{110, 250, 560, 1400, 3500, 7000, 12000}
	canGiong   = [6]struct {
		t            string
		f, q, lo, hi float64
	}{{"LSC", 210, .7, -5, 2}, {"PK", 370, .9, -5, 2.5}, {"PK", 900, .8, -4, 2.5}, {"PK", 2400, .8, -4, 4.5}, {"PK", 5000, .9, -5, 4}, {"HSC", 8500, .7, -4, 3.5}}
	mocGiong = func() (o [6]float64) {
		for i := range o {
			s := 0.
			for k, v := range giongNguoi {
				f := 100 * math.Pow(2, float64(k)/3)
				lo, hi := f/math.Pow(2, 1./6), f*math.Pow(2, 1./6)
				c := math.Max(0, math.Log2(math.Min(hi, daiGiong[i+1])/math.Max(lo, daiGiong[i]))) * 3
				s += c * math.Pow(10, v/10)
			}
			o[i] = 10 * math.Log10(s)
		}
		return
	}()
	amTruong = [12]bool{true, false, true, false, true, true, false, true, false, true, false, true}
	amThu    = [12]bool{true, false, true, true, false, true, false, true, true, false, true, true}
	kieuBe   = map[string][2]int{"doi": {0, 0}, "tren": {2, 0}, "duoi": {0, -2}, "ba": {2, -2}, "tram": {-12, 0}}
)

// MicP là thông số của mic do giao diện gửi xuống.
type MicP struct {
	To     float64  `json:"to"`
	Hut    float64  `json:"hut"`
	Loc    float64  `json:"loc"`
	Vang   float64  `json:"vang"`
	Am     float64  `json:"am"`
	Sang   float64  `json:"sang"`
	Tre    float64  `json:"tre"`
	Lap    float64  `json:"lap"`
	Phong  float64  `json:"phong"`
	TiNhai float64  `json:"tiNhai"`
	Nen    float64  `json:"nen"`
	Not    float64  `json:"not"`
	Nhac   float64  `json:"nhac"`
	Tu     float64  `json:"tu"`
	Bt     float64  `json:"bt"`
	Pan    float64  `json:"pan"`
	Be     float64  `json:"be"`
	BeKieu string   `json:"beKieu"`
	BeRong *float64 `json:"beRong,omitempty"`
	Nhai   *float64 `json:"nhai,omitempty"`
	Tong   *float64 `json:"tong,omitempty"`
}

// Sua ép mọi thông số về miền an toàn.
func (p *MicP) Sua() {
	k := func(v *float64, a, b float64) {
		if v != nil {
			if !(*v >= a) {
				*v = a
			}
			*v = math.Min(b, *v)
		}
	}
	for _, v := range []*float64{&p.Hut, &p.Loc, &p.Vang, &p.TiNhai, &p.Nen, &p.Not, &p.Be, p.BeRong, p.Nhai} {
		k(v, 0, 1)
	}
	k(&p.To, 0, 8)
	k(&p.Am, -18, 18)
	k(&p.Sang, -18, 18)
	k(&p.Tre, .02, .58)
	k(&p.Lap, 0, .44)
	k(&p.Phong, .2, 6)
	k(&p.Pan, -1, 1)
	k(p.Tong, -1, 23)
}

// MicDo là những gì giao diện cần để vẽ và để tự cân giọng.
type MicDo struct {
	V     float64    `json:"v"`
	Hat   bool       `json:"hat"`
	Hu    float64    `json:"hu"`
	Khoet []float64  `json:"khoet"`
	Vo    int        `json:"vo"`
	Lach  int        `json:"lach"`
	On    float64    `json:"on"`
	Ra    float64    `json:"ra"`
	Gg    [6]float64 `json:"gg"`
	Hoc   int        `json:"hoc"`
	Not   float64    `json:"not"`
	Khe   int        `json:"khe"`
	Hep   bool       `json:"hep"`
	Rm    [4]float64 `json:"rm"`
	Pv    [6]float64 `json:"pv"`
}

type micUng struct {
	f, l   float64
	n, lau int
	co     bool
}
type micKhoet struct {
	f, g, luc float64
	b         biquad
}
type micBe struct {
	ta, ts, r, d, g float64
	tre             int
}

// Mic xử lý từng khung 128 mẫu.
type Mic struct {
	fs                        float64
	N, H                      int
	b                         [256]float64
	xau                       [256]uint8
	i                         int
	ea                        float64
	vo, lach                  int
	cat                       [4]biquad
	dien                      [20]biquad
	du, dk                    [20]float64
	tg                        float64
	u50                       bool
	wa, ws, cs, sn            []float64
	x, re, im                 []float64
	duoi, y                   [128]float64
	P, on, tr, G, muot        []float64
	dem                       int
	nen                       float64
	hat                       int
	cua, cuaT                 float64
	coCuaT                    bool
	phg                       float64
	vet                       [100]float64
	deu, lang, lot            bool
	ung                       []*micUng
	khoet                     []*micKhoet
	phat, hu                  float64
	muc, l                    float64
	co                        bool
	g, ec                     float64
	xi                        biquad
	ex, et                    float64
	mau                       [4]biquad
	lim                       *limiter
	lc                        [2]biquad
	nh                        [2]*delay
	ln                        [2]float64
	truoc                     *delay
	fd                        [8]*delay
	fl, fg                    [8]float64
	nhD                       int
	vol                       float64
	nh0, nh1, nl              float64
	nn                        int
	gd, goo, gg               [6]float64
	gn                        int
	gb                        [6]biquad
	dl                        [2]biquad
	dx                        [512]float64
	di                        int
	dd                        [200]float64
	not, tb, dich, sua, kn    float64
	nb                        [4096]float64
	ni                        int
	tre, tre2, fa, fc, nm, th float64
	im0                       int
	hb                        [4096]float64
	hi, ze, zd, zc            int
	lap                       bool
	lt                        int
	l0                        float64
	khe                       int
	dc                        float64
	nd                        int
	hep                       bool
	bb                        [8192]float64
	bo                        [2][8192]float64
	bi                        int
	bv                        [2]micBe
	bm                        float64
	rm                        [4]float64
	emu                       float64
	coEmu                     bool
	nmL, kh                   float64
	coNmL, coKh               bool
	nmLuc                     int
	vao, dinh                 float64
	p                         MicP
}

const micXa = 1 << 60

func micLam(v float64) int { return int(math.Floor(v + .5)) }

func NewMic(fs float64) *Mic {
	N := 1024
	if fs > 60000 {
		N = 2048
	}
	const M = 128
	B := func(t string, f, q float64) biquad { return biquad{k: coef(t, f, 0, q, fs)} }
	H := N/2 + 1
	v := func(n int, x float64) []float64 {
		o := make([]float64, n)
		for i := range o {
			o[i] = x
		}
		return o
	}
	m := &Mic{fs: fs, N: N, H: H, ea: .001, wa: v(N, 0), ws: v(2*M, 0), cs: v(N/2, 0), sn: v(N/2, 0), x: v(N, 0), re: v(N, 0), im: v(N, 0),
		P: v(H, 0), on: v(H, 1e-9), tr: v(H, 1), G: v(H, 1), muot: v(H, 1e-9), nen: -60, cua: 1, phg: -9, muc: -30, l: -99, g: 1,
		nh0: 1, nh1: 1, tre: 24, lt: 240, zd: -1, zc: micXa}
	m.cat = [4]biquad{B("HPQ", 70, .541), B("HPQ", 70, 1.307), B("LPQ", 13500, .541), B("LPQ", 13500, 1.307)}
	for k := range m.dien {
		f := 50 * float64(k+1)
		m.dien[k] = B("BPQ", f, f/(.7+.25*float64(k+1)))
	}
	for n := range m.wa {
		if n < N-M {
			m.wa[n] = math.Sin(math.Pi * (float64(n) + .5) / float64(2*(N-M)))
		} else {
			m.wa[n] = math.Cos(math.Pi * (float64(n-N+M) + .5) / (2 * M))
		}
	}
	for n := range m.ws {
		s := math.Sin(math.Pi * (float64(n) + .5) / (2 * M))
		m.ws[n] = s * s / m.wa[N-2*M+n]
	}
	for k := range m.cs {
		m.cs[k], m.sn[k] = math.Cos(2*math.Pi*float64(k)/float64(N)), math.Sin(2*math.Pi*float64(k)/float64(N))
	}
	m.xi = B("BPQ", 6800, .9)
	for i := range m.mau {
		m.mau[i].k = coefs{1}
	}
	for i := range m.gb {
		m.gb[i].k = coefs{1}
	}
	m.lim = newLimiterNhin(fs, .89, .0015)
	m.lc = [2]biquad{B("HPQ", 260, .7), B("LPQ", 5200, .7)}
	m.nh = [2]*delay{newDelay(fs * .6), newDelay(fs * .6)}
	m.truoc = newDelay(fs * .022)
	for i, t := range [8]float64{29.7, 37.1, 41.1, 43.7, 53.3, 59.9, 67.3, 73.1} {
		m.fd[i] = newDelay(fs * t / 1000)
	}
	m.dl = [2]biquad{B("LPQ", 1500, .541), B("LPQ", 1500, 1.307)}
	m.kn = float64(micLam(fs / 150))
	for j, t := range [2]float64{.011, .019} {
		m.bv[j] = micBe{r: 1, d: 1, tre: micLam(fs * t)}
	}
	m.Set(MicP{To: 1, Hut: .5, Loc: .6, Vang: .4, Am: 1, Sang: 2.5, Tre: .21, Lap: .3, Phong: 1.6, TiNhai: .5, Nen: .6})
	return m
}

// Diu để giọng vào nhỏ rồi to dần lúc mới mở, khỏi hú bất ngờ.
func (m *Mic) Diu() { m.phat = 9 }

// Nhac báo độ to (dB) của nhạc đang ra loa.
func (m *Mic) Nhac(v float64, co bool) {
	if co {
		t := -99.
		if m.coNmL {
			t = m.nmL
		}
		m.nmL = math.Max(v, t-3)
	}
	m.coNmL, m.nmLuc = co, m.dem
}

func (m *Mic) Set(p MicP) {
	m.p = p
	hs := p.Sang
	if p.Bt != 0 {
		hs = math.Min(0, p.Sang)
	}
	m.mau[0].k = coef("LSC", 170, p.Am, .7, m.fs)
	m.mau[1].k = coef("PK", 320, -2, 1, m.fs)
	m.mau[2].k = coef("PK", 3200, p.Sang*.8, .8, m.fs)
	m.mau[3].k = coef("HSC", 9000, hs, .7, m.fs)
	m.nhD = micLam(math.Min(.58, p.Tre) * m.fs)
	for i, d := range m.fd {
		m.fg[i] = math.Pow(10, -3*float64(len(d.b))/m.fs/p.Phong)
	}
}

func (m *Mic) fft() {
	N, re, im := m.N, m.re, m.im
	for i, j := 1, 0; i < N; i++ {
		b := N >> 1
		for ; j&b != 0; b >>= 1 {
			j ^= b
		}
		j ^= b
		if i < j {
			re[i], re[j], im[i], im[j] = re[j], re[i], im[j], im[i]
		}
	}
	for L := 2; L <= N; L <<= 1 {
		h, st := L>>1, N/L
		for i := 0; i < N; i += L {
			for k := 0; k < h; k++ {
				c, s, a := m.cs[k*st], -m.sn[k*st], i+k
				b := a + h
				u, v := re[b]*c-im[b]*s, re[b]*s+im[b]*c
				re[b], im[b] = re[a]-u, im[a]-v
				re[a] += u
				im[a] += v
			}
		}
	}
}

func (m *Mic) nangDau(e float64) {
	p := &m.p
	if !(m.th > .5) || m.lot || e < m.nen+9 || e < -72 || p.Nhac != 0 && !(m.coNmL && m.nmL > -99) {
		return
	}
	r := e - 20*math.Log10(m.nh1)
	if m.nn++; m.nn == 1 {
		m.nl = r
	} else {
		k := .001
		if r > m.nl {
			if k = .08; m.nn-1 < 75 {
				k = .4
			}
		} else if r > m.nl-12 {
			k = .01
		}
		m.nl += (r - m.nl) * k
	}
	if m.nn != 75 && m.nn%300 != 0 {
		return
	}
	muon := 0.
	if !(m.nl > -36) {
		muon = math.Min(36, -27-m.nl) * math.Min(1, 1.6*p.Hut)
	}
	d := muon - 20*math.Log10(m.nh1)
	if math.Abs(d) < 5 {
		return
	}
	g := math.Pow(10, d/20)
	q := g * g
	m.nh1 *= g
	m.nen += d
	m.emu += d
	if d < 0 {
		m.muc += d
	}
	if m.coKh {
		m.kh += d
	}
	for k := range m.on {
		m.on[k] *= q
		m.muot[k] *= q
	}
	for k := range m.vet {
		if m.vet[k] != 0 {
			m.vet[k] += d
		}
	}
}

func (m *Mic) va(v float64) float64 {
	b, w, i := &m.b, &m.xau, m.i
	a1, a2 := b[(i-1)&255], b[(i-2)&255]
	e, mm := math.Abs(v-2*a1+a2), math.Abs(v)
	b[i&255], w[i&255] = v, 0
	if mm > .985 || mm > .3 && math.Abs(v-a1) < 2e-5 && math.Abs(a1-a2) < 2e-5 {
		w[i&255], w[(i-1)&255] = 1, 1
		m.vo++
	} else if e > 14*m.ea && e > .03 {
		w[i&255], w[(i-1)&255], w[(i-2)&255] = 2, 2, 2
	}
	m.ea += (math.Min(e, 6*m.ea+1e-4) - m.ea) * .004
	m.i++
	s := i - 64
	if s > 3 && w[s&255] != 0 && w[(s-1)&255] == 0 {
		z := s
		for z < i-3 && (w[z&255] != 0 || w[(z+1)&255] != 0) {
			z++
		}
		if z < i-3 {
			n := z - s + 1
			p, q := b[(s-1)&255], b[z&255]
			dp, dq := (p-b[(s-2)&255])*float64(n), (b[(z+1)&255]-q)*float64(n)
			la, tr := w[s&255] == 2, 2*math.Max(math.Max(math.Abs(p), math.Abs(q)), .01)
			if la {
				m.lach++
			}
			if !la || n < 34 {
				for j := s; j < z; j++ {
					t := float64(j-s+1) / float64(n)
					t2 := t * t
					t3 := t2 * t
					y := (2*t3-3*t2+1)*p + (t3-2*t2+t)*dp + (3*t2-2*t3)*q + (t3-t2)*dq
					if la {
						y = p + (q-p)*t
					}
					b[j&255] = math.Max(-tr, math.Min(tr, y))
				}
			}
		}
		for j := s; j < z; j++ {
			w[j&255] = 0
		}
	}
	return b[s&255]
}

func (m *Mic) lapKhe(v, s float64) float64 {
	h, i := &m.hb, m.hi
	m.hi++
	n := i - 63
	if math.Abs(v) > 3e-5 {
		if m.ze >= 20 {
			m.zc = i
		}
		m.ze = 0
	} else if m.ze++; m.ze == 20 {
		m.zc = micXa
		if i-19 > m.zd+64 {
			m.zd = i - 19
		}
	}
	if n == m.zd {
		a, b := 1e-12, 1e-12
		for k := 1; k <= 1440; k++ {
			e := h[(n-k)&4095] * h[(n-k)&4095]
			b += e
			if k <= 480 {
				a += e
			}
		}
		if m.lap = a > 4.8e-4 && a > .12*b; m.lap {
			tot := -1.
			m.khe++
			for L := 140; L < 900; L += 2 {
				c, e := 0., 1e-12
				for k := 1; k <= 256; k += 3 {
					x := h[(n-k-L)&4095]
					c += x * h[(n-k)&4095]
					e += x * x
				}
				if c /= math.Sqrt(e); c > tot {
					tot, m.lt = c, L
				}
			}
			m.l0 = h[(n-1)&4095] - h[(n-1-m.lt)&4095]
		}
	}
	if m.lap {
		q, w := float64(n-m.zd), 1.
		if n >= m.zc {
			w = 1 - float64(n-m.zc+1)/96
		}
		if w <= 0 {
			m.lap = false
		} else {
			s += ((h[(n-m.lt)&4095]+m.l0*math.Max(0, 1-q/32))*math.Max(0, math.Min(1, (.06-q/m.fs)/.045)) - s) * w
		}
	}
	h[n&4095] = s
	return s
}

func (m *Mic) timHu() {
	P, hz := m.P, m.fs/float64(m.N)
	dB := func(v float64) float64 { return 10 * math.Log10(v+1e-20) }
	z := min(m.H-8, micLam(13500/hz))
	type moi struct {
		f, l float64
		tron bool
	}
	var ms []moi
	for k := micLam(140 / hz); k < z; k++ {
		p := P[k]
		if p < 1e-7 || p < P[k-1] || p < P[k+1] {
			continue
		}
		if k >= 5 && p < 60*math.Max(math.Min(math.Min(P[k-3], P[k-4]), P[k-5]), math.Min(math.Min(P[k+3], P[k+4]), P[k+5])) {
			continue
		}
		gan := func(x float64) float64 {
			if c := micLam(x); c > 1 && c < m.H-1 {
				return math.Max(math.Max(P[c-1], P[c]), P[c+1])
			}
			return 0
		}
		kf := float64(k)
		mx := math.Max(gan(2*kf), gan(3*kf))
		if kf*hz > 280 {
			mx = math.Max(mx, math.Max(gan(kf/2), gan(kf*1.5)))
		}
		if kf*hz > 420 {
			mx = math.Max(mx, gan(kf/3))
		}
		tron := p >= 200*mx
		if !tron && kf*hz < 700 {
			continue
		}
		a, c, d := dB(P[k-1]), dB(p), dB(P[k+1])
		ms = append(ms, moi{kf + .5*(a-d)/(a-2*c+d), c, tron})
	}
	for _, u := range m.ung {
		u.co = false
	}
	for _, x := range ms {
		var u *micUng
		for _, v := range m.ung {
			if math.Abs(v.f-x.f) < .25 {
				u = v
				break
			}
		}
		if u == nil {
			m.ung = append(m.ung, &micUng{f: x.f, l: x.l, n: 1, co: true})
			continue
		}
		if x.tron {
			u.n++
		}
		if math.Abs(u.f-x.f) < .08 {
			u.lau++
		} else {
			u.lau = 0
		}
		u.f += (x.f - u.f) * .2
		u.co = true
		if x.l < u.l-4 {
			u.n -= 2
		}
		u.l = math.Max(x.l, u.l-.2)
	}
	giu := m.ung[:0]
	for _, u := range m.ung {
		if !u.co {
			if u.n -= 3; u.n <= 0 {
				continue
			}
		}
		giu = append(giu, u)
	}
	if len(giu) > 24 {
		giu = giu[len(giu)-24:]
	}
	m.ung = giu
	for _, u := range m.ung {
		if u.n >= 14 || u.lau > 60 {
			u.n, u.lau = 5, 30
			m.dat(u.f * hz)
		}
	}
}

func (m *Mic) dat(f float64) {
	m.hu, m.phat = 1, math.Min(12, m.phat+4)
	var c *micKhoet
	for _, x := range m.khoet {
		if math.Abs(x.f/f-1) < .025 {
			c = x
			break
		}
	}
	if c == nil {
		if len(m.khoet) > 11 {
			m.khoet = m.khoet[1:]
		}
		c = &micKhoet{f: f}
		m.khoet = append(m.khoet, c)
	}
	c.f += (f - c.f) * .5
	c.g = math.Max(-30, c.g-9)
	c.luc = 0
	q := 12.
	if c.g < -20 {
		q = 7
	}
	c.b.k = coef("PK", c.f, c.g, q, m.fs)
}

func (m *Mic) khung() {
	const M = 128
	N, x, re, im, P, on, G, tr, H, y := m.N, m.x, m.re, m.im, m.P, m.on, m.G, m.tr, m.H, &m.y
	loc, dt, hz := m.p.Loc, M/m.fs, m.fs/float64(N)
	copy(x, x[M:])
	copy(x[N-M:], y[:])
	for i := range re {
		re[i], im[i] = x[i]*m.wa[i], 0
	}
	m.fft()
	E, c, a0, a1 := 0., 4/float64(N)/float64(N), micLam(180/hz), micLam(7000/hz)
	for k := range P {
		P[k] = (re[k]*re[k] + im[k]*im[k]) * c
		if k >= a0 && k <= a1 {
			E += P[k]
		}
	}
	if m.dem++; m.dem%4 == 0 {
		m.timHu()
	}
	e, U := 10*math.Log10(E+1e-12), m.muot
	if !m.coEmu {
		m.emu, m.coEmu = e, true
	}
	m.emu += (e - m.emu) * .1
	ku := 1 - math.Exp(-dt/.09)
	for k := range U {
		U[k] += (P[k] - U[k]) * ku
	}
	if m.dem%4 == 0 {
		t, n := 0., 0.
		for k := a0 + 6; k < micLam(4000/hz); k += 12 {
			mm, g := 1e-14, 0.
			for j := -6; j < 6; j++ {
				mm += U[k+j] / 12
				g += math.Log10(U[k+j]+1e-14) / 12
			}
			t += 10 * (g - math.Log10(mm))
			n++
		}
		m.phg += (t/n - m.phg) * .12
		m.vet[m.dem/4%100] = m.emu
		lo, hi := 0., -200.
		for _, v := range m.vet {
			lo, hi = math.Min(lo, v), math.Max(hi, v)
		}
		s := 0.
		for _, v := range m.du {
			s += v
		}
		m.u50 = s > .5*m.tg
		m.deu = m.dem > 400 && hi-lo < 3.5 && (m.phg > -1.3 && m.th < .3 || m.u50)
	}
	if m.dem < 9 {
		m.nen = math.Min(e, -60)
	}
	if e < m.nen {
		m.nen += (e - m.nen) * .12
	} else {
		k := 1.
		if m.deu {
			k = 90
		}
		m.nen += math.Min(e-m.nen, k*dt)
	}
	giong := m.th > .5 && !m.u50
	m.lang = e < m.nen+6 && !giong
	if m.lang {
		t := .3
		if m.dem < 1500 {
			t = .1
		}
		k0 := 1 - math.Exp(-dt/t)
		for k := range on {
			on[k] += (P[k] - on[k]) * k0
		}
	}
	d9 := 9.
	if giong {
		d9 = 3
	}
	m.co = e > m.nen+d9 && e > -68
	if m.co && m.l > m.muc-20 {
		m.hat = micLam(.28 / dt)
	} else {
		m.hat = max(0, m.hat-1)
	}
	if m.lot = false; m.coNmL && m.nmL > -50 && m.dem-m.nmLuc < 150 {
		d := m.emu - m.nmL
		if !m.coKh {
			m.kh, m.coKh = d, true
		}
		if d < m.kh {
			m.kh += (d - m.kh) * .02
		} else {
			m.kh += math.Min(d-m.kh, 1.5*dt)
		}
		if m.lot = m.emu < m.nmL+m.kh+5 && m.l < m.muc-8; m.lot {
			m.hat = min(m.hat, micLam(.12/dt))
		}
	}
	m.nangDau(e)
	day, du := math.Pow(10, -(6+18*loc)/20), 1+1.2*loc
	for k := range G {
		ga := P[k] / (on[k]*du + 1e-15)
		xi := .97*tr[k] + .03*math.Max(0, ga-1)
		g := math.Max(day, xi/(1+xi))
		G[k] = g
		tr[k] = math.Min(1e4, g*g*ga)
	}
	mo := 1.
	if m.hat == 0 && loc != 0 {
		mo = 14
		if m.lot {
			mo = 24
		}
		mo = math.Pow(10, -mo*loc/20)
	}
	if mo > m.cua {
		m.cua += (mo - m.cua) * .6
	} else {
		m.cua += (mo - m.cua) * .02
	}
	cu := m.cua
	if loc != 0 {
		t := G[0]
		for k := 0; k < H; k++ {
			s := G[k]
			if k < H-1 {
				s = G[k+1]
			}
			g := t*.25 + G[k]*.5 + s*.25
			t = G[k]
			re[k] *= g
			im[k] *= g
		}
	}
	for k := 0; k < H; k++ {
		im[k] = -im[k]
	}
	for k := 1; k < N/2; k++ {
		re[N-k], im[N-k] = re[k], -im[k]
	}
	m.fft()
	if !m.coCuaT {
		m.cuaT, m.coCuaT = cu, true
	}
	c1 := (cu + m.cuaT) / 2 / float64(N)
	m.cuaT = cu
	for i := range y {
		y[i] = (m.duoi[i] + re[N-2*M+i]*m.ws[i]) * c1
		m.duoi[i] = re[N-M+i] * m.ws[M+i]
	}
}

func (m *Mic) canGiong() {
	P, on, hz := m.P, m.on, m.fs/float64(m.N)
	tu := m.p.Tu != 0
	if tu && m.hat > 0 && m.l > m.muc-10 {
		m.gn++
		k := 1 / math.Min(1100, float64(m.gn))
		for i := range m.gd {
			s, o := 0., 0.
			for b := micLam(daiGiong[i] / hz); float64(b) < daiGiong[i+1]/hz; b++ {
				s += math.Max(0, P[b]-on[b])
				o += on[b]
			}
			m.gd[i] += (s - m.gd[i]) * k
			m.goo[i] += (o - m.goo[i]) * k
		}
	}
	if m.hat > 0 && m.dem%4 == 0 {
		a, b := 0., 0.
		for k := micLam(3000 / hz); float64(k) < 6500/hz; k++ {
			a += P[k]
		}
		for k := micLam(9000 / hz); float64(k) < 11500/hz; k++ {
			b += P[k]
		}
		m.nd++
		m.dc += (10*math.Log10((b+1e-14)/(a+1e-14)) - m.dc) / math.Min(300, float64(m.nd))
		m.hep = m.nd > 80 && m.dc < -42
	}
	if m.dem%24 != 0 {
		return
	}
	var x [6]float64
	for i, v := range m.gd {
		x[i] = 10*math.Log10(v+1e-14) - mocGiong[i]
	}
	mm, a := (x[1]+x[2]+x[3])/3, 1-math.Exp(-24*128/m.fs/.8)
	for i, q := range canGiong {
		d, g := mm-x[i], 0.
		if tu && m.gn >= 280 {
			g = math.Copysign(math.Max(0, math.Abs(d)-2), d)
			g = math.Max(q.lo, math.Min(q.hi, g*.55))
		}
		if g > 0 {
			g *= math.Max(0, math.Min(1, m.gd[i]/(m.goo[i]+1e-14)/3-.3))
			if d > 22 || i == 0 && m.not > 57 || i > 4 && m.p.Bt != 0 {
				g = 0
			}
		}
		c := m.gg[i]
		if n := c + (g-c)*a; math.Abs(n-c) > .005 {
			m.gg[i] = n
			m.gb[i].k = coef(q.t, q.f, n, q.q, m.fs)
		}
	}
}

func (m *Mic) tong() (int, *[12]bool) {
	if m.p.Tong == nil || !(*m.p.Tong >= 0) {
		return 0, nil
	}
	t := int(*m.p.Tong)
	if t < 12 {
		return t, &amTruong
	}
	return t, &amThu
}

func (m *Mic) gan(n float64) float64 {
	t, A := m.tong()
	if A == nil {
		return math.Floor(n + .5)
	}
	b, e := 0, 99.
	for k := int(math.Floor(n)) - 2; float64(k) <= n+3; k++ {
		if A[((k-t)%12+12)%12] {
			if d := math.Abs(float64(k) - n); d < e {
				e, b = d, k
			}
		}
	}
	return float64(b)
}

func (m *Mic) quang(buoc int) int {
	goc := int(m.gan(m.tb))
	t, A := m.tong()
	if A == nil {
		return 0
	}
	k, c, d := goc, buoc, 1
	if c < 0 {
		c, d = -c, -1
	}
	for c != 0 {
		k += d
		if j := ((k-t)%12 + 12) % 12; A[j] && !(t >= 12 && j == 11) {
			c--
		}
	}
	return k - goc
}

func (m *Mic) beHat(s float64) (ra [2]float64) {
	n, hat, T := m.bi, m.not > 0 && m.th > .3, 240.
	m.bi++
	if hat {
		T = math.Max(40, math.Min(640, m.kn))
	}
	m.bb[n&8191] = s
	nf := float64(n)
	for j := range m.bv {
		v, o := &m.bv[j], &m.bo[j]
		d, g := 1., .45
		if hat {
			d, g = v.d, 1
		}
		v.r += (d - v.r) * .0012
		v.g += (g - v.g) * .002
		if nf >= v.ts {
			dich := nf - float64(v.tre) - T
			if math.Abs(dich-v.ta) > 4*T {
				v.ta = dich
			}
			for v.ta+T*.5 < dich {
				v.ta += T
			}
			for v.ta-T*.5 > dich {
				v.ta -= T
			}
			a := int(math.Floor(v.ta))
			f, L, w := v.ta-float64(a), micLam(T), v.g/v.r
			for q := -L; q < L; q++ {
				x, y := m.bb[(a+q)&8191], m.bb[(a+q+1)&8191]
				o[(n+q+L)&8191] += (x + (y-x)*f) * (.5 + .5*math.Cos(math.Pi*float64(q)/float64(L))) * w
			}
			v.ts = math.Max(nf+1, v.ts+T/v.r)
			if v.ts < nf-T {
				v.ts = nf + T/v.r
			}
		}
		ra[j] = o[n&8191]
		o[n&8191] = 0
	}
	return
}

func (m *Mic) phoGiong() (a [6]float64) {
	hz, t := m.fs/float64(m.N), 1e-14
	for i := range a {
		for b := micLam(daiGiong[i] / hz); float64(b) < daiGiong[i+1]/hz; b++ {
			a[i] += math.Max(0, m.P[b]-m.on[b])
		}
		t += a[i]
	}
	for i := range a {
		a[i] /= t
	}
	return
}

func (m *Mic) doNot() float64 {
	const W = 256
	x, d, f := &m.dx, &m.dd, m.fs/4
	lo, hi, o := int(math.Floor(f/950)), min(198, int(math.Ceil(f/75))), m.di
	s := 512 - W - hi - 1
	t, e, c := 0., 0., 0
	for i := 0; i < W; i++ {
		v := x[(o+s+hi+i)&511]
		e += v * v
	}
	if e/W < 1e-7 {
		return 0
	}
	for k := 1; k <= hi; k++ {
		q := 0.
		for i := 0; i < W; i += 2 {
			v := x[(o+s+hi+i)&511] - x[(o+s+hi+i-k)&511]
			q += v * v
		}
		t += q
		d[k] = q * float64(k) / (t + 1e-12)
		if k > lo+1 && d[k-1] < .14 && d[k] > d[k-1] {
			c = k - 1
			break
		}
	}
	if c <= lo {
		return 0
	}
	a, b, g := d[c-1], d[c], d[c+1]
	u, v := a-2*b+g, 0.
	if u > 1e-9 {
		v = .5 * (a - g) / u
	}
	return f / (float64(c) + v)
}

func (m *Mic) doc(z float64) float64 {
	q := float64(m.ni) - z
	j := int(math.Floor(q))
	t, n := q-float64(j), &m.nb
	a, b, c, e := n[(j-1)&4095], n[j&4095], n[(j+1)&4095], n[(j+2)&4095]
	return b + .5*t*(c-a+t*(2*a-5*b+4*c-e+t*(3*(b-c)+e-a)))
}

func (m *Mic) chinhNot() {
	const M = 128
	y, k, dt := &m.y, m.p.Not, 2*M/m.fs
	for i := range y {
		s := m.dl[1].run(m.dl[0].run(y[i]))
		if i&3 == 0 {
			m.dx[m.di] = s
			m.di = (m.di + 1) & 511
		}
	}
	if m.dem&1 != 0 {
		f, d, c := m.doNot(), 0., 0.
		if f != 0 {
			c = 1
		}
		m.th += (c - m.th) * .02
		if f != 0 && m.hat > 0 {
			n, t := 69+12*math.Log2(f/440), .12
			if k > .7 {
				t = .12 - .11*(k-.7)/.3
			}
			m.kn = m.fs / f
			if m.not == 0 || math.Abs(n-m.tb) > .8 {
				m.tb, m.dich = n, m.gan(n)
			}
			m.tb += (n - m.tb) * (1 - math.Exp(-dt/t))
			m.not = n
			if math.Abs(m.tb-m.dich) > .6 {
				if g := m.gan(m.tb); math.Abs(m.tb-g) < math.Abs(m.tb-m.dich)-.2 {
					m.dich = g
				}
			}
			e := m.dich - m.tb
			d = k * math.Copysign(math.Max(0, math.Abs(e)-.05*(1-k)), e)
			m.im0 = 0
		} else if m.im0++; m.im0 > 20 {
			m.not = 0
		}
		t := .03
		if k > .7 {
			t = .012
		}
		m.sua += (d - m.sua) * (1 - math.Exp(-dt/t))
	}
	if k == 0 && m.nm == 0 {
		return
	}
	r, T := 1-math.Pow(2, m.sua/12), m.kn
	C := math.Min(256, T)
	for i := range y {
		m.ni++
		m.nb[m.ni&4095] = y[i]
		m.tre += r
		m.tre2 += r
		if m.fa <= 0 && (m.tre < 20 || m.tre > 24+T+40) {
			m.tre2 = m.tre
			if m.tre < 20 {
				m.tre += T
			} else {
				m.tre -= T
			}
			m.fa, m.fc = C, C
		}
		s := m.doc(math.Max(2, m.tre))
		if m.fa > 0 {
			s += (m.doc(math.Max(2, m.tre2)) - s) * (m.fa / m.fc)
			m.fa--
		}
		b := -1.
		if k != 0 {
			b = 1
		}
		m.nm = math.Max(0, math.Min(1, m.nm+b/400))
		y[i] += (s - y[i]) * m.nm
	}
}

// Block nhận 128 mẫu từ mic (v), trả tiếng ra hai bên loa.
func (m *Mic) Block(v, L, R []float64) {
	const M = 128
	y, p, fs := &m.y, &m.p, m.fs
	dt, n0, n1, vao := M/fs, m.nh0, m.nh1, 0.
	for i := range y {
		s := v[i]
		vao = math.Max(vao, math.Abs(s))
		s = m.lapKhe(s, m.va(s)) * (n0 + (n1-n0)*float64(i)/M)
		for c := range m.cat {
			s = m.cat[c].run(s)
		}
		m.tg += (s*s - m.tg) * .0002
		if p.Loc != 0 {
			for k := range m.dien {
				u := m.dien[k].run(s)
				m.du[k] += (u*u - m.du[k]) * .0002
				s -= u * m.dk[k]
			}
		}
		for _, c := range m.khoet {
			s = c.b.run(s)
		}
		y[i] = s
	}
	m.nh0 = m.nh1
	m.khung()
	if m.lang && m.hat == 0 || m.deu && m.u50 {
		for k := range m.dk {
			d := 0.
			if m.du[k] > 3e-8 {
				d = 1
			}
			m.dk[k] += (d - m.dk[k]) * .012
		}
	}
	m.canGiong()
	m.chinhNot()
	q := 1e-12
	for _, s := range y {
		q += s * s
	}
	l, nhac := 10*math.Log10(q/M), p.Nhac != 0
	if m.co && l > -62 && !m.lot {
		t := 14.
		if l > m.muc {
			t = .12
		} else if m.hat > 0 {
			if t = 2.2; nhac {
				t = 9
			}
		}
		m.muc += (l - m.muc) * (1 - math.Exp(-dt/t))
	}
	if l > m.l {
		m.l = l
	} else {
		m.l += (l - m.l) * .1
	}
	m.phat = math.Max(0, m.phat-1.5*dt)
	m.hu *= math.Exp(-dt / 2.5)
	for _, c := range m.khoet {
		if c.luc += dt; c.luc > 40 && c.g < 0 {
			c.luc, c.g = 25, math.Min(0, c.g+3)
			c.b.k = coef("PK", c.f, c.g, 12, fs)
		}
	}
	tran := 4 + 22*p.Hut
	if nhac {
		tran = 2 + 14*p.Hut
	}
	dich, g0 := math.Pow(10, (math.Max(-32, math.Min(tran, -21-m.muc))-m.phat)/20), m.g
	if dich < m.g {
		m.g += (dich - m.g) * .2
	} else {
		m.g += (dich - m.g) * .02
	}
	ka, kr, kx := 1-math.Exp(-1/(fs*.004)), 1-math.Exp(-1/(fs*.11)), 1-math.Exp(-1/(fs*.003))
	const nguong = .01 * .6
	mu, wn, wp := .5*(1/(1+2.6*p.Nen)-1), p.Vang*p.TiNhai, .5*p.Vang
	if p.Nhai != nil {
		wn = *p.Nhai
	}
	wn *= .75
	pl, pr, be, br := math.Min(1, 1-p.Pan), math.Min(1, 1+p.Pan), p.Be, 1.
	if p.BeRong != nil {
		br = *p.BeRong
	}
	const kr2 = .0004
	F, rm, nh := &m.fl, &m.rm, &m.nh
	if be != 0 || m.bm > 1e-4 {
		bk, ok := kieuBe[p.BeKieu]
		if !ok {
			bk = kieuBe["doi"]
		}
		for j := range m.bv {
			c, n := bk[j], 0.
			if c == 12 || c == -12 {
				n = float64(c)
			} else if c != 0 {
				n = float64(m.quang(c))
			}
			if n == 0 {
				if n = .07; j == 1 {
					n = -.09
				}
			}
			m.bv[j].d = math.Pow(2, n/12)
		}
	}
	B, lo := len(nh[0].b), .5-.5*br
	for i := range y {
		s := y[i] * (g0 + (m.g-g0)*float64(i)/M)
		e := s * s
		if e > m.ec {
			m.ec += (e - m.ec) * ka
		} else {
			m.ec += (e - m.ec) * kr
		}
		if m.ec > nguong {
			s *= math.Pow(m.ec/nguong, mu)
		}
		s *= 1.6 + 1.1*p.Nen
		x := m.xi.run(s)
		m.ex += (x*x - m.ex) * kx
		m.et += (s*s - m.et) * kx
		if ti := m.ex / (m.et + 1e-9); ti > .22 {
			s -= x * math.Min(.65, (ti-.22)*1.6)
		}
		for c := range m.gb {
			s = m.gb[c].run(s)
		}
		for c := range m.mau {
			s = m.mau[c].run(s)
		}
		m.vol += (p.To - m.vol) * .0008
		s *= m.vol
		b0, b1 := 0., 0.
		if be != 0 || m.bm > 1e-4 {
			ra := m.beHat(s)
			m.bm += (be - m.bm) * .001
			b0, b1 = ra[0]*m.bm, ra[1]*m.bm
		}
		w := m.lc[1].run(m.lc[0].run(s + .6*(b0+b1)))
		r := (nh[0].i - m.nhD + 2*B) % B
		el, er := nh[0].b[r], nh[1].b[r]
		m.ln[0] += (er - m.ln[0]) * .35
		m.ln[1] += (el - m.ln[1]) * .35
		nh[0].push(w + m.ln[0]*p.Lap)
		nh[1].push(m.ln[1] * (.55 + p.Lap))
		vt, sum := m.truoc.run(w+.3*(el+er)), 0.
		for j := range F {
			F[j] += (m.fd[j].peek() - F[j]) * .55
			sum += F[j]
		}
		sum *= .25
		for j := range F {
			u := vt
			if j&1 != 0 {
				u = -vt
			}
			m.fd[j].push((F[j]-sum)*m.fg[j] + u*.35)
		}
		vl, vr := F[0]+F[2]-F[4]+F[6], F[1]-F[3]+F[5]+F[7]
		o0 := s*pl + b0*(1-lo) + b1*lo + wn*el + wp*vl
		o1 := s*pr + b1*(1-lo) + b0*lo + wn*er + wp*vr
		rm[0] += (s*s - rm[0]) * kr2
		rm[1] += ((b0*b0+b1*b1)*.5 - rm[1]) * kr2
		rm[2] += (wn*wn*(el*el+er*er)*.5 - rm[2]) * kr2
		rm[3] += (wp*wp*(vl*vl+vr*vr)*.5 - rm[3]) * kr2
		o0, o1 = m.lim.run(o0, o1)
		m.dinh = math.Max(m.dinh, math.Max(math.Abs(o0), math.Abs(o1)))
		L[i], R[i] = o0, o1
	}
	m.vao = math.Max(vao, m.vao*.97)
}

// Do trả số đo và xóa các bộ đếm.
func (m *Mic) Do() MicDo {
	d := MicDo{V: m.vao, Hat: m.hat > 0, Hu: m.hu, Khoet: []float64{}, Vo: m.vo, Lach: m.lach, On: m.nen, Ra: m.dinh, Gg: m.gg, Hoc: m.gn, Not: m.not, Khe: m.khe, Hep: m.hep, Rm: m.rm, Pv: m.phoGiong()}
	for _, c := range m.khoet {
		if c.g < -3 {
			d.Khoet = append(d.Khoet, math.Floor(c.f+.5))
		}
	}
	m.vo, m.lach, m.dinh, m.khe = 0, 0, 0, 0
	return d
}

// Tre là độ trễ của riêng phần xử lý, tính bằng mẫu.
func (m *Mic) Tre() int { return 64 + 128 + m.lim.n }
