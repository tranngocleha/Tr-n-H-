// dải trên 10 kHz: tiếng chũm chọe, xúc xắc nhỏ phải nổi lên cùng phần còn lại, nhưng âm "x, s" của người hát không được xì hơn
const { test } = require('node:test'), assert = require('node:assert'), fs = require('fs'), path = require('path'), { params } = require('./do-am-thanh.js');
const { LoaXin, Biquad, coef } = new Function(fs.readFileSync(path.join(__dirname, '../index.html'), 'utf8').match(/<script id="dsp">([\s\S]*?)<\/script>/)[1] + ';return { LoaXin, Biquad, coef }')();
const FS = 48000, N = FS * 6 - FS * 6 % 128;
const loc = (x, lo, hi) => { const b = [.541, 1.307].flatMap(q => [new Biquad(coef('HPQ', lo, 0, q, FS)), new Biquad(coef('LPQ', hi, 0, q, FS))]); return x.map(v => { for (const f of b) v = f.run(v); return v; }); };
const nl = x => { let e = 1e-12; for (let i = FS * 2; i < N; i++) e += x[i] * x[i]; return 10 * Math.log10(e); };
function ngau(s) { return () => ((s = Math.imul(s ^ s >>> 15, 2246822519) + 0x9e3779b9 | 0) >>> 0) / 2 ** 31 - 1; }
const chay = (mode, x, cu) => { const d = new LoaXin(FS), a = new Float64Array(N), b = new Float64Array(N); if (cu) d.ct.pop(); d.set(params('Tự động', mode)); for (let i = 0; i < N; i += 128) d.process(x.subarray(i, i + 128), x.subarray(i, i + 128), a.subarray(i, i + 128), b.subarray(i, i + 128)); return a; }; // cu: bỏ dải trên cùng, để so
const nen = i => [196, 247, 294, 392].reduce((s, f) => s + .07 * Math.sin(2 * Math.PI * f * i / FS) * (1 + .3 * Math.sin(i / 9000)), 0);
const DAI = [[10000, 15000], [5000, 8000], [150, 450]], them = (mode, x) => { const a = chay(mode, x), b = chay(mode, x, true); return DAI.map(d => nl(loc(a, ...d)) - nl(loc(b, ...d))); };

for (const mode of ['phone', 'big', 'small']) test('chũm chọe nổi rõ hơn, phần khác giữ nguyên: ' + mode, () => {
  const r = ngau(7), cao = loc(Float64Array.from({ length: N }, () => r()), 9000, 16000), x = Float64Array.from({ length: N }, (_, i) => nen(i) + .05 * cao[i] * Math.exp(-(i % 12000) / 2500));
  const [tren, , giua] = them(mode, x); if (process.env.XEM) console.log(mode, tren.toFixed(2), giua.toFixed(2)); assert.ok(tren > 1 && tren < 5, `trên 10 kHz thêm ${tren.toFixed(2)} dB`); assert.ok(Math.abs(giua) < .3, `phần ấm đổi ${giua.toFixed(2)} dB`);
});
// miệng cần chừng 30 ms để bật ra và khép lại âm này
test('âm x, s dài của người hát không bị xì thêm', () => {
  const r = ngau(9), xi = loc(Float64Array.from({ length: N }, () => r()), 5500, 15000), x = Float64Array.from({ length: N }, (_, i) => nen(i) * (i % 36000 < 9000 ? .2 : 1) + .25 * xi[i] * (i % 36000 < 9000 ? Math.min(1, i % 36000 / 1440, (9000 - i % 36000) / 1440) : 0));
  const a = chay('big', x), b = chay('big', x, true), v = nl(loc(a, 4500, 16000)) - nl(loc(b, 4500, 16000)); if (process.env.XEM) console.log('xì', v.toFixed(2)); assert.ok(v < .5, `cả dải xì 4,5–16 kHz to thêm ${v.toFixed(2)} dB`);
});
