// "Bớt giọng ca sĩ": giọng ở giữa phải mất hẳn, bass và nhạc cụ hai bên còn nguyên, bài một kênh không bị đụng. Và cú trống trầm không được kéo giọng tụt theo.
const { test } = require('node:test'), assert = require('node:assert'), fs = require('fs'), path = require('path'), q = require('./do-am-thanh.js');
const FS = 48000, N = FS * 7 >> 7 << 7, T = 2 * Math.PI / FS;
const { LoaXin, Biquad, coef } = new Function(fs.readFileSync(path.join(__dirname, '../index.html'), 'utf8').match(/<script id="dsp">([\s\S]*?)<\/script>/)[1] + ';return { LoaXin, Biquad, coef }')();
const chay = (p, L, R) => { const a = new Float64Array(N), b = new Float64Array(N), d = new LoaXin(FS); d.set(p); for (let i = 0; i < N; i += 128) d.process(...[L, R, a, b].map(x => x.subarray(i, i + 128))); return [a, b]; };
const not = (x, f) => { let c = 0, s = 0; for (let i = FS * 4; i < N; i++) { c += x[i] * Math.cos(T * f * i); s += x[i] * Math.sin(T * f * i); } return 20 * Math.log10(2 * Math.hypot(c, s) / (N - FS * 4) + 1e-9); };
const tao = f => Float64Array.from({ length: N }, (_, i) => f(i));

for (const mode of ['phone', 'small', 'big']) test('bớt giọng ca sĩ: ' + mode, () => {
  const giong = i => .12 * (Math.sin(T * 440 * i) + .6 * Math.sin(T * 1320 * i) + .3 * Math.sin(T * 2640 * i)), bass = i => .15 * Math.sin(T * 110 * i), dan = i => .06 * Math.sin(T * 880 * i);
  const L = tao(i => giong(i) + bass(i) + dan(i)), R = tao(i => giong(i) + bass(i) - .5 * dan(i)), p = { ...q.params('Tự động', mode), cut: 0 }, co = chay({ ...p, tach: 1 }, L, R), khong = chay(p, L, R);
  const doi = f => not(co[0], f) - not(khong[0], f), v = [440, 1320, 2640].map(doi), b = doi(110), d = doi(880); if (process.env.XEM) console.log(mode, 'giọng', v.map(x => x.toFixed(1)).join(), 'bass', b.toFixed(1), 'đàn', d.toFixed(1));
  assert.ok(v.every(x => x < -14), 'giọng còn: ' + v); assert.ok(b > -2, 'bass mất ' + b); assert.ok(d > -4, 'đàn hai bên mất ' + d);
});
test('bài thu một kênh: để nguyên', () => {
  const x = tao(i => .2 * Math.sin(T * 440 * i) + .15 * Math.sin(T * 90 * i)), p = q.params('Tự động', 'big'), a = chay({ ...p, tach: 1 }, x, x)[0], b = chay(p, x, x)[0]; let e = 0; a.forEach((v, i) => e = Math.max(e, Math.abs(v - b[i]))); assert.ok(e < 1e-9, 'lệch ' + e);
});
for (const mode of ['phone', 'big']) test('trống trầm đánh, giọng không tụt theo: ' + mode, () => {
  const x = tao(i => .1 * Math.sin(T * 700 * i) + .35 * Math.sin(T * 60 * i) * Math.exp(-(i % 24000) / 4000)), [a] = chay(q.params('Tự động', mode), x, x), f = [new Biquad(coef('HPQ', 450, 0, .7, FS)), new Biquad(coef('HPQ', 450, 0, .7, FS)), new Biquad(coef('LPQ', 1100, 0, .7, FS))], y = a.map(v => f.reduce((s, k) => k.run(s), v));
  const nl = (a, b) => { let e = 0, n = 0; for (let i = FS * 3; i < N; i++) if (i % 24000 >= a && i % 24000 < b) { e += y[i] * y[i]; n++; } return 10 * Math.log10(e / n); }, tut = nl(600, 3000) - nl(18000, 23500); if (process.env.XEM) console.log(mode, 'tụt', tut.toFixed(2)); assert.ok(tut > -3, 'giọng tụt ' + tut);
});
