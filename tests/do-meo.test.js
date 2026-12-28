// Độ sạch: chỉ đưa tiếng trầm vào (trống và bass dưới 120 Hz) rồi đo phần lẫn sang dải giọng 400–4000 Hz. Lẫn nhiều là nghe méo, rè.
// Mốc: bản 2.7 đo được −21 dB trên loa nhỏ, bản 2.10 (bị người nghe chê méo) −9 dB.
const { test } = require('node:test'), assert = require('node:assert'), fs = require('fs'), path = require('path');
const FILE = process.env.TRANG || path.join(__dirname, '../index.html'), html = fs.readFileSync(FILE, 'utf8'), FS = 48000;
const { LoaXin, coef, Biquad } = new Function(html.match(/<script id="dsp">([\s\S]*?)<\/script>/)[1] + ';return {LoaXin,coef,Biquad}')();
const q = require('./do-am-thanh.js');
const loc = (x, ...s) => { const b = s.map(([t, f, k]) => new Biquad(coef(t, f, 0, k, FS))); return x.map(v => { for (const c of b) v = c.run(v); return v; }); };
const dai = x => loc(x, ['HPQ', 400, .541], ['HPQ', 400, 1.307], ['HPQ', 400, .707], ['LPQ', 4000, .707]);
const db = x => { let e = 0; for (let i = FS; i < x.length; i++) e += x[i] ** 2; return 10 * Math.log10(e / (x.length - FS) + 1e-12); };
function lan(preset, mode, cut, nac = 0) {
  const n = FS * 4 >> 7 << 7, T = 2 * Math.PI / FS; let x = new Float64Array(n);
  for (let i = 0; i < n; i++) { const b = i % 24000; x[i] = .45 * Math.sin(T * 52 * b) * Math.exp(-b / 6000) + .2 * Math.sin(T * 65.4 * i) + .15 * Math.sin(T * 98 * i); }
  x = loc(x, ['LPQ', 120, .541], ['LPQ', 120, 1.307]); // bỏ tiếng "tách" ở đầu nhịp trống
  const p = { ...q.params(preset, mode), cut, room: 0, width: 0 }; for (const [k, v] of [['mega', .12], ['punch', .1], ['virt', .08]]) p[k] = Math.min(1, p[k] + v * nac);
  const a = new Float64Array(n), b = new Float64Array(n), d = new LoaXin(FS); d.set(p);
  for (let i = 0; i < n; i += 128) d.process(...[x, x, a, b].map(y => y.subarray(i, i + 128)));
  return db(dai(a)) - db(x);
}
for (const [mode, cut] of [['small', 0], ['small', 200], ['small', 250], ['phone', 0], ['mix', 0], ['big', 0]]) test(`tiếng trầm không làm méo dải giọng: ${mode}${cut ? ' cắt ' + cut : ''}`, () => {
  const o = {}; for (const n of ['Tự động', 'Nhạc trẻ', 'DJ / Vinahouse', 'EDM / Remix', 'Rap / Hip-hop', 'Rock', 'Xem phim', 'Phim hành động', 'Phim kinh dị']) for (const nac of [0, 3]) o[n + (nac ? ' +3 nấc' : '')] = +lan(n, mode, cut, nac).toFixed(1);
  if (process.env.TRANG || process.env.XEM) console.log(mode, cut, JSON.stringify(o)); for (const k in o) assert.ok(o[k] < (k.endsWith('nấc') ? -25 : -28), `${k}: ${o[k]} dB`);
});
