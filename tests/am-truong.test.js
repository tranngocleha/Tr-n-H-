// Bản 2.36: tự cân âm trường. Hai bên hẹp thì nới phần ấm và phần thoáng, chừa dải giọng; đã rộng thì để yên; giọng ở giữa, vị trí nhạc cụ và độ to không đổi.
const { test } = require('node:test'), assert = require('node:assert'), fs = require('fs'), path = require('path');
const FS = 48000, N = FS * 9 >> 7 << 7, T = 2 * Math.PI / FS, q = require('./do-am-thanh.js');
const { LoaXin, coef, Biquad } = new Function(fs.readFileSync(process.env.TRANG || path.join(__dirname, '../index.html'), 'utf8').match(/<script id="dsp">([\s\S]*?)<\/script>/)[1] + ';return { LoaXin, coef, Biquad }')();
const chay = (p, L, R) => { const a = new Float64Array(N), b = new Float64Array(N), d = new LoaXin(FS); d.set(p); for (let i = 0; i < N; i += 128) d.process(...[L, R, a, b].map(x => x.subarray(i, i + 128))); return { a, b, d }; };
const loc = (x, lo, hi) => { const k = [['HPQ', lo], ['HPQ', lo], ['LPQ', hi], ['LPQ', hi]].map(([t, f]) => new Biquad(coef(t, f, 0, .707, FS))); return x.map(v => { for (const c of k) v = c.run(v); return v; }); };
const db = x => { let e = 0; for (let i = 5 * FS; i < N; i++) e += x[i] ** 2; return 10 * Math.log10(e / (N - 5 * FS) + 1e-12); };
let hat = 11; const on = () => (hat = hat * 16807 % 2147483647) / 1073741823.5 - 1, nen = () => { let z = 0; return Float64Array.from({ length: N }, () => (z += (on() - z) * .12)); };
const M = nen(), Z = nen(), tron = (m, s) => [0, 1].map(c => M.map((v, i) => m * v + (c ? -s : s) * Z[i])), DAI = [[200, 450], [7000, 13000]];
const rong = (a, b, d) => db(loc(a.map((v, i) => v - b[i]), ...d)) - db(loc(a.map((v, i) => v + b[i]), ...d));
const tat = p => ({ ...p, cut: 0 }), goc = d => { d.rn.forEach(b => Object.defineProperty(b, 'g', { get: () => 0, set() {} })); return d; }; // bản không nới, để so
const cu = (p, L, R) => { const a = new Float64Array(N), b = new Float64Array(N), d = goc(new LoaXin(FS)); d.set(p); for (let i = 0; i < N; i += 128) d.process(...[L, R, a, b].map(x => x.subarray(i, i + 128))); return { a, b, d }; };
for (const mode of ['phone', 'small', 'big']) test(`bản thu hẹp được nới rộng, bản thu đã rộng để yên, độ to giữ nguyên: ${mode}`, () => {
  const p = tat(q.params('Tự động', mode)), [L, R] = tron(.5, .13), x = chay(p, L, R), y = cu(p, L, R), noi = DAI.map(d => rong(x.a, x.b, d) - rong(y.a, y.b, d));
  if (process.env.XEM) console.log(mode, 'hẹp', noi.map(v => v.toFixed(2)), 'to', (db(x.a) - db(y.a)).toFixed(2), 'giữa', (db(x.a.map((v, i) => v + x.b[i])) - db(y.a.map((v, i) => v + y.b[i]))).toFixed(2));
  assert.ok(noi.every(v => v > 1.8 && v < 5), noi.join()); const g = rong(x.a, x.b, [900, 3000]) - rong(y.a, y.b, [900, 3000]); assert.ok(g < .3 && g > -1.2, 'dải giọng: nền hai bên không được to lên: ' + g); assert.ok(Math.abs(db(x.a) - db(y.a)) < .4); assert.ok(db(x.a.map((v, i) => v + x.b[i])) - db(y.a.map((v, i) => v + y.b[i])) > -.3, 'giọng ở giữa lùi');
  assert.ok(x.a.every(v => Math.abs(v) <= .8913) && x.b.every(v => Math.abs(v) <= .8913));
  const w = chay(p, ...tron(.35, .35)); assert.ok(w.d.rn.every(b => b.g < .03), 'đã rộng: ' + w.d.rn.map(b => b.g));
});
test('bản thu một kênh, thanh Rộng ở 0, xem phim: không đụng tới', () => {
  const mot = chay(tat(q.params('Tự động', 'big')), ...tron(.5, 0)); assert.ok(mot.d.rn.every(b => b.g < .01), 'một kênh: ' + mot.d.rn.map(b => b.g));
  for (const [ten, p] of [['rộng 0', { ...q.params('Tự động', 'big'), width: 0 }], ['phim', q.params('Xem phim', 'phone')]]) { const [L, R] = tron(.5, .13), a = chay(tat(p), L, R), b = cu(tat(p), L, R); let e = 0; a.a.forEach((v, i) => { e = Math.max(e, Math.abs(v - b.a[i])); }); assert.ok(e < 1e-9, ten + ' ' + e); }
});
test('vị trí đúng: đàn ở bên trái vẫn ở bên trái, không trôi, không ngược pha', () => {
  const [m, s] = tron(.5, .13), dan = Float64Array.from({ length: N }, (_, i) => .06 * Math.sin(T * 1250 * i)); // đàn lệch trái: trái 1, phải .4
  const L = m.map((v, i) => .2 * v + dan[i]), R = s.map((v, i) => .2 * v + .4 * dan[i]), o = chay(tat(q.params('Tự động', 'big')), L, R);
  const k = x => { let c = 0, z = 0; for (let i = 5 * FS; i < N; i++) { c += x[i] * Math.cos(T * 1250 * i); z += x[i] * Math.sin(T * 1250 * i); } return [c, z]; }, [a, b] = [k(o.a), k(o.b)], ben = 20 * Math.log10(Math.hypot(...a) / Math.hypot(...b)), pha = (a[0] * b[0] + a[1] * b[1]) / (Math.hypot(...a) * Math.hypot(...b));
  if (process.env.XEM) console.log('lệch trái', ben.toFixed(1), 'cùng pha', pha.toFixed(2)); assert.ok(ben > 7 && pha > .8, ben + ' ' + pha);
});
