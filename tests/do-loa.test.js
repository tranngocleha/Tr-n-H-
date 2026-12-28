// Phép đo loa bằng micro, thử với loa và micro giả lập. Chạy: node --test
const { test } = require('node:test'), assert = require('node:assert'), fs = require('fs'), path = require('path');
const html = fs.readFileSync(path.join(__dirname, '../index.html'), 'utf8'), FS = 48000;
const { coef, Biquad } = new Function(html.match(/<script id="dsp">([\s\S]*?)<\/script>/)[1] + ';return {coef,Biquad}')();
const { toneTrack, judge } = new Function(html.match(/const TONES = [\s\S]*?(?=\/\* hết phần đo loa \*\/)/)[0] + ';return {toneTrack,judge}')();
const hp = (x, f, n) => { for (let k = 0; k < n; k++) { const b = new Biquad(coef('HPQ', f, 0, .707, FS)); x = x.map(v => b.run(v)); } return x; };
// speaker: tần số cắt, bậc (x12 dB), độ méo khi bị ép phát trầm; mic: tần số cắt, bậc; noise: mức ồn; delay: giây
function room({ cut = 40, order = 2, dist = 0, micCut = 20, micOrder = 1, noise = 3e-4, hum = 0, eq = [], delay = .12, gain = .1 }) {
  let x = Float64Array.from(toneTrack(FS)); let low = x; { const b = [0, 1].map(() => new Biquad(coef('LPQ', 150, 0, .707, FS))); low = x.map(v => b[1].run(b[0].run(v))); }
  let y = hp(x.map((v, i) => v + dist * (low[i] ** 2 * 2 + low[i] ** 3 * 8)), cut, order); y = hp(y, micCut, micOrder); for (const [f, g] of eq) { const b = new Biquad(coef('PK', f, g, 1.41, FS)); y = y.map(v => b.run(v)); }
  let s = 5; const rnd = () => (s = s * 16807 % 2147483647) / 2147483647 * 2 - 1, d = Math.round(delay * FS); let br = 0;
  return x.map((_, i) => gain * ((y[i - d] || 0) + .25 * (y[i - d - 400] || 0)) + noise * rnd() + (br += (rnd() - br) * .01) * noise * 4 + hum * Math.sin(2 * Math.PI * 50 * i / FS));
}
test('đo loa bằng micro: nhận đúng loa có và không có tiếng trầm', () => {
  for (const [what, o, want] of [
    ['loa laptop', { cut: 300, dist: 1 }, ['small']], ['loa laptop, micro kém trầm', { cut: 300, dist: 1, micCut: 100 }, ['small']], ['loa nhỏ cắt 150 Hz', { cut: 150, order: 3, dist: .3 }, ['small']],
    ['loa laptop, trễ 0,4 giây', { cut: 300, dist: 1, delay: .4 }, ['small']],
    ['dàn 2.1', { cut: 35 }, ['big']], ['loa kệ 6 inch', { cut: 55 }, ['big']], ['dàn 2.1, trễ 0,4 giây', { cut: 35, delay: .4 }, ['big']],
    ['dàn 2.1 nhưng micro kém trầm', { cut: 35, micCut: 120, micOrder: 2 }, ['big', 'mix']], ['dàn 2.1, micro cắt gắt 200 Hz', { cut: 35, micCut: 200, micOrder: 3 }, ['mix']],
    ['loa laptop, phòng có tiếng ù 50 Hz', { cut: 300, dist: 1, hum: .01 }, ['small', 'mix']], ['tai nghe, micro không nghe gì', { gain: 1e-5 }, [null]],
  ]) { const r = judge(room(o), FS); assert.ok(want.includes(r.mode), `${what}: ${JSON.stringify(r)}`); }
});

test('bù loa: cắt đúng chỗ loa lồi, nâng chỗ lõm, loa phẳng thì để yên', () => {
  const bu = o => judge(room(o), FS).bu, flat = bu({ cut: 35 }), loi = bu({ cut: 35, eq: [[4000, 9]] }), lom = bu({ cut: 35, eq: [[250, -8]] }), nho = bu({ cut: 300, dist: 1 });
  console.log(JSON.stringify({ flat, loi, lom, nho }));
  assert.ok(flat.every(v => Math.abs(v) < 1.6), 'loa phẳng'); assert.ok(loi[7] < -3 && Math.abs(loi[4]) < 1.6, 'loa lồi 4 kHz'); assert.ok(lom[3] > 2 && lom[3] <= 3.5, 'loa lõm 250 Hz');
  assert.ok(nho[2] === 0, 'loa nhỏ không phát nổi 125 Hz thì không ép'); assert.equal(judge(room({ gain: 1e-5 }), FS).mode, null);
});
test('cân bằng tai: người nghe chuẩn trên tai nghe lệch thì ra đúng phần bù', () => {
  const { CAN, BUOC, canBu, phon, xi } = new Function('const db2lin = d => 10 ** (d / 20);' + html.match(/const ISO = [\s\S]*?(?=\/\* hết phần cân bằng tai \*\/)/)[0] + ';return {CAN,BUOC,canBu,phon,xi}')();
  // tính ngược bằng công thức (2) với bảng 1 của ISO 226:2003: mức phát ở mọi dải phải cho đúng 60 phon
  for (const [f, a, u, t] of [[125, .349, -6.2, 22.1], [250, .301, -2, 11.4], [1000, .25, 0, 2.4], [2000, .243, -1, -1.3], [4000, .242, 1.2, -5.4], [8000, .254, -11.2, 12.6]]) {
    const e = l => (.4 * 10 ** ((l + u) / 10 - 9)) ** a, ln = 40 * Math.log10(e(phon(f)) - e(t) + .005135) + 94; assert.ok(Math.abs(ln - 60) < .1, `${f}: ${ln}`);
  }
  for (const [f] of CAN) assert.ok(Math.max(...xi(FS, f, 7).map(Math.abs)) < .95, 'vỡ tiếng ' + f);
  const lech = { 125: 5, 250: -4, 2000: 0, 4000: 6, 8000: -9 }, r = {};
  for (const [f] of CAN) { let x = 0; for (const b of BUOC) { const nghe = lech[f] + x; r[f] = x; if (Math.abs(nghe) < .8) break; x += nghe > 0 ? -b : b; r[f] = x; } }
  const v = canBu(r); console.log(JSON.stringify({ r, v })); assert.ok(v[2] < -2 && v[3] > 1.5 && v[6] === 0 && v[7] < -3 && v[8] > 3 && v[8] <= 4);
});

test('thử loa: tiếng nào cũng đủ to mà không vỡ, điểm cắt ra đúng loại loa', () => {
  const lay = n => html.match(new RegExp('^const ' + n + ' = .*', 'm'))[0];
  const m = new Function('db2lin', [lay('ISO'), lay('phon'), lay('BAC'), lay('bacTo'), lay('loaiLoa')].join('\n') + '\nreturn { BAC, bacTo, loaiLoa };')(d => 10 ** (d / 20));
  let truoc = 0; for (const f of m.BAC) { const v = m.bacTo(f); assert.ok(v > truoc && v < .9, `${f} Hz: ${v}`); truoc = v; }
  assert.deepEqual([200, 100, 63, 40].map(m.loaiLoa), ['small', 'small', 'mix', 'big']);
});
