package hat

import (
	"encoding/json"
	"math"
	"os/exec"
	"testing"
	"time"
)

// Chạy lớp NenHat trong index.html với cùng tín hiệu rồi so từng mẫu.
const js = `
const html=require('fs').readFileSync('../../index.html','utf8');
const {NenHat}=new Function(html.match(/<script id="hatdsp">([\s\S]*?)<\/script>/)[1]+';return {NenHat}')();
const d=new NenHat(48000),out=[];let s=1;const P=JSON.parse(process.argv[1]);
for(let b=0;b<3000;b++){ if(b%500===0)d.set(P[b/500]);
 const l=new Float64Array(128),r=new Float64Array(128);
 for(let i=0;i<128;i++){const n=b*128+i;s=s*16807%2147483647;const z=s/2147483647*2-1,a=n%24000<3000?.6:.1;l[i]=.2*Math.sin(n*.0345)+a*(Math.sin(n*.0065)*.4+z*.2);r[i]=.2*Math.sin(n*.0345)+.1*Math.sin(n*.0581)+a*(Math.sin(n*.0065)*.4-z*.1)}
 d.process(l,r);if(b%9===0)for(let i=0;i<128;i+=16)out.push(l[i],r[i])}
console.log(JSON.stringify({out,muc:Array.from(d.muc),dai:Array.from(d.dai),tong:d.tong,chac:d.chac}))`

var bo = []Params{
	{Nghe: true},
	{Bat: true, Ca: .8, Nghe: true},
	{Bat: true, Tong: 3, Ca: 1, Tram: 4, Nen: -3, Sang: 2, Chua: 5, Nghe: true},
	{Bat: true, Tong: -4, Nen: 2, Nghe: true},
	{Bat: true, Chua: 3},
	{Nghe: true},
}

func TestGiongBanJS(t *testing.T) {
	arg, _ := json.Marshal(bo)
	raw, err := exec.Command("node", "-e", js, string(arg)).Output()
	if err != nil {
		t.Fatal(err)
	}
	var mau struct {
		Out []float64
		Do
	}
	if err := json.Unmarshal(raw, &mau); err != nil {
		t.Fatal(err)
	}
	x, k, lech, seed := New(48000), 0, 0., int64(1)
	for b := 0; b < 3000; b++ {
		if b%500 == 0 {
			x.Set(bo[b/500])
		}
		l, r := make([]float64, 128), make([]float64, 128)
		for i := range l {
			n := b*128 + i
			seed = seed * 16807 % 2147483647
			z, a, v := float64(seed)/2147483647*2-1, .1, float64(n)
			if n%24000 < 3000 {
				a = .6
			}
			l[i] = .2*math.Sin(v*.0345) + a*(math.Sin(v*.0065)*.4+z*.2)
			r[i] = .2*math.Sin(v*.0345) + .1*math.Sin(v*.0581) + a*(math.Sin(v*.0065)*.4-z*.1)
		}
		x.Process(l, r)
		if b%9 == 0 {
			for i := 0; i < 128; i += 16 {
				lech = math.Max(lech, math.Max(math.Abs(l[i]-mau.Out[k]), math.Abs(r[i]-mau.Out[k+1])))
				k += 2
			}
		}
	}
	for j, v := range x.Muc {
		lech = math.Max(lech, math.Abs(v-mau.Muc[j]))
	}
	for j, v := range x.Dai {
		lech = math.Max(lech, math.Abs(v-mau.Dai[j]))
	}
	t.Logf("lệch lớn nhất %.2g trên %d mẫu, tông %d (%.2f)", lech, k, x.Tong, x.Chac)
	if lech > 1e-6 || x.Tong != mau.Tong || k != len(mau.Out) {
		t.Fatalf("khác bản JS: lệch %g, tông %d và %d", lech, x.Tong, mau.Tong)
	}
}

// Không bật gì thì tiếng không đổi một mẫu nào; bật mà chưa chỉnh gì thì chỉ trễ, không đổi tiếng.
func TestDiThang(t *testing.T) {
	x := New(48000)
	x.Set(Params{Nghe: true})
	goc := make([]float64, 48000)
	for i := range goc {
		goc[i] = .3*math.Sin(float64(i)*.03) + .2*math.Sin(float64(i*i%977))
	}
	chay := func() []float64 {
		l, r := append([]float64{}, goc...), append([]float64{}, goc...)
		for i := 0; i+128 <= len(l); i += 128 {
			x.Process(l[i:i+128], r[i:i+128])
		}
		return l
	}
	for i, v := range chay() {
		if v != goc[i] {
			t.Fatal("chưa bật mà tiếng đã đổi")
		}
	}
	x.Set(Params{Bat: true})
	out, tre := chay(), 2048
	for i := 10000; i < 47000; i++ {
		if math.Abs(out[i]-goc[i-tre]) > 1e-9 {
			t.Fatalf("mẫu %d lệch %g", i, out[i]-goc[i-tre])
		}
	}
}

func TestNhanh(t *testing.T) {
	x := New(48000)
	x.Set(Params{Bat: true, Tong: 2, Ca: 1, Chua: 4, Nghe: true})
	l, r, lau, bd := make([]float64, 128), make([]float64, 128), time.Duration(0), time.Now()
	for b := 0; b < 3750; b++ {
		for i := range l {
			l[i], r[i] = math.Sin(float64(b*128+i)*.05)*.3, math.Sin(float64(b*128+i)*.07)*.3
		}
		t0 := time.Now()
		x.Process(l, r)
		lau = max(lau, time.Since(t0))
	}
	d := time.Since(bd)
	t.Logf("%.1f%% một nhân, khối lâu nhất %v", d.Seconds()*10, lau)
	if d > 4*time.Second {
		t.Fatal("quá chậm")
	}
}
