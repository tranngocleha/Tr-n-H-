package pipe

import "math"

const khoi = 128

/*
Giong nối mic với loa bằng quãng chờ ngắn nhất mà vẫn liền tiếng. Mic và loa chạy bằng hai đồng hồ khác nhau và các gói tới
không đều, nên nó đo lượng tiếng còn chờ ngay trước mỗi gói mới: dư thì đọc nhanh hơn một chút, thiếu thì chậm lại (tối đa 0,4%,
tai không nhận ra). Hụt tiếng thì nới quãng chờ thêm 1 ms. Mọi việc chạy trên một luồng nên không cần khóa.
*/
type Giong struct {
	xl       func(v, l, r []float64) // xử lý từng khối 128 mẫu ở tần số của loa
	in       [size]float64
	w        int64
	r        float64
	goc      float64 // số mẫu vào cho mỗi mẫu ra
	buoc     float64
	ra       float64 // tần số loa
	v, l, rr [khoi]float64
	nv       int
	q        [][2]float64
	le       float64 // quãng chờ muốn giữ (khung)
	it       float64 // ít nhất trong cửa sổ đang đo
	tong     float64
	dem, cua int
	nhay, mo float64 // đang bỏ bớt: quãng nhảy và phần còn phải hòa
	chay     bool
	Hut      int     // số lần loa hết tiếng
	Cho      float64 // lượng chờ trung bình trước mỗi gói (khung)
}

// NewGiong: vao, ra là tần số của mic và loa; le là quãng chờ ban đầu (giây).
func NewGiong(vao, ra int, le float64, xl func(v, l, r []float64)) *Giong {
	g := float64(vao) / float64(ra)
	return &Giong{xl: xl, goc: g, buoc: g, ra: float64(ra), le: le * float64(ra), it: math.Inf(1), w: taps, r: taps}
}

// Le là quãng chờ đang giữ (khung); Con là số khung đã xử lý xong mà chưa lấy.
func (g *Giong) Le() float64 { return g.le }
func (g *Giong) Con() int    { return len(g.q) }

func (g *Giong) doc(r float64) (o float64) {
	k := int64(math.Floor(r))
	ph := (r - float64(k)) * phases
	j := int(ph)
	z := ph - float64(j)
	a, c := &sinc[j], &sinc[j+1]
	for t := range a {
		o += g.in[(k+int64(t)-taps/2+1)&(size-1)] * (a[t] + (c[t]-a[t])*z)
	}
	return
}

// Vao nhận một gói từ mic. dang là số khung loa còn giữ, chưa phát.
func (g *Giong) Vao(x []float32, dang int) {
	con := float64(dang + len(g.q))           // phần đang gom dở trong khối chưa phát được nên không tính
	if g.chay && dang == 0 && len(g.q) == 0 { // loa vừa hết tiếng
		g.Hut++
		g.le = math.Min(g.le+g.ra*.001, g.ra*.03)
		g.chay = false
	}
	if !g.chay { // đệm im lặng đúng bằng quãng chờ rồi mới chạy
		for i := 0; i < int(g.le)-dang; i++ {
			g.q = append(g.q, [2]float64{})
		}
		g.chay, g.it, g.dem, g.cua, g.tong, con = true, math.Inf(1), 0, 0, 0, math.Max(con, g.le)
	}
	g.it = math.Min(g.it, con)
	g.tong += con
	g.cua++
	if g.dem += len(x); float64(g.dem) > .4*g.ra*g.goc {
		g.Cho = g.tong / float64(g.cua)
		du := (g.it - g.le) / g.ra
		g.buoc = g.goc * (1 + math.Max(-.004, math.Min(.004, du*.5)))
		if math.Abs(du) < .0003 {
			g.buoc = g.goc
		}
		if du > .012 && g.mo <= 0 { // dồn lại quá nhiều (máy vừa khựng): bỏ hẳn phần dư, hòa hai đầu cho khỏi lách tách
			g.nhay, g.mo, g.buoc = du*g.ra*g.goc, 256, g.goc
		}
		g.it, g.tong, g.dem, g.cua = math.Inf(1), 0, 0, 0
	}
	for _, s := range x {
		if !(s >= -4 && s <= 4) {
			s = 0
		}
		g.in[g.w&(size-1)] = float64(s)
		g.w++
	}
	if d := float64(g.w) - g.r; d > size/2 {
		g.r = float64(g.w) - taps
	}
	for {
		dau := g.r
		if g.mo > 0 {
			dau += g.nhay
		}
		if int64(dau)+taps/2 >= g.w {
			if g.mo > 0 && int64(g.r)+taps/2 < g.w { // phần định nhảy tới chưa có: thôi, đọc tiếp chỗ cũ
				g.mo = 0
				continue
			}
			return
		}
		s := g.doc(g.r)
		if g.mo > 0 {
			t := g.mo / 256
			s = s*t + g.doc(g.r+g.nhay)*(1-t)
			if g.mo--; g.mo == 0 {
				g.r += g.nhay
			}
		}
		g.r += g.buoc
		g.v[g.nv] = s
		if g.nv++; g.nv == khoi {
			g.nv = 0
			g.xl(g.v[:], g.l[:], g.rr[:])
			for i := range g.l {
				g.q = append(g.q, [2]float64{g.l[i], g.rr[i]})
			}
		}
	}
}

// Lay điền n khung (n không quá Con) vào luồng có ch kênh; loa nhiều kênh thì giọng chỉ ra hai kênh đầu.
func (g *Giong) Lay(x []float32, n, ch int) {
	clear(x)
	for i := 0; i < n; i++ {
		s := g.q[i]
		if ch == 1 {
			x[i] = float32((s[0] + s[1]) / 2)
		} else {
			x[ch*i], x[ch*i+1] = float32(s[0]), float32(s[1])
		}
	}
	g.q = g.q[:copy(g.q, g.q[n:])]
}
