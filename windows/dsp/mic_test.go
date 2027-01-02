package dsp

import (
	"encoding/json"
	"math"
	"os/exec"
	"testing"
	"time"
)

// Chạy lớp Mic trong index.html với cùng tín hiệu (giọng có họa âm, nghỉ, tiếng ồn, vỡ tiếng, rớt gói, nhạc lọt, mic yếu) rồi so từng mẫu.
const micJS = `
const h=require('fs').readFileSync('../../index.html','utf8'),t=i=>h.match(new RegExp('<script id="'+i+'">([\\s\\S]*?)</script>'))[1];
const {Mic}=new Function(t('dsp')+t('micdsp')+';return {Mic}')(),V=JSON.parse(process.argv[1]),out=[];
for(const fs of [48000,44100,96000]){const m=new Mic(fs);m.phat=9;let s=1,ph=0;const L=new Float64Array(128),R=new Float64Array(128),v=new Float64Array(128);
 for(let b=0;b<4200;b++){if(b%600===0)m.set(V[b/600]);if(b%24===0)m.nhac(b>3600?null:-20+3*Math.sin(b*.01));
  for(let i=0;i<128;i++){const n=b*128+i;s=s*16807%2147483647;const z=s/2147483647*2-1,T=n/fs,k=Math.floor(T*2);ph+=2*Math.PI*[196,220,247,294,330][k%5]*(1+.012*Math.sin(T*34))/fs;let x=0;if(k%7!==6)for(let q=1;q<12;q++)x+=Math.sin(q*ph)/q;
   x=x*.12+.02*Math.sin(T*2073)+.0006*z;if(b>1200&&b<1800)x*=7;if(b>2400&&b<3000)x*=.02;if(b%97===5&&i<90)x=0;v[i]=Math.max(-1,Math.min(1,x));}
  m.block(v,L,R);if(b%13===0)for(let i=0;i<128;i+=32)out.push(L[i],R[i]);}
 out.push(m.nen,m.muc,m.nh1,m.gn,...m.gg,...m.rm,...m.phoGiong(),m.not,m.khoet.length)}
console.log(JSON.stringify(out))`

func so(v float64) *float64 { return &v }

var micBo = []MicP{
	{To: 1, Hut: .5, Loc: .6, Vang: .45, Am: 2, Sang: 3, Tre: .24, Lap: .28, Phong: 1.8, TiNhai: .5, Nen: .65, Tu: 1, Nhac: 1, Tong: so(-1)},
	{To: 1.4, Hut: .8, Loc: .6, Vang: .55, Am: 3, Sang: 2, Tre: .34, Lap: .38, Phong: 2.6, TiNhai: .8, Nen: .6, Tu: 1, Not: .5, Tong: so(3)},
	{To: 1, Hut: .5, Loc: .3, Vang: .3, Sang: -3, Tre: .18, Lap: .2, Phong: 1.3, Nen: .8, Tu: 1, Nhac: 1, Be: .6, BeKieu: "ba", BeRong: so(.7), Nhai: so(.2), Pan: -.4, Tong: so(14)},
	{To: 1, Hut: .5, Loc: .6, Vang: .45, Am: 2, Sang: 3, Tre: .24, Lap: .28, Phong: 1.8, TiNhai: .5, Nen: .65, Tu: 1, Nhac: 1, Tong: so(0)},
	{To: 1, Hut: .5, Loc: .6, Vang: .45, Am: 2, Sang: 3, Tre: .24, Lap: .28, Phong: 1.8, TiNhai: .5, Nen: .65, Tu: 1, Nhac: 1, Tong: so(0)},
	{To: .7, Loc: 0, Vang: 0, Tre: .1, Phong: .6, Nen: .85, Bt: 1, Sang: 3, Not: 1, Be: .3, BeKieu: "tram"},
	{To: 1, Hut: 1, Loc: 1, Vang: .2, Tre: .1, Phong: .9, Nen: .5, Tu: 1, Be: .5, BeKieu: "doi"},
}

func TestMicGiongBanJS(t *testing.T) {
	arg, _ := json.Marshal(micBo)
	raw, err := exec.Command("node", "-e", micJS, string(arg)).Output()
	if err != nil {
		t.Fatal(err)
	}
	var mau []float64
	if err := json.Unmarshal(raw, &mau); err != nil {
		t.Fatal(err)
	}
	k, lech := 0, 0.
	xem := func(ten string, v float64) {
		if d := math.Abs(v - mau[k]); d > lech {
			lech = d
			if d > 1e-8 {
				t.Fatalf("%s: lệch %g ở %d (%g, JS %g)", ten, d, k, v, mau[k])
			}
		}
		k++
	}
	f := []float64{196, 220, 247, 294, 330}
	for _, fs := range []float64{48000, 44100, 96000} {
		m, seed, ph := NewMic(fs), int64(1), 0.
		m.Diu()
		L, R, v := make([]float64, 128), make([]float64, 128), make([]float64, 128)
		for b := 0; b < 4200; b++ {
			if b%600 == 0 {
				m.Set(micBo[b/600])
			}
			if b%24 == 0 {
				m.Nhac(-20+3*math.Sin(float64(b)*.01), b <= 3600)
			}
			for i := range v {
				seed = seed * 16807 % 2147483647
				z, T := float64(seed)/2147483647*2-1, float64(b*128+i)/fs
				n, x := int(T*2), 0.
				ph += 2 * math.Pi * f[n%5] * (1 + .012*math.Sin(T*34)) / fs
				if n%7 != 6 {
					for q := 1.; q < 12; q++ {
						x += math.Sin(q*ph) / q
					}
				}
				x = x*.12 + .02*math.Sin(T*2073) + .0006*z
				if b > 1200 && b < 1800 {
					x *= 7
				}
				if b > 2400 && b < 3000 {
					x *= .02
				}
				if b%97 == 5 && i < 90 {
					x = 0
				}
				v[i] = math.Max(-1, math.Min(1, x))
			}
			m.Block(v, L, R)
			if b%13 == 0 {
				for i := 0; i < 128; i += 32 {
					xem("mẫu", L[i])
					xem("mẫu", R[i])
				}
			}
		}
		d := m.Do()
		for _, x := range append(append(append([]float64{m.nen, m.muc, m.nh1, float64(m.gn)}, d.Gg[:]...), d.Rm[:]...), d.Pv[:]...) {
			xem("số đo", x)
		}
		xem("nốt", m.not)
		xem("số chỗ khoét", float64(len(m.khoet)))
	}
	if k != len(mau) {
		t.Fatalf("thiếu mẫu: %d, JS %d", k, len(mau))
	}
	t.Logf("lệch nhiều nhất %g", lech)
}

func TestMicNhanh(t *testing.T) { // phải dư sức chạy ngay lúc thu, không thì giọng ngắt
	m, v, L, R := NewMic(48000), make([]float64, 128), make([]float64, 128), make([]float64, 128)
	p := micBo[2]
	p.Not = .5
	m.Set(p)
	t0 := time.Now()
	for b := 0; b < 3750; b++ {
		for i := range v {
			v[i] = .2 * math.Sin(float64(b*128+i)*.03)
		}
		m.Block(v, L, R)
	}
	if d := time.Since(t0); d > 3*time.Second {
		t.Fatalf("10 giây tiếng tốn %v", d)
	} else {
		t.Logf("10 giây tiếng tốn %v", d)
	}
}
