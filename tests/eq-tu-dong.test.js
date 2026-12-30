// Bản 2.26: nút tự chỉnh Equalizer, và bản thu một kênh được tỏa ra hai bên.
const { test } = require('node:test'), assert = require('node:assert'), fs = require('fs'), path = require('path');
const html = fs.readFileSync(process.env.TRANG || path.join(__dirname, '../index.html'), 'utf8'), FS = 48000;
const cat = (a, b) => { const i = html.indexOf(a), j = html.indexOf(b, i); assert.ok(i > 0 && j > i, a); return html.slice(i, j); };
const dsp = html.match(/<script id="dsp">([\s\S]*?)<\/script>/)[1];
const eq = () => new Function(dsp + cat('const EQ_CHUAN', 'const eqT') + ';return { tinhEQ, EQ_CHUAN, EQ_THEM, EQ_BOT }')();
const T0 = { tl: 0, tp: 0, ta: 0 }, AC = [0, 0, 0, 0];
test('bài đã cân thì để yên, bài lệch thì kéo về gần cân, không quá tay', () => {
  const { tinhEQ, EQ_CHUAN, EQ_THEM, EQ_BOT } = eq(), nen = EQ_CHUAN.map((v, i) => v - 5 * (i - 5) - 40), lech = d => tinhEQ(nen.map((v, i) => v + (d[i] || 0)), T0, AC, 0);
  assert.ok(lech([]).every(v => Math.abs(v) < .2), '' + lech([])); assert.ok(lech([1, -1, 1, -1, 1, -1, 1, -1, 1, -1]).every(v => Math.abs(v) < .3));
  const a = lech([0, -7, -7]); assert.ok(a[1] > 2 && a[2] > 2, 'thiếu trầm: ' + a); const b = lech([0, 0, 0, 0, 0, 0, 0, 6, 6]); assert.ok(b[7] < -1.5 && b[8] < -1.5, 'chói: ' + b);
  const c = lech([0, 15, 15, 12]); assert.ok(c[1] >= -.8 && c[2] >= -.8 && c[3] >= -1.2 && c[1] < 0, 'nhiều trầm chỉ bớt rất ít, khỏi mỏng: ' + c);
  assert.ok(Math.abs(lech([0, 0, 0, 0, 0, 0, 0, 0, -30, -40])[9]) < .01, 'bản thu không có dải đó thì không tăng tiếng ồn');
  for (let k = 0; k < 300; k++) lech(Array.from({ length: 10 }, (_, i) => 25 * Math.sin(k * 7.3 + i * 2.1))).forEach((v, i) => assert.ok(v <= EQ_THEM[i] + 1e-9 && v >= -EQ_BOT[i] - 1e-9));
  assert.deepEqual(tinhEQ(nen.map((v, i) => v - (i < 3 ? 7 : 0)), T0, AC, 2).slice(0, 2), [0, 0], 'loa nhỏ không phát được hai dải thấp nhất');
});
test('phần bộ xử lý đã tự cân thì Equalizer không cộng thêm lần nữa', () => {
  const { tinhEQ, EQ_CHUAN } = eq(), x = EQ_CHUAN.map((v, i) => v - 5 * (i - 5) - 40 - (i < 3 ? 8 : 0)), a = tinhEQ(x, T0, AC, 0), b = tinhEQ(x, T0, [3, 0, 0, 0], 0); assert.ok(b[1] < a[1] - 2 && b[1] >= 0, a[1] + ' → ' + b[1]);
});
const { LoaXin } = new Function(dsp + ';return { LoaXin }')(), q = require('./do-am-thanh.js'), N = FS * 14 >> 7 << 7;
let hat = 1; const on = () => (hat = hat * 16807 % 2147483647) / 1073741823.5 - 1;
const chay = (p, l, r) => { const a = new Float64Array(N), b = new Float64Array(N), d = new LoaXin(FS); d.set(p); for (let i = 0; i < N; i += 128) d.process(...[l, r, a, b].map(y => y.subarray(i, i + 128))); return { a, b, mo: d.mo }; };
const nl = (a, b, s) => { let e = 0; for (let i = N - 4 * FS; i < N; i++) e += (a[i] + s * b[i]) ** 2; return 10 * Math.log10(e + 1e-12); };
const L = new Float64Array(N), R = new Float64Array(N); { let x = 0, y = 0; for (let i = 0; i < N; i++) { x += (on() - x) * .15; y += (on() - y) * .15; L[i] = .3 * x; R[i] = .3 * (.75 * x + .5 * y); } }
for (const mode of ['phone', 'small', 'big']) test(`bản thu một kênh nghe có hai bên, phần giữa giữ nguyên: ${mode}`, () => {
  const p = { ...q.params('Bolero / nhạc vàng', mode), room: 0 }, m = chay(p, L, L), k = chay({ ...p, width: 0 }, L, L), ben = nl(m.a, m.b, -1) - nl(m.a, m.b, 1); if (process.env.XEM) console.log(mode, m.mo, ben, nl(m.a, m.b, 1) - nl(k.a, k.b, 1));
  assert.ok(m.mo > .9 && ben > -19 && ben < -8, `hai bên so với giữa ${ben.toFixed(1)} dB`); assert.ok(Math.abs(nl(m.a, m.b, 1) - nl(k.a, k.b, 1)) < .7); assert.ok(nl(k.a, k.b, -1) - nl(k.a, k.b, 1) < -60, 'Độ rộng 0% thì không tỏa');
  assert.ok(m.a.every(v => Math.abs(v) <= .8913)); assert.ok(chay(p, L, R).mo < .05, 'bản thu hai kênh thì không đụng tới');
});
