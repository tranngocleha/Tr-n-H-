// Chạy: node --test
const { test } = require('node:test'), assert = require('node:assert'), fs = require('fs'), path = require('path');
const html = fs.readFileSync(path.join(__dirname, '../index.html'), 'utf8');
const src = html.match(/<script id="dsp">([\s\S]*?)<\/script>/)[1];
const { LoaXin, toneStages, coef, magDb } = new Function(src + ';return {LoaXin,toneStages,coef,magDb}')();
const FS = 48000;
const P = (o = {}) => ({ mode: 'big', bypass: false, vol: 1, pre: 1, sub: 0, bass: 0, deep: 0, virt: 0, voice: 0, treble: 0, width: 0, feed: 0, room: 0, level: 0, amp: 1, mega: 0, auto: 0, tl: 0, tp: 0, ta: 0, punch: 0, air: 0, vom: 0, thoai: 0, rung: 0, tiet: 0, phim: 0, ...Object.fromEntries([...Array(10)].map((_, i) => ['eq' + i, 0])), ...o });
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
test('bass ảo: 50 Hz sinh họa âm trong dải loa nhỏ phát được, không lẫn vào giọng', () => {
  const on = run(P({ mode: 'small', virt: 1 }), sine(50, .3)).ol, off = run(P({ mode: 'small' }), sine(50, .3)).ol;
  assert.ok(lvl(on, 150) > -20 && lvl(on, 200) < 0, `${lvl(on, 150)} ${lvl(on, 200)}`); assert.ok(lvl(off, 100) < -60);
  for (const f of [400, 450, 500, 600]) assert.ok(lvl(on, f) < lvl(on, 150) - 30, `họa âm lẫn vào giọng: ${f} Hz ${lvl(on, f)}`);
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
test('chất âm các kiểu có sẵn đạt ngưỡng, mọi thiết bị', async () => {
  const { PRESETS, MODES } = require('./do-am-thanh.js');
  // đo song song cho nhanh: mỗi luồng một phần thể loại
  const { Worker } = require('node:worker_threads'), jobs = Object.keys(MODES).map(m => [m, 0]).flatMap(([m, cut]) => Object.keys(PRESETS).map(n => [n, m, cut])), W = Math.max(2, Math.min(6, require('os').cpus().length));
  const out = (await Promise.all(Array.from({ length: W }, (_, w) => new Promise((ok, no) => new Worker(`const { parentPort: p, workerData: d } = require('node:worker_threads'), q = require(d.f); p.postMessage(d.j.map(([n, m, cut]) => [n, m + (cut ? ' cắt ' + cut : ''), q.measure(n, m, { amp: 1, auto: 0, cut })]))`, { eval: true, workerData: { f: path.join(__dirname, 'do-am-thanh.js'), j: jobs.filter((_, i) => i % W === w) } }).on('message', ok).on('error', no))))).flat();
  assert.equal(out.length, jobs.length);
  for (const [n, mode, m] of out) {
    const at = `${n} / ${mode}: ${JSON.stringify(m)}`;
    const manh = (PRESETS[n][0].mega || 0) >= 20; // nhóm bass mạnh cố ý dồn lực cho trầm nên được nới một chút
    assert.ok(m.pump > (manh ? -2 : -1), 'bass kéo giọng xuống – ' + at); assert.ok(m.thd < (manh ? 3 : 1), 'méo – ' + at);
    assert.ok(m.ess < 3, 'gắt – ' + at); assert.ok(m.mud < (mode === 'small' ? 3.5 : .5), 'đục – ' + at); if (mode === 'small' && manh) assert.ok(m.mud > 0, 'mỏng – ' + at); // loa nhỏ: phần thân 200–350 Hz phải dày hơn giọng một chút, không được mỏng if (mode === 'phone' || !/phim /i.test(n + ' ')) assert.ok(m.sep > 10, 'lẫn trái phải – ' + at); // phim qua loa: đo tại tai, xem xem-phim.test.js
    if (!PRESETS[n][0].level) assert.ok(m.dyn > (manh ? 17 : 21), 'mất độ động – ' + at);
  }
});
test('Nguyên bản không nén bass to', () => {
  assert.ok(Math.abs(lvl(run(P({ mode: 'big' }), sine(50, .85)).ol, 50) - 20 * Math.log10(.85)) < .05);
});
test('khuếch đại và Siêu bass có tác dụng thật, không rè', () => {
  const { measure } = require('./do-to-bass.js'), near = (a, b, e, t) => assert.ok(Math.abs(a - b) < e, `${t}: ${a}`);
  near(measure({ amp: 3 }, .2).loud, 9.54, .3, 'nhạc nhỏ 300%');
  assert.ok(measure({ amp: 5 }, .95).loud > 4, 'nhạc to 500%');
  const md = { ...require('./do-am-thanh.js').PRESETS['Tự động'][0] }; for (const k of ['width', 'room', 'punch', 'air', 'mega']) md[k] /= 100;
  assert.ok(measure({ ...md, amp: 1.5, auto: 1 }, .95).loud > -2.6, 'nhạc thu sẵn đã to: giọng chỉ được nhường bass một chút');
  const m = measure({ mega: 1 }, .2), n = measure({ mega: 1, amp: 1.5 }, .95);
  assert.ok(m.bass > 8 && m.loud > -.5, 'Siêu bass nhạc nhỏ ' + JSON.stringify(m)); assert.ok(n.bass > 3 && n.rel > 5, 'Siêu bass nhạc to ' + JSON.stringify(n));
  const q = require('./do-am-thanh.js'); for (const mode of ['phone', 'big']) { const r = q.measure('Tự động', mode, { amp: 3, mega: 1 }); assert.ok(r.thd < 7, 'méo ' + r.thd); }
});

// nhiễu có phổ theo đường chuẩn, rồi làm lệch đi như các bản thu thật
const { LoaXin: LX } = new Function(src + ';return {LoaXin}')();
function record(shape, gain = 1, sec = 12) {
  const n = FS * sec, bins = []; let s = 11; const rnd = () => (s = s * 16807 % 2147483647) / 2147483647;
  for (let f = 30; f < 16000; f *= 1.02) bins.push([f, 10 ** ((-5 * Math.log2(Math.max(f, 100) / 100) - 3 * Math.log2(Math.max(f, 4000) / 4000) + 10 * Math.log10(f * .02) - 18 * Math.log2(60 / Math.min(f, 60)) + shape(f)) / 20), rnd() * 6.28]);
  const x = new Float64Array(n); for (const [f, a, ph] of bins) { const w = 2 * Math.PI * f / FS, c = 2 * Math.cos(w); let y1 = a * Math.sin(ph - w), y2 = a * Math.sin(ph - 2 * w); for (let i = 0; i < n; i++) { const y = c * y1 - y2; x[i] += y; y2 = y1; y1 = y; } }
  let e = 0; for (const v of x) e += v * v; const g = .13 * gain / Math.sqrt(e / n); return x.map(v => v * g);
}
function autoOf(x, o = {}) {
  const d = new LX(FS), a = new Float64Array(128), b = new Float64Array(128); d.set(P({ auto: 1, ...o }));
  for (let i = 0; i + 128 <= x.length; i += 128) d.process(x.subarray(i, i + 128), x.subarray(i, i + 128), a, b); return d.ac.map(v => +v.toFixed(1));
}
test('tự cân: đúng hướng với từng kiểu bản thu', () => {
  const chuan = autoOf(record(() => 0)), duc = autoOf(record(f => f > 2000 ? -10 : 0)), mong = autoOf(record(f => f < 200 ? -10 : 0)), choi = autoOf(record(f => f > 5000 ? 9 : f > 2500 ? 6 : 0)), nho = autoOf(record(() => 0, .3)), cu = autoOf(record(f => f > 5500 ? -50 : f < 120 ? -40 : 0), { tl: -4, tp: 1, ta: -4 }); // với nút Nhạc cách mạng
  console.log(JSON.stringify({ chuan, duc, mong, choi, nho, cu }));
  assert.ok(chuan.slice(0, 3).every(v => Math.abs(v) < 1), 'bản chuẩn phải để yên');
  assert.ok(duc[1] > 1 && duc[2] > 1.4, 'bản đục'); assert.ok(mong[0] > 3 && Math.abs(mong[2]) < 1, 'bản thiếu trầm'); assert.ok(choi[2] < -2 && choi[1] < -.7, 'bản chói');
  assert.ok(nho[3] > chuan[3] + 2, 'bản nhỏ tiếng'); assert.ok(cu[2] < 1 && cu[0] < 1, 'bản cổ mất hẳn dải thì không tăng ồn');
});
test('tự cân: dân ca vốn ít trầm thì không bị thêm trầm như DJ', () => {
  const x = record(f => f < 200 ? -7 : 0); assert.ok(autoOf(x, { tl: -7 })[0] < .5); assert.ok(autoOf(x, { tl: 3 })[0] > 3);
});
test('mọi đoạn mã trong trang đúng cú pháp, thể loại nào cũng có mô tả', () => {
  const all = [...html.matchAll(/<script[^>]*>([\s\S]*?)<\/script>/g)].map(m => m[1]); assert.equal(all.length, 4); for (const c of all) new Function(c);
  const names = Object.keys(require('./do-am-thanh.js').PRESETS), about = html.match(/const ABOUT = \{[\s\S]*?\n\};/)[0]; for (const n of names) assert.ok(about.includes(`'${n}':`), n);
});
test('Siêu bass Cực đại: trầm sâu mạnh thêm mà không ù, giọng và tiếng sáng không tụt', () => {
  const { LoaXin: LX, toneStages: ts, smallHP: hp, coef: co, magDb: mg, Biquad: BQ } = new Function(html.match(/<script id="dsp">([\s\S]*?)<\/script>/)[1] + ';return {LoaXin,toneStages,smallHP,coef,magDb,Biquad}')();
  const q = require('./do-am-thanh.js'), n = 128 * 2600, x = new Float64Array(n); let s = 5, z = 0; // nhạc dày: ồn dốc xuống như nhạc thật, cộng trống 55 Hz và bass 110 Hz
  for (let i = 0; i < n; i++) { s = s * 16807 % 2147483647; z += ((s / 2147483647 * 2 - 1) - z) * .06; const t = i / 48000, b = t % .5; x[i] = .55 * z + .28 * Math.sin(6.2832 * 55 * b) * Math.exp(-b * 8) + .1 * Math.sin(6.2832 * 110 * t); }
  const dai = (y, lo, hi) => { const f = [.541, 1.307].flatMap(k => [new BQ(co('HPQ', lo, 0, k, 48000)), new BQ(co('LPQ', hi, 0, k, 48000))]); let e = 0; y.forEach((v, i) => { for (const b of f) v = b.run(v); if (i > 96000) e += v * v; }); return 10 * Math.log10(e); };
  for (const mode of ['small', 'big']) {
    const go = mega => { const p = { ...P({ mode }), ...q.PRESETS['Tự động'][0], mode, virt: q.MODES[mode][0].virt || 0, amp: 150, mega }; for (const k of ['width', 'room', 'punch', 'air', 'tiet', 'mega', 'virt', 'amp']) p[k] /= 100; let m = 0; for (let i = 0; i < 160; i++) m = Math.max(m, [...ts(p), ...(mode === 'small' ? hp(p) : [])].reduce((a, s) => a + mg(co(...s, 48000), 20 * 1000 ** (i / 159), 48000), 0)); p.pre = 10 ** (-m / 40);
      const d = new LX(48000), a = new Float64Array(n), b = new Float64Array(n); d.set(p); for (let i = 0; i < n; i += 128) d.process(x.subarray(i, i + 128), x.subarray(i, i + 128), a.subarray(i, i + 128), b.subarray(i, i + 128)); return { tram: dai(a, ...(mode === 'small' ? [100, 200] : [35, 90])), u: dai(a, 130, 300), giong: dai(a, 1000, 3000), sang: dai(a, 4000, 10000) }; };
    const a = go(55), b = go(100), k = Object.fromEntries(Object.keys(a).map(k => [k, +(b[k] - a[k]).toFixed(2)])), t = mode + JSON.stringify(k);
// bài này đã chạm trần sẵn: trầm và giọng không thể cùng to lên, nên loa lớn được phép xê dịch dưới 1 dB; bản 2.34 làm giọng tụt 1,7 dB
    const nho = mode === 'small'; assert.ok(k.tram > (nho ? .3 : -.3) && k.tram - k.giong > (nho ? -.3 : .3), 'trầm yếu đi ' + t); assert.ok(k.giong > (nho ? 0 : -1) && k.sang > (nho ? 0 : -1), 'giọng, tiếng sáng tụt ' + t); assert.ok(k.u - k.giong < (nho ? .5 : 0), 'ù ' + t);
  }
});
test('số phiên bản hiện trên màn hình khớp với bản Windows và Android', () => {
  const doc = f => require('fs').readFileSync(require('path').join(__dirname, '..', f), 'utf8'), v = html.match(/id="ban">([\d.]+)</)[1];
  assert.ok(['"file_version": "' + v + '.0.0"', '"FileVersion": "' + v + '.0"'].every(s => doc('windows/winres/winres.json').includes(s))); assert.ok(doc('windows/main.go').includes(`HinatechMusic ${v},`)); assert.ok(doc('android/build.sh').includes(`--version-name ${v} `));
});
test('giữ chỗ nhẹ – chỗ mạnh: điệp khúc vẫn to hơn hẳn đoạn hát nhỏ', () => {
  const x = record(() => 0, 1, 14); for (let i = 0; i < x.length; i++) { const t = i / FS; if (t > 6 && t < 11) x[i] *= .316; } // nhỏ đi 10 dB trong 5 giây
  const d = new LX(FS), y = new Float64Array(x.length), z = y.slice(); d.set(P({ auto: 1, amp: 1.5, pre: .8, sub: 3.5, bass: 2, treble: 2 }));
  for (let i = 0; i + 128 <= x.length; i += 128) d.process(x.subarray(i, i + 128), x.subarray(i, i + 128), y.subarray(i, i + 128), z.subarray(i, i + 128));
  const e = (a, b) => { let v = 0; for (let i = a * FS; i < b * FS; i++) v += y[i] ** 2; return 10 * Math.log10(v / (b - a)); }, diff = e(4, 5.9) - e(8, 10.9); assert.ok(diff > 8, 'chỉ còn ' + diff);
});
test('bài nhiều bass: nút DJ phải tăng bass thật, không để khuếch đại ép bass xuống', () => {
  const x = record(f => f < 120 ? 12 : 0, .7, 12), q = require('./do-am-thanh.js').PRESETS['DJ / Vinahouse'], o = { ...q[0] }; for (const k of ['width', 'deep', 'punch', 'amp', 'mega']) o[k] /= 100;
  const p = P({ auto: 1, ...o, eq3: -1.5, eq4: -1.5, pre: .6 }), d = new LX(FS), y = new Float64Array(x.length), z = y.slice(); d.set(p);
  for (let i = 0; i + 128 <= x.length; i += 128) d.process(x.subarray(i, i + 128), x.subarray(i, i + 128), y.subarray(i, i + 128), z.subarray(i, i + 128));
  const at = (s, f) => { let c = 0, w = 0, k = 2 * Math.PI * f / FS; for (let i = 5 * FS; i < 11 * FS; i++) { c += s[i] * Math.cos(k * i); w += s[i] * Math.sin(k * i); } return 5 * Math.log10(c * c + w * w) * 2; };
  const band = (lo, hi) => { let a = 0, n = 0; for (let f = 30; f < 16000; f *= 1.02) if (f > lo && f < hi) { a += at(y, f) - at(x, f); n++; } return a / n; }, rel = band(40, 100) - band(400, 1500); assert.ok(rel > 4, 'bass chỉ nổi thêm ' + rel);
});
test('nút Tự động phải cho bass nghe rõ là mạnh hơn, trên nhạc thường và nhạc đã to', () => {
  const { measure } = require('./do-to-bass.js'), o = { ...require('./do-am-thanh.js').PRESETS['Tự động'][0], amp: 150, auto: 1 }; o.mega ??= 0; for (const k of ['width', 'room', 'punch', 'air', 'tiet', 'amp', 'mega']) o[k] /= 100;
  const a = measure(o, .4), b = measure(o, .95); assert.ok(a.bass > 8 && a.rel > 2.5, 'nhạc thường ' + JSON.stringify(a)); assert.ok(b.rel > 2.5, 'nhạc to ' + JSON.stringify(b));
});

test('nút sửa nhanh: mỗi nút làm đúng việc của nó, mọi loại loa', () => {
  const FIX = new Function(html.match(/const FIX = \{[\s\S]*?\n\};/)[0] + ';return FIX')(), q = require('./do-am-thanh.js');
  const at = (mode, k, n, f) => { // đáp tuyến sau n lần bấm, so với giọng ở 1 kHz
    const p = { ...P({ mode }), ...q.PRESETS['Tự động'][0], mode, virt: q.MODES[mode][0].virt, amp: 150 }; for (const x of ['width', 'room', 'punch', 'air', 'tiet', 'mega', 'virt', 'amp']) p[x] /= 100;
    for (const [d, v, lo, hi] of FIX[k][1]) { assert.ok(d in p, d); p[d] = Math.max(lo, Math.min(hi, p[d] + v * n)); }
    const g = f => toneStages(p).reduce((s, x) => s + magDb(coef(x[0], x[1], x[2], x[3], FS), f, FS), 0); return { p, d: g(f) - g(1000) };
  };
  for (const mode of Object.keys(q.MODES)) {
    const go = (k, f) => [1, 5].map(n => at(mode, k, n, f).d - at(mode, k, 0, f).d), low = mode === 'small' ? 150 : 70;
    assert.ok(go('bass', low)[0] > .8 && go('bass', low)[1] > 4, 'bass ' + mode + go('bass', low)); assert.ok(go('duc', 240)[0] < -1.2, 'đục ' + mode); assert.ok(go('mong', 250)[0] > 1 && go('mong', 9000)[0] < -.2, 'mỏng ' + mode);
    assert.ok(go('giong', 2800)[0] > .8, 'giọng ' + mode); assert.ok(go('choi', 9000)[0] < -.6 && go('choi', 4000)[0] < -.6, 'chói ' + mode);
    assert.ok(go('re', 60)[0] < -1, 'rè ' + mode); assert.ok(at(mode, 'khac', 1, 60).p.amp > 1.8);
  }
});

test('mở lại nhiều lần thì cài đặt giữ nguyên; bản cũ được nâng cấp đúng một lần', () => {
  const grab = (a, b) => html.slice(html.indexOf(a), html.indexOf(b, html.indexOf(a))), q = require('./do-am-thanh.js');
  const TONE = html.match(/const TONE = .*/)[0], load = new Function('PRESETS', 'MODES', 'o', `${TONE}\nconst NAT = { s: o };\n` + grab('const theoLoa =', '\nlet dev = null') + '\nreturn S;');
  const open = o => JSON.parse(JSON.stringify(load(q.PRESETS, q.MODES, o)));
  const moi = open(null), tay = { ...moi, preset: '', sub: 9.5, punch: 33, air: 7, mega: 71, taste: { bass: 2 }, sua: { x: { bass: 2 } }, bu: { x: { v: [1] } } };
  let s = tay; for (let i = 0; i < 4; i++) { s = open(s); assert.deepEqual(s, tay, 'lần mở ' + (i + 1)); }
  const cu = { ...tay, preset: 'Nhạc trẻ', mega: 20, ver: 24 }, len = open(cu); assert.equal(len.mega, q.PRESETS['Nhạc trẻ'][0].mega); assert.deepEqual([len.taste, len.sua, len.bu, len.vol], [cu.taste, cu.sua, cu.bu, cu.vol]); assert.deepEqual(open(len), len);
});
test('Nguyên bản không đổi âm sắc ở mọi loại loa', () => {
  const q = require('./do-am-thanh.js');
  for (const mode of Object.keys(q.MODES)) for (const cut of [0, 200]) { const p = { ...q.params('Nguyên bản', mode), cut }; for (const f of [50, 100, 200, 285, 500, 1000, 3000, 9000, 14000]) { const d = toneStages(p).reduce((s, x) => s + magDb(coef(x[0], x[1], x[2], x[3], FS), f, FS), 0); assert.ok(Math.abs(d) < .01, `${mode} ${f} Hz: ${d}`); } }
});
