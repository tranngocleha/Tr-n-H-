// Độ bật của trống, đàn gảy và phần ghìm âm chói. Bản 2.23: kéo Lực trống từ 0 lên 100 mà snare nằm giữa hai loa không đổi.
const { test } = require('node:test'), assert = require('node:assert'), fs = require('fs'), path = require('path');
const html = fs.readFileSync(process.env.TRANG || path.join(__dirname, '../index.html'), 'utf8'), FS = 48000, T = 2 * Math.PI / FS;
const { LoaXin, coef, Biquad } = new Function(html.match(/<script id="dsp">([\s\S]*?)<\/script>/)[1] + ';return {LoaXin,coef,Biquad}')();
const q = require('./do-am-thanh.js');
function chay(p, x, soft) { const n = x.length, a = new Float64Array(n), b = new Float64Array(n), d = new LoaXin(FS); d.set(p); if (soft !== undefined) d.t.soft = d.p.soft = soft; for (let i = 0; i < n; i += 128) d.process(...[x, x, a, b].map(y => y.subarray(i, i + 128))); return a; }
const dai = (x, lo, hi) => { const s = ['HPQ', 'LPQ'].map((t, i) => new Biquad(coef(t, [lo, hi][i], 0, .707, FS))); return x.map(v => s[1].run(s[0].run(v))); };
const db = (x, a, b) => { let e = 0; for (let i = a; i < b; i++) e += x[i] ** 2; return 10 * Math.log10(e / (b - a) + 1e-12); };
const N = FS * 5 >> 7 << 7; let hat = 1; const on = () => (hat = hat * 16807 % 2147483647) / 1073741823.5 - 1;
// nền đàn đều, cứ nửa giây một tiếng trống snare ngắn, tất cả nằm giữa hai loa
const trong = () => { hat = 1; const x = new Float64Array(N); for (let i = 0; i < N; i++) { const b = i % 24000; x[i] = .05 * (Math.sin(T * 440 * i) + Math.sin(T * 1320 * i) + .6 * Math.sin(T * 3300 * i)) + .3 * on() * Math.exp(-b / 900); } return x; };
const cu = (x, tre) => { const y = dai(x, 700, 9000); let s = 0; for (let k = 5; k < 9; k++) s += db(y, k * 24000 + tre, k * 24000 + tre + 480) - db(y, k * 24000 - 7000 + tre, k * 24000 - 1000 + tre); return s / 4; };
for (const mode of ['small', 'phone', 'mix']) test(`kéo Lực trống thì trống snare ở giữa bật ra khỏi nền thêm rõ: ${mode}`, () => {
  const x = trong(), p = q.params('Nhạc trẻ', mode), tre = new LoaXin(FS).lim.n, g = cu(x, 0), k = v => cu(chay({ ...p, punch: v, tiet: 0 }, x), tre) - g;
  const a = k(0), b = k(p.punch), c = k(1); assert.ok(b > a + .7 && c > b + .3, [a, b, c].map(v => v.toFixed(2)).join(' → ')); if (process.env.XEM) console.log(mode, a, b, c);
});
test('một dải vọt lên gây chói thì được ghìm, âm cân đối thì để yên', () => {
  const p = { ...q.params('Nhạc trẻ', 'small'), punch: 0, tiet: 0, amp: 1, auto: 0 }, f = [1900, 2600, 3500, 4700, 6400], tre = new LoaXin(FS).lim.n;
  const x = loi => { const o = new Float64Array(N); for (let i = 0; i < N; i++) { o[i] = .08 * Math.sin(T * 500 * i); f.forEach((h, k) => o[i] += (k === 2 && i > N / 2 ? loi : 1) * .012 * Math.sin(T * h * i + k)); } return o; };
  const muc = (a, h) => { let c = 0, s = 0, n = 0; for (let i = N - FS; i < N; i++, n++) { c += a[i] * Math.cos(T * h * i); s += a[i] * Math.sin(T * h * i); } return 10 * Math.log10((c * c + s * s) / n / n); };
  const ghim = loi => { const d = [0, 1].map(z => { const y = chay(p, x(loi), z); // chỉ khác nhau ở phần làm dịu
    return muc(y, 3500) - muc(y, 500); }); return d[1] - d[0]; };
  const a = ghim(1), b = ghim(5); if (process.env.XEM) console.log(a, b); assert.ok(b < a - 2 && b > -7 && Math.abs(a) < 1, `cân đối ${a.toFixed(2)} dB, vọt lên ${b.toFixed(2)} dB`);
});
test('nốt sáo cao đứng một mình không bị ghìm, các nốt to đều nhau', () => {
  const p = { ...q.params('Dân ca', 'phone'), punch: 0, tiet: 0 };
  for (const h of [1900, 2600, 3500]) { const x = Float64Array.from({ length: N }, (_, i) => .1 * Math.sin(T * h * i) + .02 * Math.sin(T * 2 * h * i)), m = [0, 1].map(s => db(chay(p, x, s), N - FS, N)); assert.ok(Math.abs(m[1] - m[0]) < .5, `${h} Hz: ${(m[1] - m[0]).toFixed(2)} dB`); }
});
