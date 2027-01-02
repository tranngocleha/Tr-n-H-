// Package dsp là bản Go của bộ xử lý trong index.html (<script id="dsp">). Sửa bên này thì phải sửa bên kia;
// dsp_test.go đối chiếu hai bản với nhau.
package dsp

import "math"

const (
	Vol = iota
	Pre
	Sub
	Bass
	Deep
	Virt
	Voice
	Treble
	Width
	Feed
	Room
	Level
	Amp  // hệ số khuếch đại, 1 = giữ nguyên
	Mega // Siêu bass 0..1
	Auto // 1 = tự cân theo bài
	Tl   // độ lệch riêng của thể loại: trầm
	Tp   // hiện diện
	Ta   // sáng
	Punch
	Air
	Vom    // vòm rạp phim
	Thoai  // nâng thoại khi có người nói
	Rung   // nhấn cảnh nổ, va đập
	Phim   // 1 = đang xem phim: dải giữa không nhỏ hơn bản gốc
	Tiet   // nâng chi tiết nhỏ
	Tach   // bớt giọng ca sĩ để hát đè
	Thoang // 1 = nhường độ to để trống và bass không bị bóp
	Eq0
	on       = Eq0 + 10
	smallAmt = on + 1
	soft     = on + 2
	hug      = on + 3
	gan      = on + 4 // hai loa đặt gần nhau cỡ nào
	count    = on + 5
)

var Names = []string{"vol", "pre", "sub", "bass", "deep", "virt", "voice", "treble", "width", "feed", "room", "level", "amp", "mega", "auto", "tl", "tp", "ta", "punch", "air", "vom", "thoai", "rung", "phim", "tiet", "tach", "thoang",
	"eq0", "eq1", "eq2", "eq3", "eq4", "eq5", "eq6", "eq7", "eq8", "eq9"}

// Params là thông số do giao diện gửi xuống.
type Params struct {
	Mode   string
	Bypass bool
	Cut    float64 // loa nhỏ phát rõ từ khoảng bao nhiêu Hz, 0 = chưa đo
	V      [Eq0 + 10]float64
}

var eqF = [10]float64{31, 62, 125, 250, 500, 1000, 2000, 4000, 8000, 16000}

type coefs [5]float64

func coef(t string, f, g, q, fs float64) coefs {
	w := 2 * math.Pi * math.Min(f, fs*.45) / fs
	c, al := math.Cos(w), math.Sin(w)/(2*q)
	A := math.Pow(10, g/40)
	s := 2 * math.Sqrt(A) * al
	var b0, b1, b2, a0, a1, a2 float64
	switch t {
	case "PK":
		b0, b1, b2, a0, a1, a2 = 1+al*A, -2*c, 1-al*A, 1+al/A, -2*c, 1-al/A
	case "LSC":
		b0, b1, b2 = A*(A+1-(A-1)*c+s), 2*A*(A-1-(A+1)*c), A*(A+1-(A-1)*c-s)
		a0, a1, a2 = A+1+(A-1)*c+s, -2*(A-1+(A+1)*c), A+1+(A-1)*c-s
	case "HSC":
		b0, b1, b2 = A*(A+1+(A-1)*c+s), -2*A*(A-1+(A+1)*c), A*(A+1+(A-1)*c-s)
		a0, a1, a2 = A+1-(A-1)*c+s, 2*(A-1-(A+1)*c), A+1-(A-1)*c-s
	case "BPQ": // đỉnh 0 dB
		b0, b1, b2, a0, a1, a2 = al, 0, -al, 1+al, -2*c, 1-al
	case "LPQ":
		b0, b1, b2, a0, a1, a2 = (1-c)/2, 1-c, (1-c)/2, 1+al, -2*c, 1-al
	default:
		b0, b1, b2, a0, a1, a2 = (1+c)/2, -1-c, (1+c)/2, 1+al, -2*c, 1-al
	}
	return coefs{b0 / a0, b1 / a0, b2 / a0, a1 / a0, a2 / a0}
}

type biquad struct {
	k    coefs
	x, y float64
}

func (b *biquad) run(v float64) float64 {
	o := b.k[0]*v + b.x
	b.x = b.k[1]*v - b.k[3]*o + b.y
	b.y = b.k[2]*v - b.k[4]*o
	return o
}

type delay struct {
	b []float64
	i int
}

func newDelay(n float64) *delay { return &delay{b: make([]float64, max(1, int(math.Floor(n+.5))))} }
func (d *delay) peek() float64  { return d.b[d.i] }
func (d *delay) push(v float64) {
	d.b[d.i] = v
	if d.i++; d.i == len(d.b) {
		d.i = 0
	}
}
func (d *delay) run(v float64) float64 { o := d.b[d.i]; d.push(v); return o }

type limiter struct {
	n, w                int
	c, sum, env, rel, g float64
	dl, dr, avg         *delay
	q                   []float64
	qt                  []int64
	h, ln               int
	t                   int64
}

func newLimiter(fs, ceil float64) *limiter { return newLimiterNhin(fs, ceil, .004) }

func newLimiterNhin(fs, ceil, nhin float64) *limiter {
	n := int(math.Floor(fs*nhin + .5))
	w := n + 1 + int(math.Floor(fs*.015+.5)) // giữ 15 ms rồi nhả nhanh (xem bản JavaScript)
	l := &limiter{n: n, w: w, c: ceil, dl: newDelay(float64(n)), dr: newDelay(float64(n)), avg: newDelay(float64(n)),
		q: make([]float64, w), qt: make([]int64, w), sum: float64(n), env: 1, rel: 1 - math.Exp(-1/(fs*.03)), g: 1}
	for i := range l.avg.b {
		l.avg.b[i] = 1
	}
	return l
}
func (l *limiter) run(a, b float64) (float64, float64) {
	m := l.w
	pk, g := math.Max(math.Abs(a), math.Abs(b)), 1.0
	if pk > l.c {
		g = l.c / pk
	}
	for l.ln > 0 && l.q[(l.h+l.ln-1)%m] >= g {
		l.ln--
	}
	if l.ln > 0 && l.qt[l.h] <= l.t-int64(m) {
		l.h = (l.h + 1) % m
		l.ln--
	}
	j := (l.h + l.ln) % m
	l.ln++
	l.q[j], l.qt[j] = g, l.t
	l.t++
	if mn := l.q[l.h]; mn < l.env {
		l.env = mn
	} else {
		l.env += (mn - l.env) * l.rel
	}
	l.sum += l.env - l.avg.run(l.env)
	l.g = l.sum / float64(l.n)
	return l.dl.run(a) * l.g, l.dr.run(b) * l.g
}

// Meter là đỉnh trái/phải và mức limiter kéo xuống kể từ lần đọc trước.
type Meter struct{ L, R, G, N float64 } // đỉnh trái, phải; mức chặn; N: độ to của nhạc (dB), chỉ có khi gửi ra màn hình

type Engine struct {
	fs                 float64
	target, p, q       [count]float64
	mode               string
	ready              bool
	pmode              string
	cut, pcut          float64 // số đo của loa nhỏ
	tone               [2][15]biquad
	hp                 [2][2]biquad
	sbp, slp, vlp, vbp [3]biquad
	vb4                biquad
	ff, senv, venv     float64
	vn                 [3]struct {
		q [4]biquad
		h [3]float64
		e float64
	}
	ph, pn, kp, kc float64
	arm            bool
	shp, rhp       biquad
	fd             [2]*delay
	flp            [2]float64
	fk, rk         float64
	rd             [8]*delay
	rl, rg         [8]float64
	ra             [3]*delay
	vs             [2]biquad
	vd             [2]*delay
	mo             float64 // bản thu này gần như chỉ có một kênh tới mức nào
	va             [2][2]*delay
	tb             [2][2]biquad
	tpk            biquad
	tm, ts, tg     float64
	rf, rs, rg2    float64
	gn             [3]struct {
		q             [2]biquad
		m, M, S, L, g float64
	} // giọng ca: ba dải của phần giữa
	rn [2]struct {
		q       [2][2]biquad
		s       [2]biquad
		M, S, g float64
	} // âm trường: đo trên bản gốc, hai bên hẹp thì nới phần ấm và phần thoáng, chừa dải giọng
	nq                       biquad // loa nhỏ: bồi âm của tiếng trầm
	ne, nv, ng               float64
	k5, k200                 float64
	k300, k1500, k150        float64
	xd                       *delay
	xf, xw                   float64
	xh                       biquad
	mf, ms, mg               float64
	gs, k6000                float64 // limiter đang phải ghìm bao nhiêu
	xs                       [2][5]biquad
	xe                       [2]float64
	pf, ps, pg               float64
	k1, k20, k30, k50        float64
	aenv, ak, ar, lowe       float64
	pB, pM, tB, tM, tho, thb float64 // tầng thoáng
	an, k80, te, cho         float64 // bài này có thể to tới cỡ nào
	lenv, atk, rls, lk       float64
	xo                       [2][2][4]biquad
	tc                       [4]biquad // tách phần giữa 150–8500 Hz
	tcM, tcS                 float64
	ct                       [3]struct {
		q                [2][2]biquad
		e, s, f, w, h, g float64
	} // chi tiết nhỏ và tiếng vừa bật ra, ba dải
	eo [2]struct {
		q [2]biquad
		e float64
	} // hai dải ngoài chỉ để nghe
	em [5]struct {
		q          [2]biquad
		e, g, x, y float64
	} // êm tai: ghìm dải nào vọt lên khỏi các dải quanh nó
	eS, eM           float64
	hold, bg, bk, br float64
	hd, hq           float64
	dh, sh, mh       float64 // tầng giữ bass chậm; mh: đỉnh của phần không phải bass
	k120, k1400      float64
	hn               int
	eb               [2][2]biquad
	eenv, menv, eg   float64
	lim              *limiter
	dry              [2]*delay
	af               [11]biquad
	ae               [4]float64
	aT, aS, al, alp  float64
	au               [3]float64
	aq               [2][3]biquad
	AutoGain         [5]float64 // dB đang tự bù: trầm, hiện diện, sáng, độ to; cuối cùng là mức tạo lại dải sáng 0..1
	M                Meter
}

func New(fs float64) *Engine {
	b := func(t string, f, q float64) biquad { return biquad{k: coef(t, f, 0, q, fs)} }
	e := &Engine{fs: fs, ff: 1, bg: 1, tho: 1, thb: 1, cho: 1, an: .022, k80: 1 - math.Exp(-1/(fs*80)), eg: 1, al: 1, alp: 1, pg: 1, au: [3]float64{9, 9, 9}, M: Meter{G: 1}}
	for i := range e.hp {
		e.hp[i] = [2]biquad{b("HPQ", 100, .541), b("HPQ", 100, 1.307)}
		e.eb[i] = [2]biquad{b("HPQ", 5200, .6), b("LPQ", 9500, .6)}
		for j, f := range [2]float64{140, 260} {
			e.xo[j][i] = [4]biquad{b("LPQ", f, .7071), b("LPQ", f, .7071), b("HPQ", f, .7071), b("HPQ", f, .7071)}
		}
		e.fd[i] = newDelay(fs * .00028)
		for j, f := range [3][2]float64{{600, 2500}, {2500, 9000}, {9500, 20000}} {
			e.ct[j].q[i] = [2]biquad{b("HPQ", f[0], .707), b("LPQ", f[1], .707)}
		}
	}
	e.tc = [4]biquad{b("LPQ", 150, .7071), b("LPQ", 150, .7071), b("HPQ", 8500, .7071), b("HPQ", 8500, .7071)}
	for j, f := range [2]float64{1350, 9500} {
		e.eo[j].q = [2]biquad{b("BPQ", f, 2.2), b("BPQ", f, 2.2)}
	}
	for j, f := range [5]float64{1900, 2600, 3500, 4700, 6400} {
		e.em[j].q = [2]biquad{b("BPQ", f, 2.2), b("BPQ", f, 2.2)}
	}
	e.sbp = [3]biquad{b("HPQ", 50, .707), b("LPQ", 110, .707), b("LPQ", 110, .707)}
	e.slp = [3]biquad{b("LPQ", 62, .707), b("LPQ", 62, .707), b("HPQ", 22, .707)}
	e.vlp = [3]biquad{b("LPQ", 110, .707), b("LPQ", 110, .707), b("HPQ", 28, .707)}
	for j, c := range [3][2]float64{{26, 50}, {50, 78}, {78, 120}} { // bass ảo chia ba dải (xem bản JavaScript)
		e.vn[j].q = [4]biquad{b("HPQ", c[0], .707), b("HPQ", c[0], .707), b("LPQ", c[1], .707), b("LPQ", c[1], .707)}
	}
	e.vn[0].q[1] = biquad{k: coefs{1, 0, 0, 0, 0}} // dải thấp nhất chỉ lọc một lần
	e.vn[0].h, e.vn[1].h, e.vn[2].h = [3]float64{.2, .9, .9}, [3]float64{.6, .8, .2}, [3]float64{.8, .5, 0}
	e.kp, e.kc = 1-math.Exp(-1/(fs*.05)), 1-math.Exp(-1/(fs*.012))
	e.vbp = [3]biquad{b("HPQ", 95, .707), b("HPQ", 95, .707), b("LPQ", 280, .707)}
	e.vb4 = b("LPQ", 280, .707)
	e.af = [11]biquad{b("HPQ", 40, .707), b("LPQ", 90, .707), b("HPQ", 300, .707), b("LPQ", 2000, .707), b("HPQ", 2500, .707), b("LPQ", 5000, .707), b("HPQ", 7000, .707), b("LPQ", 90, .707), b("LPQ", 90, .707), b("HPQ", 7000, .707), b("HPQ", 7000, .707)}
	for i := range e.aq {
		for j := range e.aq[i] {
			e.aq[i][j].k[0] = 1
		}
	}
	e.vs = [2]biquad{b("HPQ", 220, .707), b("LPQ", 7000, .707)}
	for i, s := range [2][3]float64{{.0113, .0031, .0071}, {.0167, .0043, .0089}} {
		e.vd[i], e.va[i] = newDelay(s[0]*fs), [2]*delay{newDelay(s[1] * fs), newDelay(s[2] * fs)}
		e.tb[i] = [2]biquad{b("HPQ", 300, .707), b("LPQ", 3400, .707)}
	}
	e.tpk = biquad{k: coef("PK", 2000, 5, .6, fs)}
	e.xd, e.xh, e.xw, e.mg = newDelay(fs*.000108), b("HPQ", 260, .707), 1-math.Exp(-2*math.Pi*4500/fs), 1
	for i, s := range [6]float64{.005, .2, .3, 1.5, .15, 6} {
		*[6]*float64{&e.k5, &e.k200, &e.k300, &e.k1500, &e.k150, &e.k6000}[i] = 1 - math.Exp(-1/(fs*s))
	}
	for i, a := range [3][2]float64{{700, 1}, {1500, 1}, {2900, .6}} {
		e.gn[i].q, e.gn[i].m = [2]biquad{b("BPQ", a[0], .9), b("BPQ", a[0], .9)}, a[1]
	}
	for i, a := range [2][2]float64{{300, .5}, {8500, .45}} {
		x := b("BPQ", a[0], a[1])
		e.rn[i].q, e.rn[i].s = [2][2]biquad{{x, x}, {x, x}}, [2]biquad{x, x}
	}
	e.nq = b("BPQ", 215, .9)
	e.shp, e.rhp = b("HPQ", 160, .6), b("HPQ", 220, .7)
	for i, s := range roomD {
		e.rd[i] = newDelay(s * fs)
		e.rg[i] = math.Pow(10, -3*s/.9) / math.Sqrt(8)
	}
	for i, s := range [3]float64{.0048, .0073, .0113} {
		e.ra[i] = newDelay(s * fs)
	}
	for i := range e.xs {
		e.xs[i] = [5]biquad{b("HPQ", 3500, .707), b("LPQ", 7500, .707), b("LPQ", 7500, .707), b("HPQ", 7000, .707), b("HPQ", 7000, .707)}
	}
	k := func(sec float64) float64 { return 1 - math.Exp(-1/(fs*sec)) }
	e.fk, e.rk = 1-math.Exp(-2*math.Pi*700/fs), 1-math.Exp(-2*math.Pi*4500/fs)
	e.atk, e.rls, e.lk, e.bk, e.br, e.ak, e.ar = k(.004), k(.08), k(.15), k(.0015), k(.08), k(.3), k(12)
	e.hd, e.hq = math.Exp(-1/(fs*.12)), math.Exp(-1/(fs*.06))
	e.k120, e.k1400 = k(.12), k(1.4)
	e.k1, e.k20, e.k30, e.k50 = k(.001), k(.02), k(.03), k(.05)
	e.lim = newLimiter(fs, math.Pow(10, -1./20))
	e.dry = [2]*delay{newDelay(float64(e.lim.n)), newDelay(float64(e.lim.n))}
	return e
}

var autoRef, autoMax, autoMin = [3]float64{-5.7, -9, -18}, [3]float64{4, 1.2, 1.6}, [3]float64{0, -2.5, -2.5}
var roomD = [8]float64{.0297, .0371, .0411, .0437, .0533, .0599, .0677, .0731}

// adapt cập nhật phần tự cân; s là tổng năng lượng [trầm, thân, hiện diện, sáng] của khối.
func (e *Engine) adapt(s [4]float64, N int) {
	n, A := float64(N), &e.ae
	dt := n / e.fs
	if s[1]/n > 1e-6 {
		e.aS = 0
		e.aT += dt
		k := dt / math.Min(e.aT, 8)
		for j := range A {
			A[j] += (s[j]/n - A[j]) * k
		}
	} else if e.aS += dt; e.aS > 1.2 {
		e.aT = 0
		e.an = math.Max(e.an, .022)
	}
	c, on, k := &e.AutoGain, e.p[Auto], dt/.8
	if e.tm > 1e-6 {
		e.mo += (math.Max(0, math.Min(1, (-14-10*math.Log10(e.ts/e.tm+1e-9))/8)) - e.mo) * dt / 3
	}
	for i := range e.rn { // năng lượng cộng dồn, quên dần sau 4 giây
		b, g := &e.rn[i], 0.
		x := 10 * math.Log10((b.S+1e-9)/(b.M+1e-6))
		if e.aT > .5 {
			g = math.Max(0, math.Min(4.5, (-1-x-20*math.Log10(1+e.p[Width]))*.8)) * math.Max(0, math.Min(1, (x+24)/8))
		}
		if e.aS < .1 {
			b.g += (math.Exp(g*.11512925464970228) - 1 - b.g) * dt / .8
		}
		f := math.Exp(-dt / 4)
		b.M *= f
		b.S *= f
	}
	if e.aT > 1 || on == 0 {
		B := 10 * math.Log10(A[1]+1e-12)
		for j, x := range [3]float64{A[0], A[2], A[3]} {
			err := autoRef[j] + e.target[Tl+j] - (10*math.Log10(x+1e-12) - B)
			g := math.Copysign(math.Max(0, math.Abs(err)-3)*.5, err)
			g = math.Max(autoMin[j], math.Min(autoMax[j], g)) * math.Max(0, math.Min(1, (20-err+e.target[Tl+j])/6))
			c[j] += (g*on - c[j]) * k
			if j == 2 {
				c[4] += (math.Max(0, math.Min(1, (err-9)/8))*.3*on - c[4]) * k
			}
		}
		c[3] += (math.Max(0, math.Min(6-3*e.p[Phim], -20-B))*on - c[3]) * k
	}
	for j := range e.au {
		if math.Abs(c[j]-e.au[j]) > .02 {
			e.au[j] = c[j]
			q := coef([3]string{"LSC", "PK", "HSC"}[j], [3]float64{120, 3500, 8000}[j], c[j], .7, e.fs)
			e.aq[0][j].k, e.aq[1][j].k = q, q
		}
	}
	e.al = math.Exp(c[3] * .11512925464970228)
}

func (e *Engine) Set(p Params) {
	t := &e.target
	copy(t[:], p.V[:])
	t[on], t[smallAmt], t[gan] = 1, 0, map[string]float64{"small": 1, "mix": .7, "big": .7}[p.Mode]
	if p.Bypass {
		t[on] = 0
	}
	if p.Mode == "small" {
		t[smallAmt] = 1
	}
	if p.Mode != "phone" {
		t[Feed] = 0
	}
	t[soft] = math.Max(0, math.Min(1, (p.V[Treble]+p.V[Voice])/4+p.V[Air]+p.V[Auto]*.5))
	lo := math.Max(0, math.Max(math.Max(p.V[Eq0], p.V[Eq0+1]), math.Max(p.V[Eq0+2], p.V[Eq0+3])))
	t[hug] = math.Max(0, math.Min(1, (p.V[Sub]+p.V[Bass]+lo)/4+p.V[Deep]+p.V[Virt]+p.V[Level]+p.V[Mega]*2+math.Max(0, p.V[Amp]-1)+p.V[Auto]))
	e.mode, e.cut = p.Mode, p.Cut
	if !e.ready {
		e.ready, e.p, e.pmode, e.pcut = true, *t, p.Mode, p.Cut
		e.update()
	}
}

// catLoa: chưa đo thì lấy mức giữa loa laptop và loa để bàn.
func catLoa(cut float64) float64 {
	if cut == 0 {
		cut = 140
	}
	return math.Max(130, math.Min(260, cut))
}

func (e *Engine) update() {
	small, p, c := e.mode == "small", &e.p, catLoa(e.cut)
	set := func(i int, t string, f, g, q float64) {
		k := coef(t, f, g, q, e.fs)
		e.tone[0][i].k, e.tone[1][i].k = k, k
	}
	for i, f := range eqF {
		set(i, "PK", f, p[Eq0+i], 1.41)
	}
	cd := math.Max(0, p[Mega]-.55) / .45 // Siêu bass quá 55%: dồn vào phần trầm sâu, thu gọn chỗ gây ù, bù độ rõ
	db, dm := 2.5, 1.1
	if small {
		db, dm = 0, 1.6
	}
	sub, bass := p[Sub]+14*p[Mega], p[Bass]+11*p[Mega]-db*cd
	sf, bf, mf, mud, bq := 60., 85., 230., math.Min(.6, .08*bass), 1+.3*cd
	voice, treble := p[Voice], p[Treble]
	if small { // nâng bass đúng chỗ loa bắt đầu phát được, không khoét phần thân để khỏi mỏng tiếng
		n := math.Min(195, c)
		sf, bf, mf, mud, bq = n*.9, n, 285, 0, 1.25+.45*cd
		sub, bass, voice, treble = .5*sub-1.5*cd, .9*bass, .7*voice, treble-math.Min(1.5, .3*bass)
	}
	set(10, "LSC", sf, sub, 1)
	set(11, "PK", bf, bass, bq)
	set(12, "PK", mf, -.1*p[Voice]-mud-dm*cd, 1.15)
	set(13, "PK", 2800, voice+1.2*cd, .8)
	set(14, "HSC", 9000, treble+1.2*cd, .7)
	// loa nhỏ: họa âm của bass ảo chỉ nằm trong 140–210 Hz, lọc dốc để không lẫn vào giọng (lẫn vào là nghe méo)
	lo, hi := 95., 240.
	if small {
		lo, hi = 140, 210
		for i, q := range [2]float64{.541, 1.307} {
			k := coef("HPQ", c*(.62+.1*cd), 0, q, e.fs)
			e.hp[0][i].k, e.hp[1][i].k = k, k
		}
	}
	e.vbp[0].k = coef("HPQ", lo, 0, .707, e.fs)
	e.vbp[1].k = coef("LPQ", hi, 0, .707, e.fs)
	e.vbp[2].k, e.vb4.k = e.vbp[1].k, e.vbp[1].k
}

func run3(b *[3]biquad, v float64) float64 { return b[2].run(b[1].run(b[0].run(v))) }

// Process xử lý tại chỗ một khối ngắn (nên là 128 mẫu).
func (e *Engine) Process(L, R []float64) {
	N := len(L)
	if !e.ready {
		clear(L)
		clear(R)
		return
	}
	p, q := &e.p, &e.q
	k, dirty := 1-math.Exp(-float64(N)/(e.fs*.02)), e.pmode != e.mode || e.pcut != e.cut
	*q = *p
	for i := range p {
		if d := e.target[i] - p[i]; d != 0 {
			dirty = true
			if math.Abs(d) < 1e-4 {
				p[i] = e.target[i]
			} else {
				p[i] += d * k
			}
		}
	}
	e.pmode, e.pcut = e.mode, e.cut
	if dirty {
		e.update()
	}
	xo := &e.xo[0]
	if e.mode == "small" {
		xo = &e.xo[1]
	}
	al0, al1, F := e.alp, e.al, &e.af
	e.alp = al1
	ak, ar, xa := e.ak, e.ar, e.AutoGain[4]
	if e.aS > .1 {
		ak, ar = 0, 0
	} else if e.aT < 2 {
		ar = e.ak
	}
	var E [4]float64
	for i := 0; i < N; i++ {
		z := float64(i) / float64(N)
		v := func(n int) float64 { return q[n] + (p[n]-q[n])*z }
		il, ir := L[i], R[i]
		vol, pre := v(Vol), v(Pre)
		khoL, khoR := il, ir
		if ta := v(Tach); ta > 0 { // giọng ca sĩ nằm đúng giữa: bỏ phần giữa 150–8500 Hz; bài thu một kênh thì để nguyên
			c, m, s := &e.tc, (il+ir)*.5, (il-ir)*.5
			x := m - c[1].run(c[0].run(m)) - c[3].run(c[2].run(m))
			e.tcM += (x*x - e.tcM) * e.k1500
			e.tcS += (s*s - e.tcS) * e.k1500
			g := x * ta * math.Max(0, math.Min(1, (e.tcS/(e.tcM+1e-9)-.002)/.006))
			il -= g
			ir -= g
		}
		l, r := il*pre+1e-18, ir*pre+1e-18
		im := (il + ir) * .5
		e0, e1, e2, e3 := F[8].run(F[7].run(F[1].run(F[0].run(im)))), F[3].run(F[2].run(im)), F[5].run(F[4].run(im)), F[10].run(F[9].run(F[6].run(im)))
		is := (il - ir) * .5
		for j := range e.rn {
			b := &e.rn[j]
			x, y := b.q[0][1].run(b.q[0][0].run(im)), b.q[1][1].run(b.q[1][0].run(is))
			b.M += x * x
			b.S += y * y
		}
		E[0] += e0 * e0
		E[1] += e1 * e1
		E[2] += e2 * e2
		E[3] += e3 * e3
		for j := range e.aq[0] {
			l, r = e.aq[0][j].run(l), e.aq[1][j].run(r)
		}
		for j := range e.tone[0] {
			if j != 13 {
				l, r = e.tone[0][j].run(l), e.tone[1][j].run(r)
			}
		}
		c := (l + r) * .5
		c = e.tone[0][13].run(c) - c // giọng hát nằm giữa: chỉ nâng phần giữa
		l, r = l+c, r+c

		// xem phim: thoại nằm giữa hai loa, phần giữa trội hẳn thì mới nâng
		side0, c0 := (l-r)*.5, (l+r)*.5
		cm, cs := e.tb[0][1].run(e.tb[0][0].run(c0)), e.tb[1][1].run(e.tb[1][0].run(side0))
		e.tm += (cm*cm - e.tm) * e.k50
		e.ts += (cs*cs - e.ts) * e.k50
		g := 0.
		if e.tm > 1e-7 {
			g = math.Max(0, math.Min(1, (e.tm/(e.tm+e.ts)-.7)*4))
		}
		if g > e.tg {
			e.tg += (g - e.tg) * e.k30
		} else {
			e.tg += (g - e.tg) * e.k300
		}
		c0 = (e.tpk.run(c0) - c0) * e.tg * v(Thoai)
		l, r = l+c0, r+c0
		// giọng ca bị nền hai bên lấn bao nhiêu thì nâng lên bấy nhiêu (xem bản JavaScript)
		{
			c, s, u, d := (l+r)*.5, (l-r)*.5, math.Min(.65, 1.6*v(Tiet))*(1-v(Phim)), 0.
			for j := range e.gn {
				b := &e.gn[j]
				x, y := b.q[0].run(c), b.q[1].run(s)
				m2, s2, km, ks, kg := x*x, y*y, e.k150, e.k150, e.k300
				if m2 > b.M {
					km = e.k30
				}
				if s2 > b.S {
					ks = e.k30
				}
				b.M += (m2 - b.M) * km
				b.S += (s2 - b.S) * ks
				b.L += (b.M - b.L) * e.k1500
				co := 0.
				if b.M > 1e-7 {
					co = math.Max(0, math.Min(1, (b.M/(b.M+b.S)-.6)*5)) * math.Min(1, 2*b.M/(b.L+1e-9))
				}
				g := u * co * b.m * .38 * math.Min(1, math.Max(0, 6*b.S/(b.M+1e-9)-.5))
				if g > b.g {
					kg = e.k30
				}
				b.g += (g - b.g) * kg
				d += x * b.g
			}
			l, r = l+d, r+d
		}
		mono := (l + r) * .5

		s := run3(&e.sbp, mono)
		a := math.Abs(s)
		if a > e.senv {
			e.senv += (a - e.senv) * e.atk
		} else {
			e.senv += (a - e.senv) * e.rls
		}
		if s < -.2*e.senv {
			e.arm = true
		} else if s >= 0 && e.arm {
			e.arm, e.ff = false, -e.ff
		}
		s = run3(&e.slp, s*e.ff) * v(Deep) * 2.6

		b := run3(&e.vlp, mono)
		a = math.Abs(b)
		hb := 0.
		for j := range e.vn {
			c := &e.vn[j]
			y := mono
			for f := range c.q {
				y = c.q[f].run(y)
			}
			ay, kc := math.Abs(y), e.rls
			if ay > c.e {
				kc = e.atk
			}
			c.e += (ay - c.e) * kc
			if c.e < 1e-6 {
				continue
			}
			x := math.Max(-1, math.Min(1, y/c.e))
			x2 := 2*x*x - 1
			hb += c.e * (x2*c.h[0] + (4*x*x-3)*x*c.h[1] + (2*x2*x2-1)*c.h[2])
		}
		if a > e.venv {
			e.venv += (a - e.venv) * e.atk
		} else {
			e.venv += (a - e.venv) * e.rls
		}
		b = e.vb4.run(run3(&e.vbp, hb)) * (v(Virt) * (1 - .75*v(Level)*v(smallAmt))) * (1.6 + .3*v(smallAmt))

		l += s
		r += s
		sm := v(smallAmt)
		hl, hr := e.hp[0][1].run(e.hp[0][0].run(l)), e.hp[1][1].run(e.hp[1][0].run(r))
		l += (hl-l)*sm + b
		r += (hr-r)*sm + b

		// loa nhỏ: nâng bồi âm có sẵn của cú trống, nốt bass mà loa không phát nổi
		{
			c := e.nq.run((l + r) * .5)
			w, kw, kg := math.Abs(c), e.rls, e.k50
			if w > e.ne {
				kw = e.atk
			}
			e.ne += (w - e.ne) * kw
			e.nv += (e.venv - e.nv) * e.k1500
			g := 1.3 * sm * p[hug] * math.Max(0, math.Min(1, 2*(e.venv/(e.nv+1e-4)-1.15))) * math.Max(0, math.Min(1, (e.venv/(e.ne+1e-6)-.5)/1.5))
			if g > e.ng {
				kg = e.atk
			}
			e.ng += (g - e.ng) * kg
			l, r = l+c*e.ng, r+c*e.ng
		}

		sr, dr0 := (l-r)*.5, 0. // âm trường: nới dải nào hẹp, phần giữa để yên
		for j := range e.rn {
			dr0 += e.rn[j].s[1].run(e.rn[j].s[0].run(sr)) * e.rn[j].g
		}
		dr0 *= math.Min(1, 4*v(Width)) * (1 - v(Phim))
		l, r = l+dr0, r-dr0
		sd := e.shp.run((l-r)*.5) * v(Width)
		l += sd
		r -= sd
		vs := e.vs[1].run(e.vs[0].run(side0*v(Vom)*(.4+.1*v(smallAmt)) + mono*e.mo*math.Min(.48, 1.35*v(Width))))
		for c := range e.vd {
			y := e.vd[c].run(vs)
			for _, A := range e.va[c] {
				o := A.peek()
				u := y - .5*o
				A.push(u)
				y = o + .5*u
			}
			if c == 0 {
				l += y
			} else {
				r -= y
			}
		}
		// hai loa sát nhau: khử tiếng lọt sang tai bên kia
		e.xf += (e.xd.peek()*(math.Max(.68*v(Vom), .6*v(Width))*v(gan)) - e.xf) * e.xw
		e.xd.push(e.xh.run(side0) + e.xf)
		l += 2 * e.xf
		r -= 2 * e.xf

		air := v(Air) + xa
		for c, h := range [2]float64{l, r} {
			X := &e.xs[c]
			h = X[2].run(X[1].run(X[0].run(h)))
			if ah := math.Abs(h); ah > e.xe[c] {
				e.xe[c] += (ah - e.xe[c]) * e.atk
			} else {
				e.xe[c] += (ah - e.xe[c]) * e.rls
			}
			y := 0.
			if e.xe[c] > 1e-6 {
				y = h * h / e.xe[c]
			}
			y = X[4].run(X[3].run(y)) * air
			if c == 0 {
				l += y
			} else {
				r += y
			}
		}

		f := &e.flp
		f[0] += (l - f[0]) * e.fk
		f[1] += (r - f[1]) * e.fk
		dl, dr, fa := e.fd[0].run(f[0]), e.fd[1].run(f[1]), v(Feed)*.45
		l += (dr - f[0]) * fa
		r += (dl - f[1]) * fa

		d, t, ri, room := &e.rd, &e.rl, e.rhp.run((l+r)*.5), v(Room)*.35
		for _, A := range e.ra {
			y := A.peek()
			u := ri - .6*y
			A.push(u)
			ri = y + .6*u
		}
		for j := range t {
			t[j] += (d[j].peek() - t[j]) * e.rk
		}
		w := *t
		for h := 1; h < 8; h *= 2 {
			for j := range w {
				if j&h == 0 {
					w[j], w[j+h] = w[j]+w[j+h], w[j]-w[j+h]
				}
			}
		}
		for j := range d {
			d[j].push(ri + w[j]*e.rg[j])
		}
		l += (t[0] - t[2] + t[4] - t[6]) * room
		r += (t[1] - t[3] + t[5] - t[7]) * room

		xl, xr := &xo[0], &xo[1]
		bl, br := xl[1].run(xl[0].run(l)), xr[1].run(xr[0].run(r))
		l, r = xl[3].run(xl[2].run(l)), xr[3].run(xr[2].run(r))

		el, er := e.eb[0][1].run(e.eb[0][0].run(l)), e.eb[1][1].run(e.eb[1][0].run(r))
		me, he := (l*l+r*r)*.5, (el*el+er*er)*.5
		if he > e.eenv {
			e.eenv += (he - e.eenv) * e.atk
		} else {
			e.eenv += (he - e.eenv) * e.rls
		}
		e.menv += (math.Max(0, me-he) - e.menv) * e.lk
		th, eg := .3*e.menv+4e-4, 1.
		if e.eenv > th {
			eg = math.Max(.4, math.Pow(th/e.eenv, .35))
		}
		e.eg += (eg - e.eg) * e.atk
		phim := v(Phim)
		ec := (1 - e.eg) * v(soft) * (1 - .8*phim*(1-e.tg))
		l -= el * ec
		r -= er * ec

		// êm tai: chỗ nhỏ thì để yên, khỏi mất chi tiết
		for j := range e.eo {
			c := &e.eo[j]
			x, y := c.q[0].run(l), c.q[1].run(r)
			if n := x*x + y*y; n > c.e {
				c.e += (n - c.e) * e.atk
			} else {
				c.e += (n - c.e) * e.k50
			}
		}
		sum, top := 0., 0.
		for j := range e.em {
			c := &e.em[j]
			c.x, c.y = c.q[0].run(l), c.q[1].run(r)
			n := c.x*c.x + c.y*c.y
			if n > c.e {
				c.e += (n - c.e) * e.atk
			} else {
				c.e += (n - c.e) * e.k50
			}
			sum += c.e
			top = math.Max(top, c.e)
		}
		e.eS += (sum - e.eS) * e.k1500
		if 2*me > e.eM {
			e.eM += (2*me - e.eM) * e.atk
		} else {
			e.eM += (2*me - e.eM) * e.k50
		}
		don := math.Max(0, math.Min(1, (.7-top/(e.eM+1e-9))/.3)) // một dải chiếm gần hết là nốt sáo, nốt đàn đơn: không ghìm
		to := v(soft) * (1 - .8*phim*(1-e.tg)) * math.Min(1, sum/(e.eS+1e-8))
		for j := range e.em {
			c := &e.em[j]
			ngoai, g := 0., 0.
			if j == 0 {
				ngoai = e.eo[0].e
			} else if j == 4 {
				ngoai = e.eo[1].e
			}
			o := (sum-c.e+ngoai)*.29 + 1e-7
			if v(soft) != 0 && c.e > o {
				g = math.Min(.5, (1-o/c.e)*don)
			}
			if g > c.g {
				c.g += (g - c.g) * e.atk
			} else {
				c.g += (g - c.g) * e.k50
			}
			l, r = l-c.x*c.g*to, r-c.y*c.g*to
		}

		// chi tiết: chỗ nào nhỏ hơn mức trung bình của chính bài đó thì nâng lên, chỗ to giữ nguyên
		// cùng hai dải đó: tiếng trống, tiếng gảy vừa bật ra thì nhấn thêm vài phần nghìn giây đầu
		tiet, pu := v(Tiet), math.Max(0, v(Punch))*(1-phim)
		for j := range e.ct {
			c := &e.ct[j]
			x, y := c.q[0][1].run(c.q[0][0].run(l)), c.q[1][1].run(c.q[1][0].run(r))
			n := (x*x + y*y) * .5
			if n > c.e {
				c.e += (n - c.e) * e.atk
			} else {
				c.e += (n - c.e) * e.k30
			}
			c.s += (n - c.s) * e.k1500
			d := 0.
			if tiet != 0 && c.s > 1e-8 {
				d = 10 * math.Log10(c.s/(c.e+1e-12))
			}
			if n > c.f {
				c.f += (n - c.f) * e.k1
			} else {
				c.f += (n - c.f) * e.k20
			}
			if n > c.w {
				c.w += (n - c.w) * e.k30
			} else {
				c.w += (n - c.w) * e.k50
			}
			h := pu * math.Min(1.2, math.Max(0, c.f/(c.w+1e-7)-1.9)*.6) * math.Min(1, c.f/(c.s+1e-8))
			if h > c.h {
				c.h += (h - c.h) * e.k1
			} else {
				c.h += (h - c.h) * e.k20
			}
			g := tiet * math.Max(0, math.Min(1, (d+3)/8)) * math.Max(0, math.Min(1, (30-d)/10))
			c.g += (g - c.g) * e.kc
			g = c.g + c.h
			if j == 2 { // dải trên cùng nhường khi có âm "x, s" để không xì
				g *= .8 * math.Min(1, (.08*e.menv+4e-5)/(e.eenv+1e-12))
			}
			l, r = l+x*g, r+y*g
		}

		// cú va đập ở dải giữa, cao: chỉ nhấn khi bật hẳn lên, không đụng tới lúc có người nói
		am := math.Max(math.Abs(l), math.Abs(r))
		if am > e.mf {
			e.mf += (am - e.mf) * e.k1
		} else {
			e.mf += (am - e.mf) * e.k30
		}
		if am > e.ms {
			e.ms += (am - e.ms) * e.k50
		} else {
			e.ms += (am - e.ms) * e.k150
		}
		g = 1 + math.Max(0, math.Max(v(Rung), .8*v(Punch)))*(1-e.tg)*math.Min(1, math.Max(0, e.mf/(e.ms+3e-3)-2))
		if g > e.mg {
			e.mg += (g - e.mg) * e.k1
		} else {
			e.mg += (g - e.mg) * e.k50
		}
		l, r = l*e.mg, r*e.mg

		e.lenv += ((l*l+r*r)*.5 - e.lenv) * e.lk
		lv0 := 1.
		if lv := v(Level); lv > 0 {
			over := 10*math.Log10(e.lenv+1e-9) + 30
			lv0 = math.Exp(lv * (8 - math.Max(0, over)*.65) * .11512925464970228)
		}

		mega, gg := v(Mega), 1+.3*e.gn[0].g
		mm := math.Min(mega, .55) // bass có to nữa thì giọng cũng không nhỏ thêm
		en := (l*l + r*r) * .5 / (gg * gg)
		thg := v(Thoang) * (1 - phim) * math.Max(0, math.Min(1, (4-v(Amp))/1.5))
		cham := ar // bài đã vào guồng thì nhả chậm hơn để đoạn nhẹ vẫn nhẹ
		if ar == e.ar {
			cham = ar * (1 - .7*thg)
		}
		if en > e.aenv {
			e.aenv += (en - e.aenv) * ak
		} else {
			e.aenv += (en - e.aenv) * cham
		}
		eb := (bl*bl + br*br) * .5
		if eb > e.lowe {
			e.lowe += (eb - e.lowe) * ak
		} else {
			e.lowe += (eb - e.lowe) * cham
		}
		// bài mới mở đầu nhẹ: chưa vội nâng, chờ xem điệp khúc to cỡ nào; nhẹ mãi thì nâng dần
		tg, chm := e.aenv+.15*e.lowe, 1.
		if tg > e.an {
			e.an = tg
		} else if cham != 0 {
			e.an += (tg - e.an) * e.k80
		}
		if thg > 0 {
			chm = math.Pow(math.Min(1.7, math.Sqrt(e.an/(tg+1e-9))), thg)
		}
		e.cho += (chm - e.cho) * e.k300
		cho := e.cho
		bs := math.Min(1, 1.5*e.lowe/(e.lowe+e.aenv+1e-9)) // phần trầm chiếm bao nhiêu
		pb := math.Pow(pre, -math.Max(0, math.Min(1, (v(Amp)-1)*2+mega)))
		lg := e.tho * lv0 * vol * (1 - 2.5*math.Min(.2, math.Max(0, e.gs-.05))*(1-phim)*v(smallAmt)*(1-bs)) * math.Min(v(Amp)*(al0+(al1-al0)*z)*pb, (1-.1*(1-phim)*math.Max(0, math.Min(1, (v(Amp)-1)*2+mega)))*math.Max(math.Pow(pb, math.Min(1, .8+.3*mega+.2*phim)), 1/cho*math.Min((.19+.04*v(Amp)-.1*mm-.05*v(smallAmt))/(math.Sqrt(e.aenv)*lv0+1e-9), (.7-.45*v(smallAmt)+.06*v(Amp)+.12*mega)/(math.Sqrt(e.lowe)*lv0+1e-9))))

		if eb > e.rf {
			e.rf += (eb - e.rf) * e.k20
		} else {
			e.rf += (eb - e.rf) * e.k200
		}
		e.rs += (eb - e.rs) * e.k1500
		g = 0
		if e.rf > 1e-6 {
			g = math.Max(0, math.Min(1, (e.rf/(e.rs+1e-9)-5)/5))
		}
		if g > e.rg2 {
			e.rg2 += (g - e.rg2) * e.k5
		} else {
			e.rg2 += (g - e.rg2) * e.k200
		}
		bb := 1 + .6*v(Rung)*e.rg2
		bl, br = bl*bb, br*bb

		// trầm nhường chỗ trước, giọng giữ nguyên
		by := 1 - 2*math.Min(.15, math.Max(0, e.gs-.03))*(1-phim)*(1-v(smallAmt)*(1-bs))
		bl, br = bl*by, br*by
		by = 1 + .8*math.Max(e.gn[0].g, e.gn[1].g) // giọng tiến lên thì trầm đi theo một chút
		bl, br = bl*by, br*by
		a = math.Max(math.Abs(bl), math.Abs(br)) * lg
		// tầng chậm: hạ cả tiếng bass ngân lẫn trống như nhau, nên cú trống vẫn đấm
		bh, bt := (.7-.08*v(smallAmt)+.05*(mega+mm))*(1-(.32-.07*(mega+mm))*(1-v(smallAmt))), 1.
		// thoáng: bài to quá thì hạ từ từ cả bài, một phần do âm lượng chung, một phần do tiếng trầm, để trống và bass khỏi bị bóp vào trần
		ex := 0.
		if thg > 0 {
			e.pB = math.Max(a/e.tho, e.pB*e.hd)
			e.pM = math.Max(math.Max(math.Abs(l), math.Abs(r))*lg/e.tho, e.pM*e.hd)
			kB, kM := cham, cham
			if e.pB > e.tB {
				kB = e.ak
			}
			if e.pM > e.tM {
				kM = e.ak
			}
			e.tB += (e.pB - e.tB) * kB
			e.tM += (e.pM - e.tM) * kM
			ex = -math.Log(math.Max(1, math.Min(5, e.tB*cho/((1-.28*thg)*(bh+math.Max(0, math.Min(.85*bh, 1.02-e.tM*cho*e.tho-bh))))))) * math.Min(1, 2*thg) * p[hug]
		}
		e.te += (ex - e.te) * e.k300    // làm mượt hai lần: bass ngân không được rung sang giọng
		tc := .3 * math.Max(-.95, e.te) // giọng chỉ lùi tới đó, quá nữa thì riêng tiếng trầm lùi
		e.tho += (math.Exp(tc) - e.tho) * e.k150
		e.thb += (math.Exp(e.te-tc) - e.thb) * e.k150
		bl, br, a = bl*e.thb, br*e.thb, a*e.thb
		e.dh = math.Max(a, e.dh*e.hd)
		if e.dh > e.sh {
			e.sh += (e.dh - e.sh) * e.k120
		} else {
			e.sh += (e.dh - e.sh) * e.k1400
		}
		if e.sh > 1.45*bh {
			g := 1 - (1-math.Pow(1.45*bh/e.sh, .85*p[hug]))*(1-phim)
			bl, br, a = bl*g, br*g, a*g
		}
		if a >= e.hold {
			e.hold, e.hn = a, 0
		} else if e.hn++; float64(e.hn) > e.fs*.03 {
			e.hold *= e.hq
		}
		// giọng, đàn đang chiếm bao nhiêu; còn trống bao nhiêu thì cú trống trầm được dùng, không lấn sang làm giọng phập phồng
		e.mh = math.Max(math.Max(math.Abs(l), math.Abs(r))*lg, e.mh*e.hd)
		bq := bh + math.Max(0, math.Min(.85*bh, 1.02-.16*thg-e.mh-bh))*(1-phim)
		if e.hold > bq {
			bt = math.Pow(bq/e.hold, .85*p[hug])
		}
		if bt < e.bg {
			e.bg += (bt - e.bg) * e.bk
		} else {
			e.bg += (bt - e.bg) * e.br
		}
		a = math.Max(math.Abs(l*phim+bl), math.Abs(r*phim+br))
		if a >= e.ph {
			e.ph, e.pn = a, 0
		} else if e.pn++; e.pn > e.fs*.012 {
			e.ph += (a - e.ph) * e.k20
		}
		a = e.ph
		if a > e.pf {
			e.pf += (a - e.pf) * e.k1
		} else {
			e.pf += (a - e.pf) * e.k50
		}
		if a > e.ps {
			e.ps += (a - e.ps) * e.kp
		} else {
			e.ps += (a - e.ps) * e.k50
		}
		if pt := 1 + v(Punch)*(.1*(1-phim)+math.Min(.6, math.Max(0, e.pf/(e.ps+1e-6)-1.25)*.9)); pt > e.pg {
			e.pg += (pt - e.pg) * e.k1
		} else {
			e.pg += (pt - e.pg) * e.k20
		}
		og := lg * e.pg
		if phim <= .5 { // cú trống chỉ nhấn trong phần chỗ còn trống, không ép giọng tụt theo
			og = lg * math.Max(1, math.Min(e.pg, (1-e.mh)/(e.hold*e.bg+1e-9)))
		}
		hg := lg + (og-lg)*phim // lực đánh chỉ nhấn dải trầm, trừ khi xem phim
		ol, or := e.lim.run(l*hg+bl*e.bg*og, r*hg+br*e.bg*og)
		if d := 1 - e.lim.g; d > e.gs {
			e.gs += (d - e.gs) * e.k1500
		} else {
			e.gs += (d - e.gs) * e.k6000
		}
		yl, yr, wet := e.dry[0].run(khoL*vol), e.dry[1].run(khoR*vol), v(on)
		L[i], R[i] = yl+(ol-yl)*wet, yr+(or-yr)*wet
		m := &e.M
		m.L, m.R = math.Max(m.L, math.Abs(L[i])), math.Max(m.R, math.Abs(R[i]))
		if wet > .5 {
			m.G = math.Min(m.G, e.lim.g)
		}
	}
	e.adapt(E, N)
}
