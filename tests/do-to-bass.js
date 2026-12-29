// Đo độ to và lượng bass tăng thêm trên nhạc giả lập. Chạy: node tests/do-to-bass.js
const fs = require('fs'), path = require('path');
const html = fs.readFileSync(path.join(__dirname, '../index.html'), 'utf8'), FS = 48000;
const D = new Function(html.match(/<script id="dsp">([\s\S]*?)<\/script>/)[1] + ';return {LoaXin,toneStages,smallHP,coef,magDb,db2lin,Biquad}')();
// nhạc: trống 50 Hz, bass 65 Hz, giọng nhiều hài, hi-hat; đỉnh = peak
function music(peak, sec = 6) {
  let s = 7; const rnd = () => (s = s * 16807 % 2147483647) / 2147483647 * 2 - 1, n = FS * sec, L = new Float64Array(n), R = new Float64Array(n), T = 2 * Math.PI; let pk = 0;
  for (let i = 0; i < n; i++) {
    const t = i / FS, b = t % .5, h = t % .25, k = Math.sin(T * 50 * b) * Math.exp(-b * 9) * .6, bs = Math.sin(T * 65 * t) * .22 * Math.min(1, b * 6);
    let v = 0; for (let j = 1; j < 12; j++) v += Math.sin(T * 220 * j * t + 2 * Math.sin(T * 5 * t)) / j; v *= .17 * (.6 + .4 * Math.sin(T * .7 * t));
    const hh = rnd() * Math.exp(-h * 40) * .2; L[i] = k + bs + v + hh; R[i] = k + bs + v * .8 - hh * .6; pk = Math.max(pk, Math.abs(L[i]), Math.abs(R[i]));
  }
  for (const x of [L, R]) for (let i = 0; i < n; i++) x[i] *= peak / pk; return [L, R];
}
function band(x, lo, hi) { // RMS dB trong dải, bỏ 2 giây đầu
  const f = [], B = (t, fr) => [.541, 1.307].forEach(q => f.push(new D.Biquad(D.coef(t, fr, 0, q, FS)))); if (lo) B('HPQ', lo); if (hi) B('LPQ', hi);
  let e = 0; for (let i = 0; i < x.length; i++) { let v = x[i]; for (const b of f) v = b.run(v); if (i > 2 * FS) e += v * v; } return 10 * Math.log10(e / (x.length - 2 * FS));
}
function measure(o, peak, mode = 'big') {
  const p = { mode, bypass: false, vol: 1, sub: 0, bass: 0, deep: 0, virt: 0, voice: 0, treble: 0, width: 0, feed: 0, room: 0, level: 0, amp: 1, mega: 0, auto: 0, tl: 0, tp: 0, ta: 0, punch: 0, air: 0, vom: 0, thoai: 0, rung: 0, tiet: 0, phim: 0, ...Object.fromEntries([...Array(10)].map((_, i) => ['eq' + i, 0])), ...o };
  let m = 0; for (let i = 0; i < 160; i++) { const f = 20 * 1000 ** (i / 159); m = Math.max(m, [...D.toneStages(p), ...(mode === 'small' ? D.smallHP(p) : [])].reduce((a, s) => a + D.magDb(D.coef(...s, FS), f, FS), 0)); }
  p.pre = D.db2lin(-.5 * m); const [L, R] = music(peak), n = L.length, a = new Float64Array(n), b = new Float64Array(n), d = new D.LoaXin(FS); d.set(p);
  for (let i = 0; i + 128 <= n; i += 128) d.process(...[L, R, a, b].map(x => x.subarray(i, i + 128)));
  const lo = mode === 'small' ? [90, 260] : [30, 140], dB = x => band(a, ...x) - band(L, ...x); let pk = 0; for (const v of a) pk = Math.max(pk, Math.abs(v));
  return { loud: dB([300, 0]), bass: dB(lo), rel: dB(lo) - dB([300, 0]), pk };
}
module.exports = { measure };
if (require.main === module) for (const [name, peak] of [['nhạc nhỏ (đỉnh 0,2)', .2], ['nhạc to sẵn (đỉnh 0,95)', .95]]) {
  const row = (o, m) => { const r = measure(o, peak, m); return { 'Giọng/nhạc to thêm (dB)': +r.loud.toFixed(1), 'Bass to thêm (dB)': +r.bass.toFixed(1), 'Bass nổi hơn nhạc (dB)': +r.rel.toFixed(1), 'Đỉnh': +r.pk.toFixed(3) }; };
  console.log(name); console.table({ 'Loa xịn': row({ sub: 5, bass: 3, voice: 2, treble: 3 }), 'Bass tối đa cũ': row({ sub: 15, bass: 12 }), 'Bass tối đa cũ, loa nhỏ': row({ sub: 15, bass: 12, virt: .65 }, 'small'),
    'Khuếch đại 200%': row({ amp: 2 }), 'Khuếch đại 300%': row({ amp: 3 }), 'Khuếch đại 500%': row({ amp: 5 }), 'Siêu bass 50%': row({ mega: .5 }), 'Siêu bass 100%': row({ mega: 1 }), 'Siêu bass 100%, loa nhỏ': row({ mega: 1, virt: .65 }, 'small'), 'Siêu bass 100% + 300%': row({ mega: 1, amp: 3 }) });
}
