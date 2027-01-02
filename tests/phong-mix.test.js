// Phòng mix karaoke: tách phần nhạc, đổi tông, dò tông, bè, chấm độ gọn, chấm điểm hát. Chạy: node --test
const { test } = require('node:test'), assert = require('node:assert'), fs = require('fs'), path = require('path');
const html = fs.readFileSync(path.join(__dirname, '../index.html'), 'utf8'), FS = 48000, T = 2 * Math.PI / FS, tap = i => html.match(new RegExp(`<script id="${i}">([\\s\\S]*?)<\\/script>`))[1];
const { NenHat, Mic, Biquad, coef } = new Function(tap('dsp') + tap('hatdsp') + tap('micdsp') + ';return { NenHat, Mic, Biquad, coef }')();
const doan = (a, b) => html.slice(html.indexOf(a), html.indexOf(b, html.indexOf(a))), { chamMix, ChamHat } = new Function(doan('function chamMix', 'const SUA_MIX') + doan('class ChamHat', 'let chamH') + ';return { chamMix, ChamHat }')();
const tao = (sec, f) => Float64Array.from({ length: sec * FS >> 7 << 7 }, (_, i) => f(i)), chay = (p, L, R) => { const h = new NenHat(FS); L = L.slice(); R = R.slice(); h.set(p); for (let i = 0; i < L.length; i += 128) h.process(L.subarray(i, i + 128), R.subarray(i, i + 128)); return { L, R, h }; };
const muc = (x, f, a = 2) => { let c = 0, s = 0; const n = x.length - a * FS; for (let i = a * FS; i < x.length; i++) { const w = .5 - .5 * Math.cos(2 * Math.PI * (i - a * FS) / n); c += x[i] * Math.cos(T * f * i) * w; s += x[i] * Math.sin(T * f * i) * w; } return 20 * Math.log10(4 * Math.hypot(c, s) / n + 1e-9); };

test('không bật thì nhạc không đổi một mẫu; bật mà chưa chỉnh thì chỉ trễ 43 ms', () => {
  const x = tao(2, i => .3 * Math.sin(T * 300 * i) + .1 * Math.sin(i * i % 977)), a = chay({ nghe: 1 }, x, x), b = chay({ bat: 1 }, x, x); assert.deepStrictEqual(a.L, x);
  for (let i = 20000; i < x.length; i++) assert.ok(Math.abs(b.L[i] - x[i - 2048]) < 1e-9, 'mẫu ' + i); assert.ok(2048 / FS < .045);
});
for (const n of [-5, -2, 1, 4]) test('đổi tông ' + n + ': đúng nốt, giữ độ to, hai bên loa không lẫn nhau', () => {
  const k = 2 ** (n / 12), { L, R } = chay({ bat: 1, tong: n }, tao(4, i => .3 * Math.sin(T * 440 * i) + .2 * Math.sin(T * 110 * i)), tao(4, i => .3 * Math.sin(T * 660 * i)));
  for (const [x, f, g] of [[L, 440, .3], [L, 110, .2], [R, 660, .3]]) { const d = muc(x, f * k) - 20 * Math.log10(g); assert.ok(Math.abs(d) < .5, `${f} Hz lệch ${d.toFixed(2)} dB`); } assert.ok(muc(L, 660 * k) < -50 && muc(R, 440 * k) < -50, 'hai bên lẫn nhau');
});
test('đổi tông: cú trống vẫn gọn, không kéo đuôi về trước', () => {
  let s = 1; const g = () => (s = s * 16807 % 2147483647) / 1073741823.5 - 1, x = tao(4, i => i % 24000 < 1500 ? g() * .5 * Math.exp(-(i % 24000) / 300) : 0), { L } = chay({ bat: 1, tong: 3 }, x, x), e = new Float64Array(250);
  for (let i = 2 * FS; i < L.length; i++) e[Math.floor((i - 2048 + 24000) % 24000 / 96)] += L[i] ** 2; let t = 0, gan = 0; e.forEach((v, j) => { t += v; if (j < 12 || j > 244) gan += v; }); assert.ok(gan / t > .8, 'năng lượng quanh cú trống ' + (gan / t).toFixed(2));
});
test('bớt ca sĩ: giọng ở giữa mất, đàn hai bên và bass còn; bài một kênh để nguyên', () => {
  const ca = i => .12 * (Math.sin(T * 440 * i) + .6 * Math.sin(T * 1320 * i)), L = tao(4, i => ca(i) + .15 * Math.sin(T * 65 * i) + .1 * Math.sin(T * 900 * i)), R = tao(4, i => ca(i) + .15 * Math.sin(T * 65 * i) - .03 * Math.sin(T * 900 * i) + .1 * Math.sin(T * 2200 * i)), a = chay({ bat: 1 }, L, R), b = chay({ bat: 1, ca: 1 }, L, R), d = (x, f) => muc(b[x], f) - muc(a[x], f);
  assert.ok(d('L', 440) < -18 && d('L', 1320) < -18, 'giọng còn ' + d('L', 440)); assert.ok(d('L', 65) > -.5, 'bass mất ' + d('L', 65)); assert.ok(d('L', 900) > -4 && d('R', 2200) > -4, `đàn mất ${d('L', 900)} ${d('R', 2200)}`);
  const m = tao(3, i => ca(i)), c = chay({ bat: 1, ca: 1 }, m, m); assert.ok(Math.abs(muc(c.L, 440) - muc(m, 440)) < .1);
});
test('chừa chỗ cho giọng: hạ dải lời hát, không đụng bass và tiếng sáng; kéo từng phần đúng số dB', () => {
  const x = tao(4, i => [60, 2000, 12000].reduce((a, f) => a + .1 * Math.sin(T * f * i), 0)), a = chay({ bat: 1 }, x, x).L, b = chay({ bat: 1, chua: 6 }, x, x).L, c = chay({ bat: 1, tram: 4, sang: -5 }, x, x).L, d = (y, f) => muc(y, f) - muc(a, f);
  assert.ok(Math.abs(d(b, 2000) + 6) < .7 && Math.abs(d(b, 60)) < .3 && Math.abs(d(b, 12000)) < 1.6, [60, 2000, 12000].map(f => d(b, f).toFixed(1)).join()); assert.ok(Math.abs(d(c, 60) - 4) < .4 && Math.abs(d(c, 12000) + 5) < .4 && Math.abs(d(c, 2000)) < .3);
});
test('dò tông: vòng hòa âm của từng giọng', () => {
  const bac = { t: [[0, 4, 7], [5, 9, 12], [7, 11, 14], [0, 4, 7]], m: [[0, 3, 7], [5, 8, 12], [7, 11, 14], [0, 3, 7]] };
  for (const [goc, k] of [[0, 't'], [9, 'm'], [5, 't'], [2, 'm'], [10, 't'], [6, 'm']]) {
    const x = tao(14, i => { const c = bac[k][Math.floor(i / FS) % 4]; let s = 0; for (const n of c) for (let h = 1; h < 5; h++) s += .06 / h * Math.sin(T * h * 440 * 2 ** ((goc + n - 9) / 12) * i); return s * Math.exp(-(i % FS) / 40000); }), { h } = chay({ nghe: 1 }, x, x); assert.strictEqual(h.tong, goc + (k === 'm' ? 12 : 0), `${goc}${k} nghe ra ${h.tong}`); assert.ok(h.chac > .2, 'chắc ' + h.chac);
  }
});

const giong = (f0, sec) => { const v = new Float64Array(sec * FS >> 7 << 7), q = [730, 1090, 2440].map((f, j) => new Biquad(coef('BPQ', f, 0, [7, 10, 13][j], FS))); let ph = 0, z = 0; for (let i = 0; i < v.length; i++) { ph = (ph + f0 / FS) % 1; const g = ph < .6 ? Math.sin(Math.PI * ph / .6) ** 2 : 0, d = g - z; z = g; q.forEach((b, j) => v[i] += b.run(d * 8) * [1, .7, .4][j]); } const p = v.reduce((a, x) => Math.max(a, Math.abs(x)), 0); return v.map(x => x * .3 / p); };
const MP = { to: 1, hut: .5, loc: .6, vang: 0, am: 0, sang: 0, tre: .2, lap: 0, phong: 1, tiNhai: 0, nen: 0 }, hat = (x, o) => { const m = new Mic(FS), L = new Float32Array(x.length), R = new Float32Array(x.length); m.set({ ...MP, ...o }); for (let i = 0; i < x.length; i += 128) m.block(x.subarray(i, i + 128), L.subarray(i, i + 128), R.subarray(i, i + 128)); return { L, R, m }; };
test('bè hát đúng bậc trong tông: La lên Đô ở Đô trưởng, lên Đô thăng ở La trưởng', () => {
  const x = giong(220, 3), cao = (o, f) => { const m = new Mic(FS), y = []; m.set({ ...MP, be: 1, beKieu: 'tren', ...o }); const k = m.beHat.bind(m), L = new Float32Array(128), R = new Float32Array(128); m.beHat = (s, i) => { k(s, i); y.push(m.bra[0]); }; for (let i = 0; i < x.length; i += 128) m.block(x.subarray(i, i + 128), L, R); return muc(Float64Array.from(y), f, 1.5); };
  for (const [t, dung, sai] of [[0, 261.63, 277.18], [9, 277.18, 261.63]]) { const a = cao({ tong: t }, dung * 3), b = cao({ tong: t }, sai * 3); assert.ok(a > b + 20, `tông ${t}: đúng ${a.toFixed(0)}, sai ${b.toFixed(0)}`); }
});
test('kéo giọng sang trái thì bên phải nhỏ đi; bè tỏa hai bên; không bật thì tiếng mic y như cũ', () => {
  const x = giong(196, 2), e = y => { let s = 1e-12; for (let i = FS; i < y.length; i++) s += y[i] ** 2; return 10 * Math.log10(s); }, a = hat(x, {}), b = hat(x, { pan: -.5 }), c = hat(x, { pan: 0, be: 0, beRong: .7, beKieu: 'ba', tong: 3 }); assert.ok(e(b.L) - e(b.R) > 5 && Math.abs(e(b.L) - e(a.L)) < .2); assert.deepStrictEqual(c.L, a.L);
  const d = hat(x, { be: 1, beKieu: 'ba', beRong: 1, tong: 3 }); let p = 0; for (let i = 0; i < d.L.length; i++) p = Math.max(p, Math.abs(d.L[i]), Math.abs(d.R[i]), isFinite(d.L[i]) ? 0 : 9); assert.ok(p <= .9, 'đỉnh ' + p); assert.ok(d.m.rm[1] > .1 * d.m.rm[0]);
});
test('bè không làm mic quá tải', () => { const x = giong(200, 4), t = process.cpuUsage(); hat(x, { be: 1, beKieu: 'ba', tong: 0, not: .5, vang: .5, tiNhai: .7, lap: .3 }); const u = process.cpuUsage(t), c = (u.user + u.system) / 4e4; console.log(`# tải ${c.toFixed(1)}% một nhân`); assert.ok(c < 40); });

test('độ gọn: chỉ đúng chỗ sai, bài đã cân thì điểm cao', () => {
  const tot = { d: 0, lan: -4, ca: -18, uot: -9, tram: 0 }; assert.ok(chamMix(tot).diem >= 95 && !chamMix(tot).loi.length);
  for (const [o, k] of [[{ d: -12 }, 'chim'], [{ d: 9 }, 'troi'], [{ lan: 4 }, 'lan'], [{ ca: -4 }, 'ca'], [{ ca: -4, dinh: true }, 'dinh'], [{ uot: 0 }, 'uot'], [{ tram: 11 }, 'tram'], [{ hu: true }, 'hu']]) { const r = chamMix({ ...tot, ...o }); assert.strictEqual(r.loi[0]?.[1], k); assert.ok(r.diem < 92, k + r.diem); }
  const sua = doan('const SUA_MIX', 'const dB10'); for (const k of ['chim', 'troi', 'lan', 'ca', 'dinh', 'uot', 'tram', 'hu']) assert.ok(new RegExp(`\\b${k}: \\(\\) =>`).test(sua), 'thiếu nút sửa ' + k);
});
test('chấm điểm hát: đúng nốt thì cao, lệch dần thì thấp dần, hát bừa thì thấp; bài thu lệch chuẩn không bị trừ', () => {
  let s = 5; const r = () => (s = s * 16807 % 2147483647) / 1073741823.5 - 1, NOT = [60, 62, 64, 65, 67, 69, 67, 64], cham = (le, goc = 0, bua) => { const c = new ChamHat(); for (let n = 0; n < 60; n++) { const cao = bua ? 60 + 6 * r() : NOT[n % 8] + goc + le * r(); for (let i = 0; i < 9; i++) c.them(cao + .12 * Math.sin(i * 2.2), 0); c.them(0, 0); } return c.diem(); };
  const a = cham(.05), b = cham(.4), c = cham(0, 0, true), d = cham(.05, .28); assert.ok(a >= 92, 'đúng nốt ' + a); assert.ok(b < a - 8 && b > c, `lệch ${b}`); assert.ok(c < 72, 'hát bừa ' + c); assert.ok(d >= 88, 'lệch chuẩn ' + d); assert.strictEqual(new ChamHat().diem(), null);
});
