// Tính năng xem phim, thử trên cảnh phim giả lập. Chạy: node --test
const { test } = require('node:test'), assert = require('node:assert'), fs = require('fs'), path = require('path');
const html = fs.readFileSync(path.join(__dirname, '../index.html'), 'utf8'), FS = 48000, q = require('./do-am-thanh.js');
const { LoaXin, coef, Biquad } = new Function(html.match(/<script id="dsp">([\s\S]*?)<\/script>/)[1] + ';return {LoaXin,coef,Biquad}')();
const PHIM = Object.keys(q.PRESETS).filter(n => n === 'Xem phim' || n.startsWith('Phim ')), N = FS * 10 >> 7 << 7, T = 2 * Math.PI / FS;
const loc = (x, lo, hi) => { const b = [lo && ['HPQ', lo], lo && ['HPQ', lo], hi && ['LPQ', hi], hi && ['LPQ', hi]].filter(Boolean).map(([t, f]) => new Biquad(coef(t, f, 0, .707, FS))); return x.map(v => { for (const c of b) v = c.run(v); return v; }); };
const db = (x, a, b) => { let e = 0; for (let i = a * FS | 0; i < b * FS; i++) e += x[i] ** 2; return 10 * Math.log10(e / ((b - a) * FS) + 1e-12); };
// thoại ở giữa (giây 3–5), mưa hai bên suốt cảnh, nổ ở giây 7
let hat = 9; const rnd = () => (hat = hat * 16807 % 2147483647) / 2147483647 * 2 - 1;
const mua = [0, 1].map(() => loc(Float64Array.from({ length: N }, rnd), 400, 6000)), rung = loc(Float64Array.from({ length: N }, rnd), 0, 80);
const thoai = (i, t) => t > 3 && t < 5 ? [1, 2, 3, 4, 5, 6, 8, 10, 13, 16].reduce((s, h) => s + Math.sin(T * 150 * h * i + h) / h ** .7, 0) * .035 * (.6 + .4 * Math.sin(T * 4 * i)) : 0;
const no = (i, t) => t > 7 ? Math.exp(-(t - 7) * 3) * rung[i] * 4 : 0;
function canh(co = { thoai: 1, mua: 1, no: 1 }) { const L = new Float64Array(N), R = new Float64Array(N); for (let i = 0; i < N; i++) { const t = i / FS, m = (co.thoai ? thoai(i, t) : 0) + (co.no ? no(i, t) : 0) + rung[i] * .08; L[i] = m + (co.mua ? mua[0][i] * .03 : 0); R[i] = m + (co.mua ? mua[1][i] * .03 : 0); } return [L, R]; }
function chay(p, [L, R]) { const a = new Float64Array(N), b = new Float64Array(N), d = new LoaXin(FS); d.set(p); for (let i = 0; i < N; i += 128) d.process(...[L, R, a, b].map(x => x.subarray(i, i + 128))); return [a, b]; }
const giua = ([a, b]) => a.map((v, i) => (v + b[i]) / 2), ben = ([a, b]) => a.map((v, i) => (v - b[i]) / 2);
const phang = { ...q.params('Nguyên bản', 'phone'), bypass: false, mode: 'big', pre: 1 }, co = { vom: 0, thoai: 0, rung: 0 };
const X = canh(), goc = chay({ ...phang, ...co }, X);

test('vòm rạp: tiếng hai bên rộng hơn, thoại ở giữa giữ nguyên', () => {
  const y = chay({ ...phang, ...co, vom: 1 }, X); assert.ok(db(ben(y), 1, 3) - db(ben(goc), 1, 3) > 1, 'hai bên phải tỏa rộng hơn');
  const g = giua(y), g0 = giua(goc); assert.ok(Math.abs(db(g, 3, 5) - db(g0, 3, 5)) < .7, 'thoại đổi mức ' + (db(g, 3, 5) - db(g0, 3, 5)));
  const m = canh({ thoai: 1, no: 1 }), u = chay({ ...phang, ...co, vom: 1 }, m), v = chay({ ...phang, ...co }, m); assert.ok(u[0].every((x, i) => Math.abs(x - v[0][i]) < 1e-9), 'phim tiếng mono không được bị vang');
});
test('thoại rõ: chỉ nâng lúc có người nói, không nâng tiếng mưa', () => {
  const y = chay({ ...phang, ...co, thoai: 1 }, X), d = (a, b) => db(loc(giua(y), 1000, 3400), a, b) - db(loc(giua(goc), 1000, 3400), a, b);
  assert.ok(d(3.2, 5) > 2.5, 'thoại ' + d(3.2, 5)); assert.ok(d(1, 2.9) < 1, 'mưa ' + d(1, 2.9)); assert.ok(d(5.8, 6.9) < 1, 'sau khi nói xong ' + d(5.8, 6.9));
});
test('cảnh mạnh: tiếng nổ có lực hơn, lúc yên tĩnh không đổi', () => {
  const y = chay({ ...phang, ...co, rung: 1 }, X), d = (a, b) => db(loc(giua(y), 0, 100), a, b) - db(loc(giua(goc), 0, 100), a, b);
  assert.ok(d(7, 7.5) > 1.8, 'nổ ' + d(7, 7.5)); assert.ok(d(3, 6.9) < 1, 'yên ' + d(3, 6.9));
  const z = chay({ ...phang, ...co, rung: -1 }, X); assert.ok(db(loc(giua(z), 0, 100), 7, 7.5) - db(loc(giua(goc), 0, 100), 7, 7.5) < -3, 'Dịu phải giữ tiếng nổ nhỏ lại');
});
const cao = x => db(loc(x, 300, 8000), 1, 2.9);
test('mọi kiểu phim, mọi loại loa: thoại rõ hơn bản gốc, không vượt trần', () => {
  const r = {}; for (const n of PHIM) for (const mode of ['phone', 'small', 'big']) {
    const y = chay({ ...q.params(n, mode), cut: 0 }, X), noi = x => db(loc(giua(x), 300, 3400), 3.2, 5) - db(loc(ben(x), 300, 6000), 3.2, 5);
    let pk = 0; for (const z of y) for (const v of z) pk = Math.max(pk, Math.abs(v)); assert.ok(pk <= .8913, `${n} ${mode} đỉnh ${pk}`);
    const to = db(loc(giua(y), 300, 3400), 3.2, 5) - db(loc(giua(X), 300, 3400), 3.2, 5), day = db(giua(y), 7, 7.5) - db(giua(y), 3.2, 5) - (db(giua(X), 7, 7.5) - db(giua(X), 3.2, 5));
    r[`${n} ${mode}`] = { 'thoại to thêm': +to.toFixed(1), 'thoại so với hai bên': +(noi(y) - noi(X)).toFixed(1), 'nổ so với thoại': +day.toFixed(1), 'hai bên so với giữa (mưa)': +(cao(ben(y)) - cao(giua(y)) - cao(ben(X)) + cao(giua(X))).toFixed(1), 'mưa to thêm': +(cao(ben(y)) - cao(ben(X))).toFixed(1), 'nổ to thêm': +(db(y[0], 7, 7.5) - db(X[0], 7, 7.5)).toFixed(1) };
    assert.ok(to > 3, `${n} ${mode}: thoại ${to}`);
    if (n === 'Phim hành động' && mode !== 'small') assert.ok(day > -1.5, `${n} ${mode}: tiếng nổ bị ép ${day}`);
    if (n === 'Phim xem khuya') assert.ok(day < -8, `${n} ${mode}: tiếng nổ còn to ${day}`);
  }
  if (process.env.XEM) console.table(r);
});
