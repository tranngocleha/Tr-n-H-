// Bản 2.28: bass to không làm đục giọng, cú trống không kéo giọng và tiếng bass nhỏ theo lâu.
const { test } = require('node:test'), assert = require('node:assert'), fs = require('fs'), path = require('path');
const FS = 48000, N = FS * 7 >> 7 << 7, T = 2 * Math.PI / FS, q = require('./do-am-thanh.js');
const { LoaXin, Limiter, coef, Biquad } = new Function(fs.readFileSync(process.env.TRANG || path.join(__dirname, '../index.html'), 'utf8').match(/<script id="dsp">([\s\S]*?)<\/script>/)[1] + ';return { LoaXin, Limiter, coef, Biquad }')();
const nl = (y, f, a = 4 * FS) => { let c = 0, s = 0; const M = N - a; for (let i = a; i < N; i++) { const w = .5 - .5 * Math.cos(2 * Math.PI * (i - a) / M); c += y[i] * w * Math.cos(T * f * i); s += y[i] * w * Math.sin(T * f * i); } return c * c + s * s; };
// vạch phụ quanh giọng 1 kHz do tiếng trầm fb điều biến, dB
const duc = (y, fb) => 10 * Math.log10([-4, -3, -2, -1, 1, 2, 3, 4].reduce((e, k) => e + nl(y, 1000 + k * fb), 0) / nl(y, 1000));
test('bộ chống rè: bass vượt trần 30% vẫn không làm đục giọng, không vượt trần', () => {
  for (const fb of [35, 45, 60, 90]) { const L = new Limiter(FS, .8913), p = [0, 0], y = new Float64Array(N); for (let i = 0; i < N; i++) { p[0] = p[1] = Math.sin(T * fb * i) + .3 * Math.sin(T * 1000 * i); L.run(p); y[i] = p[0]; assert.ok(Math.abs(p[0]) <= .89131); }
    const d = duc(y, fb); if (process.env.XEM) console.log('limiter', fb, d.toFixed(1)); assert.ok(d < -65, `${fb} Hz: ${d.toFixed(1)} dB`); }
});
const chay = (p, x) => { const a = new Float64Array(N), b = new Float64Array(N), d = new LoaXin(FS); d.set(p); for (let i = 0; i < N; i += 128) d.process(...[x, x, a, b].map(y => y.subarray(i, i + 128))); return a; };
test('cả chuỗi: bass kéo dài không làm đục giọng – mọi thiết bị', () => {
  for (const [n, mode] of [['Nhạc trẻ', 'phone'], ['DJ / Vinahouse', 'big'], ['Nhạc trẻ', 'small']]) for (const fb of [45, 60]) {
    const y = chay({ ...q.params(n, mode), room: 0, deep: 0, virt: 0 }, Float64Array.from({ length: N }, (_, i) => .6 * Math.sin(T * fb * i) + .2 * Math.sin(T * 1000 * i))), d = duc(y, fb); if (process.env.XEM) console.log(mode, fb, d.toFixed(1)); assert.ok(d < -68, `${mode} ${fb} Hz: ${d.toFixed(1)} dB`); }
});
test('sau cú trống, giọng và tiếng bass trở lại nhanh', () => {
  const TR = FS * .6, x = Float64Array.from({ length: N }, (_, i) => { const b = i % TR; return .75 * Math.sin(T * 55 * b) * Math.exp(-b / FS * 22) + .16 * Math.sin(T * 80 * i) + .2 * Math.sin(T * 1000 * i); });
  const loc = (y, lo, hi) => { const k = [['HPQ', lo], ['HPQ', lo], ['LPQ', hi], ['LPQ', hi]].map(([t, f]) => new Biquad(coef(t, f, 0, .707, FS))); return y.map(v => { for (const c of k) v = c.run(v); return v; }); };
  for (const [n, mode] of [['Nhạc trẻ', 'phone'], ['EDM / Remix', 'big']]) {
    const y = chay({ ...q.params(n, mode), room: 0 }, x), do1 = (z, a, b) => { let e = 0; for (let i = 3 * TR; i + TR <= N; i += TR) for (let j = a * FS | 0; j < (b * FS | 0); j++) e += z[i + j] ** 2; return 10 * Math.log10(e / (b - a)); };
    const g = loc(y, 700, 1500), h = do1(g, .13, .2) - do1(g, .45, .59), z = loc(y, 65, 200), t = do1(z, .25, .35) - do1(z, .45, .59); if (process.env.XEM) console.log(n, 'giọng', h.toFixed(2), 'bass', t.toFixed(2));
    assert.ok(h > -.5, `${n}: giọng còn thấp ${h.toFixed(2)} dB`); assert.ok(t > -1.3, `${n}: bass còn thấp ${t.toFixed(2)} dB`);
  }
});
