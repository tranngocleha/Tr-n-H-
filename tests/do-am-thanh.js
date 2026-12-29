// Đo từng kiểu âm theo các tiêu chí nghe. Chạy: node tests/do-am-thanh.js
const fs = require('fs'), path = require('path');
const html = fs.readFileSync(path.join(__dirname, '../index.html'), 'utf8'), FS = 48000;
const D = new Function(html.match(/<script id="dsp">([\s\S]*?)<\/script>/)[1] + ';return {LoaXin,toneStages,smallHP,coef,magDb,db2lin}')();
const grab = n => html.match(new RegExp(`const ${n} = \\{[\\s\\S]*?\\n\\};`))[0];
const { TONE, PRESETS, MODES, theoLoa } = new Function(html.match(/const TONE = .*/)[0] + grab('PRESETS') + grab('MODES') + html.match(/const theoLoa = .*/)[0] + '\nreturn {TONE,PRESETS,MODES,theoLoa}')();
const PCT = ['amp', 'mega', 'deep', 'width', 'room', 'level', 'virt', 'feed', 'punch', 'air', 'vom', 'thoai', 'rung', 'tiet'];
function resp(p, f) { return [...D.toneStages(p), ...(p.mode === 'small' ? D.smallHP(p) : [])].reduce((a, s) => a + D.magDb(D.coef(...s, FS), f, FS), 0); }
function params(preset, mode) {
  const p = { mode, bypass: false, vol: 1, amp: 100, mega: 0, ...TONE, ...MODES[mode][0], ...PRESETS[preset][0], ...theoLoa(mode, preset) };
  PCT.forEach(k => p[k] /= 100); PRESETS[preset][1].forEach((v, i) => p['eq' + i] = v);
  let m = 0; for (let i = 0; i < 160; i++) m = Math.max(m, resp(p, 20 * 1000 ** (i / 159)));
  p.pre = D.db2lin(-.5 * m); return p;
}
function run(p, fn, sec) {
  const d = new D.LoaXin(FS), n = Math.floor(sec * FS / 128) * 128, a = [0, 0, 0, 0].map(() => new Float32Array(n)); d.set(p);
  for (let i = 0; i < n; i++) [a[0][i], a[1][i]] = fn(i / FS);
  for (let i = 0; i < n; i += 128) d.process(...a.map(x => x.subarray(i, i + 128))); return [a[2], a[3]];
}
const S = (f, t) => Math.sin(2 * Math.PI * f * t), dup = v => [v, v];
function lvl(x, f, t0, t1) { let c = 0, s = 0, W = 0; const a = t0 * FS | 0, b = t1 * FS | 0; for (let i = a; i < b; i++) { const w = .5 - .5 * Math.cos(2 * Math.PI * (i - a) / (b - a)), k = 2 * Math.PI * f * i / FS; W += w; c += w * x[i] * Math.cos(k); s += w * x[i] * Math.sin(k); } return 20 * Math.log10(2 * Math.hypot(c, s) / W + 1e-9); }
const rms = (x, a, b) => { let s = 0; for (let i = a * FS | 0; i < (b * FS | 0); i++) s += x[i] ** 2; return 10 * Math.log10(s / ((b - a) * FS) + 1e-12); };
function measure(preset, mode, extra = {}) {
  const p = { ...params(preset, mode), ...extra }, m = {}; if (extra.mega) { let h = 0; for (let i = 0; i < 160; i++) h = Math.max(h, resp(p, 20 * 1000 ** (i / 159))); p.pre = D.db2lin(-.5 * h); }
  // bass đánh mạnh có làm giọng (1 kHz) tụt xuống không
  let [y] = run(p, t => dup(.12 * S(1000, t) + (t % 1 > .5 ? .75 * S(50, t) : 0)), 4);
  m.pump = lvl(y, 1000, 3.6, 3.95) - lvl(y, 1000, 3.2, 3.45);
  // méo hài khi bass to
  const q = { ...p, deep: 0, virt: 0, room: 0, ...(mode === 'small' && { mega: 0 }) }, f = mode === 'small' ? 110 : 50; [y] = run(q, t => dup(.9 * S(f, t)), 3);
  m.thd = 100 * Math.sqrt([2, 3, 4, 5, 6, 7].reduce((s, k) => s + 10 ** (lvl(y, f * k, 2, 3) / 10), 0)) / 10 ** (lvl(y, f, 2, 3) / 20);
  // âm "x, s" gắt: mức tăng ở 7 kHz so với 1 kHz khi hát to
  [y] = run(p, t => dup(.15 * S(1000, t) + .35 * S(7000, t)), 2); m.ess = lvl(y, 7000, 1, 2) - 20 * Math.log10(.35) - (lvl(y, 1000, 1, 2) - 20 * Math.log10(.15));
  // chênh lệch nhẹ/mạnh còn lại (gốc 24 dB)
  const mus = t => S(80, t) * .3 + S(400, t) * .3 + S(1500, t) * .2 + S(5000, t) * .1; [y] = run(p, t => dup(mus(t) * (t < 2 ? .063 : 1)), 4); m.dyn = rms(y, 3, 3.9) - rms(y, 1, 1.9);
  // bass ngưng nhanh hay ngân: thời gian giảm 30 dB
  [y] = run(p, t => dup(t < 1 ? .3 * S(60, t) : 0), 2); const r0 = rms(y, .5, .9); let t = 1; while (t < 1.9 && rms(y, t, t + .02) > r0 - 30) t += .005; m.decay = (t - 1) * 1000;
  // tách trái/phải ở 2 kHz
  const [a, b] = run(p, t => [.3 * S(2000, t), 0], 2); m.sep = lvl(a, 2000, 1, 2) - lvl(b, 2000, 1, 2);
  // lấn dải: phần 200–350 Hz bị bass kéo lên so với 1 kHz
  const loa = f => mode === 'small' ? -10 * Math.log10(1 + (Math.max(130, p.cut || 140) / f) ** 4) : 0; // loa nhỏ rơi 12 dB mỗi quãng tám dưới điểm cắt: tính tiếng thật sự ra khỏi loa
  m.mud = [200, 250, 300, 350].reduce((s, f) => s + resp(p, f) + loa(f), 0) / 4 - resp(p, 1000);
  return m;
}
module.exports = { measure, params, PRESETS, MODES };
if (require.main === module) for (const mode in MODES) {
  console.log('\n' + mode); console.table(Object.fromEntries(Object.keys(PRESETS).map(n => { const m = measure(n, mode); return [n, Object.fromEntries(Object.entries({ 'Giọng tụt (dB)': m.pump, 'Méo (%)': m.thd, 'Gắt 7k (dB)': m.ess, 'Độ động /24': m.dyn, 'Bass ngưng (ms)': m.decay, 'Tách T/P (dB)': m.sep, 'Đục (dB)': m.mud }).map(([k, v]) => [k, +v.toFixed(2)]))]; })));
}
