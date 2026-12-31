// Bản 2.29: trên loa nhỏ, trống và bass vang cùng lúc thì bass ảo vẫn ra đúng nốt, không trộn thành tiếng ù.
const { test } = require('node:test'), assert = require('node:assert'), fs = require('fs'), path = require('path');
const FS = 48000, W = 1 << 17, N = FS * 6 >> 7 << 7, q = require('./do-am-thanh.js');
const { LoaXin } = new Function(fs.readFileSync(process.env.TRANG || path.join(__dirname, '../index.html'), 'utf8').match(/<script id="dsp">([\s\S]*?)<\/script>/)[1] + ';return { LoaXin }')();
const chay = (x, p) => { const a = new Float64Array(N), b = new Float64Array(N), d = new LoaXin(FS); d.set(p); for (let i = 0; i < N; i += 128) d.process(...[x, x, a, b].map(v => v.subarray(i, i + 128))); return a; };
// tiếng không thuộc bồi âm của nốt nào, so với bồi âm đúng, dB (90–600 Hz)
function la(f1, f2, g) {
  const x = Float64Array.from({ length: N }, (_, i) => { const t = i / FS * 2 * Math.PI; return .3 * Math.sin(t * f1) + .3 * g * Math.sin(t * f2 + 1) + .02 * Math.sin(t * 1000); }), a = chay(x, { ...q.params('Nhạc trẻ', 'small'), room: 0 }), o = N - W; let dung = 0, sai = 0;
  for (let F = 90; F < 600; F += 1.5) {
    let c = 0, s = 0; const w = 2 * Math.PI * F / FS; for (let i = 0; i < W; i += 4) { const h = .42 - .5 * Math.cos(2 * Math.PI * i / W) + .08 * Math.cos(4 * Math.PI * i / W); c += a[o + i] * h * Math.cos(w * i); s += a[o + i] * h * Math.sin(w * i); }
    const gan = z => Math.abs(F / z - Math.round(F / z)) * z < 2.5; if (gan(f1) || gan(f2)) dung += c * c + s * s; else sai += c * c + s * s;
  }
  return 10 * Math.log10(sai / dung);
}
test('trống và bass cùng vang: tiếng lạ nhỏ hơn bồi âm đúng', () => {
  for (const [f1, f2, g, m] of [[41.2, 92.3, .7, -2.5], [55, 98, .7, -9], [49, 73.4, .5, -5]]) { const d = la(f1, f2, g); if (process.env.XEM) console.log(f1, f2, d.toFixed(1)); assert.ok(d < m, `${f1} + ${f2} Hz: ${d.toFixed(1)} dB`); }
});
test('bass nốt rất thấp vẫn nghe được trên loa nhỏ', () => {
  const x = Float64Array.from({ length: N }, (_, i) => .4 * Math.sin(2 * Math.PI * 43 * i / FS)), a = chay(x, q.params('Nhạc trẻ', 'small')); let e = 0; const o = N - W;
  for (const k of [3, 4]) { let c = 0, s = 0; const w = 2 * Math.PI * 43 * k / FS; for (let i = 0; i < W; i++) { c += a[o + i] * Math.cos(w * i); s += a[o + i] * Math.sin(w * i); } e += (c * c + s * s) * 2 / W / W; }
  const d = 10 * Math.log10(e); if (process.env.XEM) console.log('43 Hz → bồi âm 3, 4:', d.toFixed(1)); assert.ok(d > -14.3, d.toFixed(1));
});
