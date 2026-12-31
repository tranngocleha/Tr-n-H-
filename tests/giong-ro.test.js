// Bản 2.27: giọng ca không bị nền rộng lấn; loa nhỏ nghe được cú trống trầm.
const { test } = require('node:test'), assert = require('node:assert'), fs = require('fs'), path = require('path');
const FS = 48000, N = FS * 12 >> 7 << 7, T = 2 * Math.PI / FS, q = require('./do-am-thanh.js');
const { LoaXin, coef, Biquad } = new Function(fs.readFileSync(process.env.TRANG || path.join(__dirname, '../index.html'), 'utf8').match(/<script id="dsp">([\s\S]*?)<\/script>/)[1] + ';return { LoaXin, coef, Biquad }')();
const chay = (p, L, R) => { const a = new Float64Array(N), b = new Float64Array(N), d = new LoaXin(FS); d.set(p); for (let i = 0; i < N; i += 128) d.process(...[L, R, a, b].map(x => x.subarray(i, i + 128))); return { a, b, d }; };
const loc = (x, lo, hi) => { const k = [['HPQ', lo], ['HPQ', lo], ['LPQ', hi], ['LPQ', hi]].map(([t, f]) => new Biquad(coef(t, f, 0, .707, FS))); return x.map(v => { for (const c of k) v = c.run(v); return v; }); };
const db = (x, a = 6 * FS, b = N) => { let e = 0; for (let i = a; i < b; i++) e += x[i] ** 2; return 10 * Math.log10(e / (b - a) + 1e-12); };
let hat = 7; const on = () => (hat = hat * 16807 % 2147483647) / 1073741823.5 - 1;
// nền: dàn nhạc trái, phải khác nhau hẳn; giọng: nguyên âm có rung ở giữa; trống trầm
const nen = [0, 1].map(() => loc(Float64Array.from({ length: N }, on), 300, 4000).map(v => v * .16)), TR = FS * .5;
const giong = Float64Array.from({ length: N }, (_, i) => { let s = 0; for (let k = 2; k < 14; k++) s += Math.sin(T * 220 * k * i + 3 * k * Math.sin(T * 5.5 * i) / 5.5 * .5) / k; return .1 * s; });
const trong = Float64Array.from({ length: N }, (_, i) => { const b = i % TR; return .5 * Math.sin(T * 52 * b + 5 * (1 - Math.exp(-b / FS * 45))) * Math.exp(-b / FS * 10); });
const cong = (...x) => x[0].map((_, i) => x.reduce((s, y) => s + y[i], 0));
const giua = (a, b) => a.map((v, i) => (v + b[i]) / 2), ben = (a, b) => a.map((v, i) => (v - b[i]) / 2), tl = (a, b) => db(loc(giua(a, b), 500, 3500)) - db(loc(ben(a, b), 500, 3500));
for (const mode of ['phone', 'small', 'big']) test(`mở rộng hai bên không đẩy giọng ca lùi xuống dưới nền: ${mode}`, () => {
  const L = cong(nen[0], giong, trong), R = cong(nen[1], giong, trong);
  for (const n of ['Tự động', 'Nhạc trẻ', 'Bolero / nhạc vàng', 'Cải lương / vọng cổ']) {
    const o = chay({ ...q.params(n, mode), cut: 0 }, L, R), d = tl(o.a, o.b) - tl(L, R); if (process.env.XEM) console.log(mode, n, 'giọng so với nền', d.toFixed(2)); assert.ok(d > (mode === 'big' ? -1.5 : -1.25), `${n}: ${d.toFixed(2)} dB so với bản gốc`);
    assert.ok(o.a.every(v => Math.abs(v) <= .8913));
  }
});
test('không có người hát thì không đụng tới; xem phim cũng vậy', () => {
  const o = chay({ ...q.params('Nhạc trẻ', 'phone'), cut: 0 }, nen[0], nen[1]); if (o.d.gn) for (const b of o.d.gn) assert.ok(b.g < .02, 'nhạc nền: ' + b.g);
  const f = chay({ ...q.params('Xem phim', 'phone'), cut: 0 }, giong, giong); if (f.d.gn) for (const b of f.d.gn) assert.ok(b.g < .001, 'phim: ' + b.g);
});
test('loa nhỏ: cú trống trầm bật rõ ở dải loa phát được, tiếng bass ngân đều thì để yên', () => {
  const tr = Float64Array.from(trong, (v, i) => v + .035 * Math.sin(T * 208 * i)), o = chay({ ...q.params('Nhạc trẻ', 'small'), cut: 0 }, tr, tr), x = loc(o.a, 160, 320), y = loc(tr, 160, 320);
  const nhip = z => { let a = 0, b = 0; for (let i = 6 * FS; i + TR <= N; i += TR) { a += 10 ** (db(z, i, i + 2400) / 10); b += 10 ** (db(z, i + 14400, i + 24000) / 10); } return 10 * Math.log10(a / b); }, d = nhip(x) - nhip(y);
  if (process.env.XEM) console.log('nhịp', d.toFixed(2)); assert.ok(d > 7, d.toFixed(2));
  const deu = Float64Array.from({ length: N }, (_, i) => .4 * Math.sin(T * 55 * i) + .1 * Math.sin(T * 165 * i)), k = chay({ ...q.params('Nhạc trẻ', 'small'), cut: 0 }, deu, deu); if (k.d.ng !== undefined) assert.ok(k.d.ng < .01, 'bass ngân: ' + k.d.ng);
});
