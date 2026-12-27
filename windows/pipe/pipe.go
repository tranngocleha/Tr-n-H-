// Package pipe nối luồng bắt tiếng với luồng phát: đệm, bù lệch xung nhịp, bù mức đã hạ và chặn tiếng nổ.
package pipe

import (
	"math"
	"sync"
)

const (
	size   = 1 << 15 // khung trong vòng đệm
	taps   = 32
	phases = 256
)

var sinc = func() (t [phases + 1][taps]float64) {
	for p := range t {
		sum := 0.
		for i := range t[p] {
			x := float64(i-taps/2+1) - float64(p)/phases
			v := 1.
			if x != 0 {
				v = math.Sin(math.Pi*x) / (math.Pi * x)
			}
			w := x / (taps / 2)
			if math.Abs(w) >= 1 {
				v = 0
			} else {
				v *= .42 + .5*math.Cos(math.Pi*w) + .08*math.Cos(2*math.Pi*w)
			}
			t[p][i] = v
			sum += v
		}
		for i := range t[p] {
			t[p][i] /= sum
		}
	}
	return
}()

type Pipe struct {
	mu      sync.Mutex
	b       [size][2]float64
	w       int64   // số khung đã ghi
	r       float64 // vị trí đọc
	run     bool
	target  float64
	rate    float64
	avg     float64
	gain    float64 // bù cho mức đã hạ
	limit   float64 // đỉnh thô lớn hơn mức này nghĩa là có ứng dụng chưa bị hạ; 0 = không kiểm tra
	mute    int     // số khung còn phải im
	ramp    float64
	Trips   int
	Gaps    int // số lần hụt dữ liệu
	Jumps   int // số lần phải bỏ bớt vì trễ
	starved bool
	last    int64
	muted   int64
}

// New tạo đường ống. gain là hệ số bù, duck là mức đã hạ (0 nếu việc hạ không ảnh hưởng tiếng bắt được).
func New(rate int, gain, duck float64) *Pipe {
	return &Pipe{rate: float64(rate), target: float64(rate) * .03, gain: gain, limit: duck * 2.5, ramp: 1}
}

// Push nhận một gói vừa bắt được; x nil nghĩa là im lặng.
func (p *Pipe) Push(x []float32, n int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.limit > 0 {
		for _, v := range x {
			if math.Abs(float64(v)) > p.limit { // tiếng này đang phát thẳng ra loa, không khuếch đại nữa
				if p.mute <= 0 {
					p.Trips++
				}
				p.mute, p.ramp = int(p.rate*.06), 0
				break
			}
		}
	}
	for i := 0; i < n; i++ {
		s := [2]float64{}
		if x != nil && p.mute <= 0 {
			if p.ramp < 1 {
				p.ramp = math.Min(1, p.ramp+1/(p.rate*.01))
			}
			g := p.gain * p.ramp
			s = [2]float64{float64(x[2*i]) * g, float64(x[2*i+1]) * g}
			for c := range s {
				if !(math.Abs(s[c]) <= 4) { // cả NaN
					s[c] = 0
				}
			}
		}
		if p.mute > 0 {
			p.mute--
			p.muted++
		}
		p.b[p.w&(size-1)] = s
		p.w++
	}
}

// Pull lấy len(l) khung cho loa.
func (p *Pipe) Pull(l, r []float64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	fill := float64(p.w) - p.r
	if fill > p.target+p.rate*.08 { // trễ quá nhiều thì nhảy tới
		if p.run {
			p.Jumps++
		}
		p.r = float64(p.w) - p.target
		fill, p.avg = p.target, p.target
	}
	if !p.run && fill >= p.target {
		if p.starved && p.w-p.last < int64(p.rate*.2) { // có tiếng lại ngay nghĩa là hụt chứ không phải hết nhạc
			p.Gaps++
			p.target = math.Min(p.target+p.rate*.01, p.rate*.12)
		}
		p.starved = false
		p.run, p.avg, p.r = true, p.target, float64(p.w)-p.target
		fill = p.target
	}
	p.avg += (fill - p.avg) * math.Min(1, float64(len(l))/(p.rate*.7))
	step := 1.
	if d := (p.avg - p.target) / p.rate; math.Abs(d) > .0015 {
		step += math.Max(-.004, math.Min(.004, d*.4))
	}
	for i := range l {
		l[i], r[i] = 0, 0
		if !p.run {
			continue
		}
		k := int64(math.Floor(p.r))
		if k+taps/2 >= p.w {
			// hụt dữ liệu giữa chừng: gói tới không đều, nới bộ đệm thêm 10 ms (tối đa 120 ms)
			p.run, p.starved, p.last = false, true, p.w
			continue
		}
		f := p.r - float64(k)
		if f == 0 {
			s := p.b[k&(size-1)]
			l[i], r[i] = s[0], s[1]
		} else if k >= taps {
			ph := f * phases
			j := int(ph)
			z := ph - float64(j)
			a, c := &sinc[j], &sinc[j+1]
			for t := 0; t < taps; t++ {
				h := a[t] + (c[t]-a[t])*z
				s := &p.b[(k+int64(t)-taps/2+1)&(size-1)]
				l[i] += s[0] * h
				r[i] += s[1] * h
			}
		}
		p.r += step
	}
}

// Muted là tổng thời gian (giây) đã phải im vì có ứng dụng chưa bị hạ tiếng.
func (p *Pipe) Muted() float64 {
	p.mu.Lock()
	defer p.mu.Unlock()
	return float64(p.muted) / p.rate
}

// Stats dùng cho nhật ký: số lần hụt, số lần nhảy, số lần chặn, độ trễ đệm (ms).
func (p *Pipe) Stats() (gaps, jumps, trips int, ms float64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.Gaps, p.Jumps, p.Trips, p.target / p.rate * 1000
}
