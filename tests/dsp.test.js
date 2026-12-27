// Chạy: node --test
const { test } = require('node:test'), assert = require('node:assert'), fs = require('fs'), path = require('path');
const html = fs.readFileSync(path.join(__dirname, '../index.html'), 'utf8');
const src = html.match(/<script id="dsp">([\s\S]*?)<\/script>/)[1];
const { LoaXin, toneStages, coef, magDb } = new Function(src + ';return {LoaXin,toneStages,coef,magDb}')();
const FS = 48000;
const P = (o = {}) => ({ mode: 'big', bypass: false, vol: 1, pre: 1, sub: 0, bass: 0, deep: 0, virt: 0, voice: 0, treble: 0, width: 0, feed: 0, room: 0, level: 0, amp: 1, mega: 0, ...Object.fromEntries([...Array(10)].map((_, i) => ['eq' + i, 0])), ...o });
function run(p, fn, sec = 2, d = new LoaXin(FS)) {
  d.set(p); const n = Math.floor(FS * sec / 128) * 128, l = new Float32Array(n), r = new Float32Array(n), ol = new Float32Array(n), or = new Float32Array(n);
  for (let i = 0; i < n; i++) [l[i], r[i]] = fn(i);
  for (let i = 0; i < n; i += 128) d.process(l.subarray(i, i + 128), r.subarray(i, i + 128), ol.subarray(i, i + 128), or.subarray(i, i + 128));
  return { l, r, ol, or, d };
}
const sine = (f, a) => i => { const v = a * Math.sin(2 * Math.PI * f * i / FS); return [v, v]; };
// biên độ (dB) tại tần số f trong giây cuối
function lvl(x, f) { let c = 0, s = 0; const b = x.length - FS; for (let i = b; i < x.length; i++) { const w = 2 * Math.PI * f * i / FS; c += x[i] * Math.cos(w); s += x[i] * Math.sin(w); } return 20 * Math.log10(2 * Math.hypot(c, s) / FS + 1e-9); }

test('tiếng gốc giữ nguyên từng mẫu (chỉ trễ)', () => {
  const { l, ol, d } = run(P({ bypass: true, sub: 12 }), sine(440, .9), .5), n = d.lim.n;
  for (let i = n; i < l.length; i++) assert.equal(ol[i], l[i - n]);
});
test('mọi núm về 0 thì không đổi âm sắc', () => {
  for (const f of [40, 1000, 12000]) assert.ok(Math.abs(lvl(run(P(), sine(f, .3)).ol, f) - 20 * Math.log10(.3)) < .05);
});
test('đáp tuyến đo được khớp đường cong vẽ', () => {
  const p = P({ sub: 9, bass: 5, voice: 4, treble: 6, eq4: -5 });
  for (const f of [35, 100, 500, 2800, 12000]) {
    const want = toneStages(p).reduce((s, x) => s + magDb(coef(x[0], x[1], x[2], x[3], FS), f, FS), 0);
    assert.ok(Math.abs(lvl(run(p, sine(f, .02)).ol, f) + 33.979 - want) < .1, `${f} Hz`);
  }
});
test('không bao giờ vượt -1 dBFS dù vặn hết cỡ, mọi chế độ', () => {
  let seed = 1; const rnd = () => (seed = seed * 16807 % 2147483647) / 2147483647 * 2 - 1;
  const eq = Object.fromEntries([...Array(10)].map((_, i) => ['eq' + i, 12]));
  for (const mode of ['phone', 'small', 'big']) {
    const p = P({ mode, sub: 15, bass: 12, deep: 1, virt: 1, voice: 9, treble: 12, width: 1, feed: 1, room: 1, level: 1, amp: 5, mega: 1, ...eq });
    const { ol, or } = run(p, i => i % 24000 < 9000 ? [rnd(), rnd()] : [Math.sign(Math.sin(i * .008)), rnd() * .1], 3);
    for (const x of [ol, or]) for (const v of x) assert.ok(Number.isFinite(v) && Math.abs(v) <= .8913, String(v));
  }
});
test('bass ảo: 50 Hz sinh hài 100/150 Hz trên loa nhỏ', () => {
  const on = run(P({ mode: 'small', virt: 1 }), sine(50, .3)).ol, off = run(P({ mode: 'small' }), sine(50, .3)).ol;
  assert.ok(lvl(on, 100) > -20 && lvl(on, 150) > -25, `${lvl(on, 100)} ${lvl(on, 150)}`); assert.ok(lvl(off, 100) < -60);
});
test('tạo sub: 80 Hz sinh thêm 40 Hz', () => {
  const y = run(P({ deep: 1 }), sine(80, .3)).ol; assert.ok(lvl(y, 40) > -14, String(lvl(y, 40)));
  assert.ok(lvl(run(P(), sine(80, .3)).ol, 40) < -60);
});
test('hiệu ứng tắt hẳn khi hết nhạc', () => {
  const { ol } = run(P({ mode: 'phone', room: 1, feed: 1, deep: 1, virt: 1 }), i => i < FS ? sine(300, .5)(i) : [0, 0], 6);
  assert.ok(Math.max(...ol.slice(-4800).map(Math.abs)) < 1e-4);
});
test('đủ nhanh cho thời gian thực', () => {
  const t = process.hrtime.bigint(); run(P({ mode: 'phone', sub: 9, deep: 1, virt: 1, room: 1, level: 1 }), sine(100, .5), 10);
  const load = Number(process.hrtime.bigint() - t) / 1e10; console.log(`tải CPU: ${(load * 100).toFixed(1)}% một nhân`); assert.ok(load < .5);
});
test('chất âm các kiểu có sẵn đạt ngưỡng, mọi thiết bị', () => {
  const { measure, PRESETS, MODES } = require('./do-am-thanh.js');
  for (const mode in MODES) for (const n in PRESETS) {
    const m = measure(n, mode), at = `${n} / ${mode}: ${JSON.stringify(m)}`;
    assert.ok(m.pump > -1, 'bass kéo giọng xuống – ' + at); assert.ok(m.thd < .3, 'méo – ' + at);
    assert.ok(m.ess < 3, 'gắt – ' + at); assert.ok(m.mud < .5, 'đục – ' + at); assert.ok(m.sep > 10, 'lẫn trái phải – ' + at);
    if (!PRESETS[n][0].level) assert.ok(m.dyn > 21, 'mất độ động – ' + at);
  }
});
test('Nguyên bản không nén bass to', () => {
  assert.ok(Math.abs(lvl(run(P({ mode: 'big' }), sine(50, .85)).ol, 50) - 20 * Math.log10(.85)) < .05);
});
test('khuếch đại và Siêu bass có tác dụng thật, không rè', () => {
  const { measure } = require('./do-to-bass.js'), loa = { sub: 5, bass: 3, voice: 2, treble: 3 }, near = (a, b, e, t) => assert.ok(Math.abs(a - b) < e, `${t}: ${a}`);
  near(measure({ amp: 3 }, .2).loud, 9.54, .3, 'nhạc nhỏ 300%');
  assert.ok(measure({ amp: 5 }, .95).loud > 4, 'nhạc to 500%');
  assert.ok(measure({ ...loa, amp: 1.5 }, .95).loud > 0, 'mặc định không được nhỏ hơn tiếng gốc');
  const m = measure({ mega: 1 }, .2), n = measure({ mega: 1, amp: 1.5 }, .95);
  assert.ok(m.bass > 8 && m.loud > -.5, 'Siêu bass nhạc nhỏ ' + JSON.stringify(m)); assert.ok(n.bass > 3 && n.rel > 5, 'Siêu bass nhạc to ' + JSON.stringify(n));
  const q = require('./do-am-thanh.js'); for (const mode of ['phone', 'big']) { const r = q.measure('Loa xịn', mode, { amp: 3, mega: 1 }); assert.ok(r.thd < 1, 'méo ' + r.thd); }
});
