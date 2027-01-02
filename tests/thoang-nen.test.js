// "Kiểu tiếng: Thoáng": nhạc không bị bóp. Trống trầm còn bật, điệp khúc còn to hơn đoạn nhẹ, giọng với trầm vẫn cân, không vượt trần; chọn "To" thì y hệt trước.
const { test } = require('node:test'), assert = require('node:assert'), fs = require('fs'), path = require('path'), q = require('./do-am-thanh.js');
const FS = 48000, T = 2 * Math.PI / FS, db = x => 10 * Math.log10(x + 1e-12);
const { LoaXin, Biquad, coef } = new Function(fs.readFileSync(path.join(__dirname, '../index.html'), 'utf8').match(/<script id="dsp">([\s\S]*?)<\/script>/)[1] + ';return { LoaXin, Biquad, coef }')();
const chay = (p, L, R) => { const n = L.length, a = new Float64Array(n), b = new Float64Array(n), d = new LoaXin(FS); d.set(p); for (let i = 0; i < n; i += 128) d.process(...[L, R, a, b].map(x => x.subarray(i, i + 128))); return a; };
const loc = (y, lo, hi) => { const k = [.541, 1.307].flatMap(z => [new Biquad(coef('HPQ', lo, 0, z, FS)), new Biquad(coef('LPQ', hi, 0, z, FS))]); return y.map(v => { for (const c of k) v = c.run(v); return v; }); };
const nl = (y, a, b) => { let e = 0; for (let i = a * FS | 0; i < b * FS; i++) e += y[i] * y[i]; return db(e / (b - a) / FS); };
// bài giả: trống trầm mỗi nửa giây trên nền bass ngân, giọng có hòa âm, hai bên có chút tiếng ồn; g(t) là độ to từng đoạn
// f1, f2: nốt của trống và của bass. Loa nhỏ không phát nổi 58 Hz nên dùng nốt cao hơn
function bai(giay, g, f1 = 58, f2 = 82) {
  let s = 7; const N = giay * FS, L = new Float64Array(N), R = new Float64Array(N), rnd = () => (s = s * 16807 % 2147483647) / 1073741823.5 - 1;
  for (let i = 0; i < N; i++) {
    const t = i / FS, k = i % 24000, m = .5 * Math.sin(T * f1 * k) * Math.exp(-k / 3500) + .09 * Math.sin(T * f2 * i) + .17 * (.6 + .4 * Math.sin(t * 9)) * (Math.sin(T * 330 * i) + .6 * Math.sin(T * 990 * i) + .3 * Math.sin(T * 1980 * i)), a = g(t);
    L[i] = a * (m + .02 * rnd()); R[i] = a * (m + .02 * rnd());
  } return [L, R];
}
const bat = (y, [lo, hi]) => { const x = loc(y, lo, hi), d = [], n = []; for (let t = 5; t < 10; t += .5) { d.push(nl(x, t + .005, t + .08)); n.push(nl(x, t + .35, t + .49)); } return d.reduce((a, b) => a + b) / d.length - n.reduce((a, b) => a + b) / n.length; };
const TO = bai(10, () => 1), NHO = bai(10, () => 1.3, 130, 165), DIEP = bai(24, t => t < 12 ? .35 : 1);

for (const mode of ['phone', 'small', 'big']) {
  const p = q.params('Tự động', mode), P = th => ({ ...p, thoang: th });
  test('trống trầm còn bật, không vượt trần: ' + mode, () => {
    const B = mode === 'small' ? NHO : TO, D = mode === 'small' ? [100, 230] : [35, 140];
    const a = chay(P(0), ...B), b = chay(P(1), ...B), c = chay(P(.5), ...B), v = bat(B[0], D), [x, y, z] = [a, b, c].map(o => bat(o, D)), can = o => nl(loc(o, ...D), 5, 10) - nl(loc(o, 300, 3000), 5, 10);
    if (process.env.XEM) console.log(mode, 'bật gốc', v.toFixed(1), 'To', x.toFixed(1), 'Vừa', z.toFixed(1), 'Thoáng', y.toFixed(1), '| cân trầm−giọng', can(a).toFixed(1), can(b).toFixed(1), '| to', nl(a, 5, 10).toFixed(1), nl(b, 5, 10).toFixed(1));
    assert.ok(y > x + 1 && z >= x - .1 && y >= z - .1, `bật ${x} ${z} ${y}`); assert.ok(Math.abs(can(a) - can(b)) < 2.5, `lệch cân ${can(a)} ${can(b)}`); assert.ok(b.every(s => Math.abs(s) < .9), 'vượt trần'); assert.ok(nl(b, 5, 10) > nl(a, 5, 10) - 4.5, 'nhỏ quá');
  });
  test('điệp khúc vẫn bùng lên: ' + mode, () => {
    const len = o => { const x = loc(o, 300, 3000); return nl(x, 15, 23) - nl(x, 4, 11); }, v = len(DIEP[0]), a = len(chay(P(0), ...DIEP)), b = len(chay(P(1), ...DIEP)); if (process.env.XEM) console.log(mode, 'nhẹ→điệp khúc: gốc', v.toFixed(1), 'To', a.toFixed(1), 'Thoáng', b.toFixed(1));
    assert.ok(b > a + 2 && b > .6 * v, `gốc ${v} To ${a} Thoáng ${b}`);
  });
}
test('Bass Cực đại: vẫn thoáng, giọng không bị kéo lùi thêm', () => {
  const p = { ...q.params('Tự động', 'big'), mega: 1 }, a = chay({ ...p, thoang: 0 }, ...TO), b = chay({ ...p, thoang: 1 }, ...TO), [x, y] = [a, b].map(o => bat(o, [35, 140])), g = nl(loc(b, 300, 3000), 5, 10) - nl(loc(a, 300, 3000), 5, 10);
  if (process.env.XEM) console.log('phone Cực đại: bật To', x.toFixed(1), 'Thoáng', y.toFixed(1), 'giọng', g.toFixed(1)); assert.ok(y > x + 1.5, `bật ${x} ${y}`); assert.ok(g > -3, 'giọng ' + g);
});
test('phim, Nguyên bản và khuếch đại 400%: nút Thoáng không đổi tiếng', () => {
  const [L, R] = TO.map(x => x.subarray(0, FS * 4)); for (const p of [q.params('Xem phim', 'big'), { ...q.params('Tự động', 'big'), amp: 4 }]) { const a = chay({ ...p, thoang: 1 }, L, R), b = chay({ ...p, thoang: 0 }, L, R); assert.ok(a.every((v, i) => Math.abs(v - b[i]) < 1e-9)); }
});
