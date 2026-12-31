// Micro karaoke: lọc ồn, vá tiếng rè, chặn hú, hút tiếng. Chạy: node --test
const { test } = require('node:test'), assert = require('node:assert'), fs = require('fs'), path = require('path');
const html = fs.readFileSync(path.join(__dirname, '../index.html'), 'utf8'), FS = 48000, PI2 = 2 * Math.PI;
const dsp = html.match(/<script id="dsp">([\s\S]*?)<\/script>/)[1] + html.match(/<script id="micdsp">([\s\S]*?)<\/script>/)[1];
const { Mic, Biquad, coef } = new Function(dsp + ';return {Mic,Biquad,coef}')();
const KIEU = new Function('return ' + html.match(/const KIEU = (\{[\s\S]*?\n\});/)[1])();
const kieu = (n, o) => { const [vang, am, sang, tre, lap, phong, tiNhai, nen] = KIEU[n]; return { to: 1, hut: .5, loc: .6, vang: vang / 100, am, sang, tre, lap, phong, tiNhai, nen, ...o }; };
const MOC = { ...kieu('Mộc'), vang: 0, am: 0, sang: 0, nen: 0 };
const ngau = (s = 7) => () => (s = s * 16807 % 2147483647) / 2147483647 * 2 - 1;
const db = (x, a = 0, b = x.length / FS) => { let s = 1e-14, n = 0; for (let i = Math.round(a * FS); i < b * FS && i < x.length; i++, n++) s += x[i] * x[i]; return 10 * Math.log10(s / n); };
// giọng hát tổng hợp: xung thanh môn rung nhẹ qua cộng hưởng của nguyên âm, có phụ âm xì; cứ 3,5 giây nghỉ lấy hơi nửa giây
const giong = (sec => {
  const F = [[730, 1090, 2440], [270, 2290, 3010], [300, 870, 2240], [530, 1840, 2480], [570, 840, 2410]], N = [196, 220, 247, 294, 330, 294, 247, 220], rnd = ngau(9), nt = FS / 2, v = new Float64Array(sec * FS); let ph = 0, z = 0, bq = [];
  for (let i = 0; i < v.length; i++) {
    const k = Math.floor(i / nt), t = (i % nt) / nt, nghi = k % 7 === 6; if (i % nt === 0) bq = [...F[k % 5], 3500].map((f, j) => new Biquad(coef('BPQ', f, 0, [7, 10, 13, 14][j], FS)));
    ph = (ph + N[k % 8] * (1 + .012 * Math.sin(PI2 * 5.5 * i / FS)) / FS) % 1; const g = ph < .6 ? Math.sin(Math.PI * ph / .6) ** 2 : 0, d = g - z, am = nghi ? 0 : Math.min(1, Math.max(0, t - .14) * 20) * Math.min(1, (1 - t) * 12); z = g;
    bq.forEach((b, j) => v[i] += b.run(d * 8 * am + .002 * rnd() * am) * [1, .7, .4, .25][j]); if (!nghi && t < .13) v[i] += rnd() * .05 * Math.sin(Math.PI * t / .13) * (k % 2);
  }
  const pk = v.reduce((a, x) => Math.max(a, Math.abs(x)), 0); return v.map(x => x * .4 / pk);
})(9);
// chạy cả chuỗi; sach: tiếng ngay sau phần làm sạch, trước khi cân mức và chỉnh màu
function chay(x, p) {
  const m = new Mic(FS), ra = new Float64Array(x.length), sach = new Float64Array(x.length), L = new Float32Array(128), R = new Float32Array(128); m.set(p);
  const k = m.khung.bind(m); let i = 0; m.khung = () => { k(); sach.set(m.y, i); }; for (; i + 128 <= x.length; i += 128) { m.block(x.subarray(i, i + 128), L, R); for (let j = 0; j < 128; j++) ra[i + j] = Math.abs(L[j]) > Math.abs(R[j]) ? L[j] : R[j]; }
  return { m, ra, sach };
}
const TRE = 192, cat = x => { const c = new Mic(FS).cat; return x.map(s => c.reduce((s, b) => b.run(s), s)); };
function giongThat(goc, y, tu = 1) { const a = cat(goc); let p = 0, q = 0, e = 0; for (let i = tu * FS; i < a.length - TRE; i++) { p += a[i] * y[i + TRE]; q += a[i] * a[i]; } const g = p / q; for (let i = tu * FS; i < a.length - TRE; i++) e += (y[i + TRE] - g * a[i]) ** 2; return { snr: 10 * Math.log10(g * g * q / e), muc: 20 * Math.log10(g) }; }

test('micro: giọng sạch đi qua gần như nguyên vẹn, trễ không quá 6 ms', () => {
  const { sach, m } = chay(giong, MOC), r = giongThat(giong, sach); assert.ok(r.snr > 30 && Math.abs(r.muc) < .3, JSON.stringify(r)); assert.strictEqual(m.khoet.length, 0);
  assert.ok((TRE + m.lim.n) / FS < .006);
});
test('micro: lọc tiếng xì, tiếng quạt, tiếng ù điện mà giữ giọng', () => {
  const rnd = ngau(5); let br = 0; const w = 50.04 * PI2 / FS, im = 3 * FS;
  for (const [ten, f, giu] of [['xì', () => .012 * rnd(), 13], ['quạt', () => (br += (rnd() - br) * .02) * .09 + .004 * rnd(), 9], ['ù điện', i => .02 * Math.sin(2 * w * i) + .012 * Math.sin(3 * w * i + 1) + .008 * Math.sin(5 * w * i + 2) + .005 * Math.sin(9 * w * i), 13]]) {
    const n = new Float64Array(im + giong.length).map((_, i) => f(i)), g = new Float64Array(n.length); g.set(giong, im); const { sach } = chay(g.map((s, i) => s + n[i]), MOC), r = giongThat(g, sach, 3);
    const bot = db(n, 2, 3) - db(sach, 2, 3); assert.ok(bot > 22, `${ten}: chỉ bớt ${bot.toFixed(1)} dB lúc im`); assert.ok(r.snr > giu && r.muc > -1.5, ten + JSON.stringify(r));
  }
});
test('micro: nốt ngân 9 giây không bị coi là ồn hay hú', () => {
  const rnd = ngau(); let ph = 0; const x = new Float64Array(11 * FS).map((_, i) => { ph += PI2 * 220 * (1 + .004 * Math.sin(PI2 * 5 * i / FS)) / FS; let s = .003 * rnd(); if (i > FS && i < 10 * FS) for (let k = 1; k < 9; k++) s += .12 / k * Math.sin(k * ph); return s; });
  const { sach, m } = chay(x, MOC); assert.ok(Math.abs(db(sach, 2, 3) - db(sach, 9, 10)) < .5); assert.strictEqual(m.khoet.length, 0);
});
test('micro: vá chỗ vỡ tiếng và tiếng lách tách', () => {
  const to = giong.map(s => s * 4.8), v = chay(to.map(s => Math.max(-1, Math.min(1, s))), { ...MOC, loc: 0 }), truoc = giongThat(to, (() => { const c = cat(to.map(s => Math.max(-1, Math.min(1, s)))); return c.map((_, i) => c[i - TRE] || 0); })());
  const r = giongThat(to, v.sach); assert.ok(r.snr > truoc.snr + 5, `${truoc.snr} → ${r.snr}`);
  const lach = giong.slice(); for (let i = FS; i < lach.length; i += 4801) { lach[i] += .35; lach[i + 1] -= .3; lach[i + 2] += .15; } const q = giongThat(giong, chay(lach, { ...MOC, loc: 0 }).sach); assert.ok(q.snr > 32, JSON.stringify(q));
});
test('micro: hút tiếng kéo giọng nhỏ lên gần bằng giọng to', () => {
  const rnd = ngau(), nghe = (d, hut) => db(chay(giong.map(s => s * 10 ** (d / 20) + .0003 * rnd()), kieu('Karaoke', { hut })).ra, 5, 9), to = nghe(0, .5), nho = nghe(-20, .5);
  assert.ok(to - nho < 5, `to ${to}, nhỏ ${nho}`); assert.ok(nghe(-20, 1) >= nho && nghe(-20, 0) < nho - 6);
});
// vòng khép loa → phòng → micro, trễ 30 ms. Trả về mức tiếng lúc người hát nghỉ: còn to nghĩa là đang hú
function vong(G, hat, chong) {
  const rnd = ngau(hat), taps = Array.from({ length: 40 }, (_, i) => [Math.round(FS * (.03 + .000075 * i * i + Math.abs(rnd()) * .004)), rnd() * Math.exp(-i / 9)]), e = Math.hypot(...taps.map(t => t[1]));
  const m = new Mic(FS), n = 7 * FS, out = new Float64Array(n), x = new Float64Array(128), L = new Float32Array(128), R = new Float32Array(128); m.set({ ...kieu('Karaoke'), vang: 0 }); if (!chong) m.dat = () => { };
  for (let i = 0; i + 128 <= n; i += 128) { for (let j = 0; j < 128; j++) { let f = 0; for (const [d, a] of taps) f += a / e * (out[i + j - d] || 0); x[j] = Math.max(-1, Math.min(1, .5 * giong[i + j] + G * f + .0005 * rnd())); } m.block(x, L, R); for (let j = 0; j < 128; j++) out[i + j] = L[j]; }
  return db(out, 6.85, 7);
}
test('micro: chặn hú, cho phép để loa to hơn', () => {
  for (const hat of [3, 11, 29]) { const g = 10 ** (-9 / 20), co = vong(g, hat, true), khong = vong(g, hat, false); assert.ok(khong > -45, `vòng thử phải hú khi không chặn: ${khong}`); assert.ok(co < khong - 20, `phòng ${hat}: ${khong} → ${co}`); }
});
test('micro: nhạc từ loa lọt vào không bị khoét nhầm; mọi kiểu không vượt trần, không lỗi số', () => {
  const rnd = ngau(); for (const n of Object.keys(KIEU)) for (const d of [.003, 1, 30]) {
    const { ra, m } = chay(giong.subarray(0, 3 * FS).map(s => Math.max(-1, Math.min(1, s * d)) + .001 * rnd()), kieu(n, { to: 2, hut: 1 })); let mx = 0; for (const s of ra) { assert.ok(Number.isFinite(s)); mx = Math.max(mx, Math.abs(s)); } assert.ok(mx <= .8905, n + mx); assert.strictEqual(m.khoet.length, 0, n + d);
  }
});
test('micro: đủ nhanh để chạy trực tiếp', () => { const t = performance.now(); chay(giong, kieu('Karaoke')); assert.ok(performance.now() - t < 9000 * .4); });
