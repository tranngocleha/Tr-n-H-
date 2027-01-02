package dsp

import (
	"encoding/json"
	"math"
	"os/exec"
	"testing"
)

// Chạy bản JavaScript trong index.html với cùng tín hiệu rồi so từng mẫu.
const js = `
const html=require('fs').readFileSync('../../index.html','utf8');
const {LoaXin}=new Function(html.match(/<script id="dsp">([\s\S]*?)<\/script>/)[1]+';return {LoaXin}')();
const d=new LoaXin(48000),out=[];let s=1;
const P=JSON.parse(process.argv[1]);
for(let b=0;b<1500;b++){ if(b%300===0)d.set(P[b/300]);
 const l=new Float64Array(128),r=new Float64Array(128),ol=new Float64Array(128),or=new Float64Array(128);
 for(let i=0;i<128;i++){const n=b*128+i;s=s*16807%2147483647;const z=s/2147483647*2-1;const a=n%24000<12000?.8:.1;l[i]=a*(Math.sin(n*.0065)*.6+Math.sin(n*.13)*.2+z*.2);r[i]=b>=600&&b<900?l[i]:a*(Math.sin(n*.0065)*.6+Math.sin(n*.09)*.2-z*.1)}
 d.process(l,r,ol,or);if(b%9===0)for(let i=0;i<128;i+=16)out.push(ol[i],or[i])}
console.log(JSON.stringify(out))`

func TestGiongBanJS(t *testing.T) {
	sets := []map[string]any{
		{"mode": "phone", "bypass": false, "sub": 11, "bass": 4, "deep": .45, "voice": 1.5, "treble": 3, "thoang": 1, "mega": .4, "width": .2, "feed": .35, "tiet": 1, "eq3": -2, "amp": 1},
		{"mode": "small", "bypass": false, "cut": 210., "sub": 8, "bass": 6, "virt": .65, "voice": 5, "room": .3, "level": .5, "eq7": 6, "amp": 3, "mega": .7, "auto": 1, "tl": -4, "ta": 2, "punch": .6, "air": .5, "vom": .7, "thoai": .8, "rung": .9, "phim": 1, "tiet": .7},
		{"mode": "mix", "bypass": false, "sub": 5, "bass": 3, "virt": .14, "voice": 2, "width": .4, "tach": .7, "thoang": .5, "amp": 1.5, "mega": .12, "auto": 1, "vom": 1, "thoai": .6, "rung": 1, "phim": 1},
		{"mode": "big", "bypass": true, "sub": 3, "amp": 2},
		{"mode": "big", "bypass": false, "sub": 6, "bass": 5, "voice": 1.5, "treble": 1, "width": .25, "amp": 1.5, "mega": 1, "auto": 1, "punch": .5, "tiet": .6, "tach": 1, "thoang": 1},
	}
	var ps []Params
	for _, m := range sets {
		p := Params{Mode: m["mode"].(string), Bypass: m["bypass"].(bool)}
		m["vol"], m["pre"] = .8, .6
		if c, ok := m["cut"].(float64); ok {
			p.Cut = c
		} else {
			m["cut"] = 0
		}
		for i, n := range Names {
			switch v := m[n].(type) {
			case int:
				p.V[i] = float64(v)
			case float64:
				p.V[i] = v
			default:
				m[n] = 0
			}
		}
		ps = append(ps, p)
	}
	arg, _ := json.Marshal(sets)
	raw, err := exec.Command("node", "-e", js, string(arg)).Output()
	if err != nil {
		t.Fatal(err)
	}
	var want []float64
	if err := json.Unmarshal(raw, &want); err != nil {
		t.Fatal(err)
	}
	e, k, worst, seed := New(48000), 0, 0., int64(1)
	for b := 0; b < 1500; b++ {
		if b%300 == 0 {
			e.Set(ps[b/300])
		}
		l, r := make([]float64, 128), make([]float64, 128)
		for i := range l {
			n := b*128 + i
			seed = seed * 16807 % 2147483647
			z, a, x := float64(seed)/2147483647*2-1, .1, float64(n)
			if n%24000 < 12000 {
				a = .8
			}
			l[i] = a * (math.Sin(x*.0065)*.6 + math.Sin(x*.13)*.2 + z*.2)
			r[i] = a * (math.Sin(x*.0065)*.6 + math.Sin(x*.09)*.2 - z*.1)
			if b >= 600 && b < 900 { // đoạn này là bản thu một kênh
				r[i] = l[i]
			}
		}
		e.Process(l, r)
		if b%9 == 0 {
			for i := 0; i < 128; i += 16 {
				worst = math.Max(worst, math.Max(math.Abs(l[i]-want[k]), math.Abs(r[i]-want[k+1])))
				k += 2
			}
		}
	}
	t.Logf("lệch lớn nhất %.2g trên %d mẫu", worst, k)
	if worst > 1e-6 {
		t.Fatalf("bản Go lệch bản JS %g", worst)
	}
}

func BenchmarkMotGiay(b *testing.B) {
	e := New(48000)
	p := Params{Mode: "phone"}
	p.V[Vol], p.V[Pre], p.V[Sub], p.V[Level], p.V[Room] = 1, .5, 9, .5, .2
	e.Set(p)
	l, r := make([]float64, 128), make([]float64, 128)
	for i := 0; i < b.N*375; i++ {
		for j := range l {
			l[j], r[j] = .4, -.3
		}
		e.Process(l, r)
	}
}
