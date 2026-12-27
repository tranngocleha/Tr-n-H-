// Phép đo loa bằng micro, thử với loa và micro giả lập. Chạy: node --test
const { test } = require('node:test'), assert = require('node:assert'), fs = require('fs'), path = require('path');
const html = fs.readFileSync(path.join(__dirname, '../index.html'), 'utf8'), FS = 48000;
const { coef, Biquad } = new Function(html.match(/<script id="dsp">([\s\S]*?)<\/script>/)[1] + ';return {coef,Biquad}')();
const { toneTrack, judge } = new Function(html.match(/const TONES = [\s\S]*?(?=\/\* hết phần đo loa \*\/)/)[0] + ';return {toneTrack,judge}')();
const hp = (x, f, n) => { for (let k = 0; k < n; k++) { const b = new Biquad(coef('HPQ', f, 0, .707, FS)); x = x.map(v => b.run(v)); } return x; };
// speaker: tần số cắt, bậc (x12 dB), độ méo khi bị ép phát trầm; mic: tần số cắt, bậc; noise: mức ồn; delay: giây
function room({ cut = 40, order = 2, dist = 0, micCut = 20, micOrder = 1, noise = 3e-4, hum = 0, delay = .12, gain = .1 }) {
  let x = Float64Array.from(toneTrack(FS)); let low = x; { const b = [0, 1].map(() => new Biquad(coef('LPQ', 150, 0, .707, FS))); low = x.map(v => b[1].run(b[0].run(v))); }
  let y = hp(x.map((v, i) => v + dist * (low[i] ** 2 * 2 + low[i] ** 3 * 8)), cut, order); y = hp(y, micCut, micOrder);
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
