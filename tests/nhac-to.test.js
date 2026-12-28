// Nhạc điện tử thu rất to, trầm dày: giọng và nhạc cụ không được bị trầm nuốt, trống không bị ép phẳng. Chạy: node --test
const { test } = require('node:test'), assert = require('node:assert'), fs = require('fs'), path = require('path');
const FS = 48000, N = FS * 12 >> 7 << 7, q = require('./do-am-thanh.js'), T = 2 * Math.PI / FS;
const nap = f => new Function(fs.readFileSync(f, 'utf8').match(/<script id="dsp">([\s\S]*?)<\/script>/)[1] + ';return {LoaXin,coef,Biquad}')();
const { LoaXin, coef, Biquad } = nap(process.env.HTML || path.join(__dirname, '../index.html'));
const loc = (x, ...k) => { const b = k.map(([t, f]) => new Biquad(coef(t, f, 0, .707, FS))); return x.map(v => { for (const c of b) v = c.run(v); return v; }); };
const db = x => { let e = 0; for (let i = FS * 5; i < N; i++) e += x[i] ** 2; return 10 * Math.log10(e / (N - FS * 5) + 1e-12); };
const X = Float64Array.from({ length: N }, (_, i) => { // trống 125 nhịp/phút, bass chạy liền, giọng và đàn nhỏ hơn hẳn
  const b = i % (FS * .48 | 0), kick = Math.sin(T * 50 * b + 6 * (1 - Math.exp(-b / FS * 40))) * Math.exp(-b / FS * 9) * .75, bass = Math.sin(T * 62 * i) * .3 * Math.min(1, b / FS * 8);
  return Math.max(-.98, Math.min(.98, kick + bass + [440, 660, 880, 1320, 1760].reduce((s, f, j) => s + Math.sin(T * f * i + j) * .03, 0))); });
const giong = x => loc(x, ['HPQ', 400], ['HPQ', 400], ['HPQ', 400], ['HPQ', 400], ['LPQ', 2500]);
const chay = p => { const a = new Float64Array(N), b = new Float64Array(N), d = new LoaXin(FS); d.set(p); for (let i = 0; i < N; i += 128) d.process(X.subarray(i, i + 128), X.subarray(i, i + 128), a.subarray(i, i + 128), b.subarray(i, i + 128)); return a; };
const g0 = db(giong(X));
for (const mode of ['phone', 'mix', 'big', 'small']) test('nhạc to, trầm dày: giọng không bị trầm nuốt – ' + mode, () => {
  for (const n of ['Tự động', 'Nhạc trẻ', 'DJ / Vinahouse', 'EDM / Remix', 'Rap / Hip-hop', 'Rock']) {
    const y = chay({ ...q.params(n, mode), cut: 0 }), d = db(giong(y)) - g0; if (process.env.XEM) console.log(mode, n, d.toFixed(1)); assert.ok(d > -2, `${n} ${mode}: giọng ${d.toFixed(1)} dB so với bản gốc`);
  }
});
test('trống đánh không làm giọng phập phồng theo – tai nghe, loa rời', () => {
  for (const mode of ['phone', 'mix', 'big']) for (const n of ['Tự động', 'DJ / Vinahouse', 'EDM / Remix', 'Rap / Hip-hop']) {
    const g = giong(chay({ ...q.params(n, mode), cut: 0 })), B = FS * .48 | 0, S = 8, e = Array(S).fill(0); // mức giọng theo từng phần của nhịp
    for (let i = Math.ceil(FS * 5 / B) * B; i + B <= N; i += B) for (let j = 0; j < B; j++) e[Math.min(S - 1, j * S / B | 0)] += g[i + j] ** 2;
    const d = e.slice(1).map(x => 10 * Math.log10(x)), r = Math.max(...d) - Math.min(...d); if (process.env.XEM) console.log('phập phồng', mode, n, r.toFixed(2)); assert.ok(r < 2.1, `${n} ${mode}: ${r.toFixed(2)} dB`);
  }
});
