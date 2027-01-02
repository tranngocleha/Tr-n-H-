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
function chay(x, p, nhac) { // nhac: độ to của nhạc đang phát (dB), nếu có
  const m = new Mic(FS), ra = new Float64Array(x.length), sach = new Float64Array(x.length), L = new Float32Array(128), R = new Float32Array(128); m.set(p);
  const k = m.khung.bind(m); let i = 0; m.khung = () => { k(); sach.set(m.y, i); }; for (; i + 128 <= x.length; i += 128) { if (nhac !== undefined && i % 3072 === 0) m.nhac(nhac); m.block(x.subarray(i, i + 128), L, R); for (let j = 0; j < 128; j++) ra[i + j] = Math.abs(L[j]) > Math.abs(R[j]) ? L[j] : R[j]; }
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
test('tự cân giọng: giọng ù, nghẹt, chói được kéo về gần nhau; giọng cân sẵn thì ít đụng', () => {
  const meo = (x, ...k) => { const b = new Biquad(coef(...k, FS)); return x.map(s => b.run(s)); }, rnd = ngau(), can = x => Array.from(chay(x.map(s => s + .0005 * rnd()), { ...MOC, tu: 1 }).m.gg), goc = can(giong);
  const u = can(meo(giong, 'LSC', 260, 10, .7)), ngh = can(meo(giong, 'HSC', 2200, -9, .7)), choi = can(meo(giong, 'HSC', 3500, 10, .7));
  assert.ok(u[0] + u[1] < goc[0] + goc[1] - 1.5, `ù: ${goc} → ${u}`); assert.ok(ngh[4] > goc[4] + 1.5, `nghẹt: ${goc[4]} → ${ngh[4]}`); assert.ok(choi[4] < goc[4] - 1.5, `chói: ${goc[4]} → ${choi[4]}`);
  for (const g of [goc, u, ngh, choi]) g.forEach(x => assert.ok(x >= -5 && x <= 4.5)); assert.ok(can(giong.map(() => 0)).every(x => Math.abs(x) < .1), 'không hát thì không chỉnh');
  assert.ok(Array.from(chay(giong, MOC).m.gg).every(x => !x), 'tắt thì không chỉnh');
});
// giọng "a" hát sáu nốt từ La trầm tới Rê cao, mỗi nốt một giây, lệch cent phần trăm nửa cung
const NOT = [46, 51, 57, 62, 69, 74], hatNot = (cent, rung = 0) => { const rnd = ngau(), bq = [730, 1090, 2440].map(f => new Biquad(coef('BPQ', f, 0, 8, FS))); let ph = 0, z = 0; return new Float64Array(6 * FS).map((_, i) => { const f = 440 * 2 ** ((NOT[i / FS | 0] - 69 + (cent + rung * Math.sin(PI2 * 5.5 * i / FS)) / 100) / 12); ph = (ph + f / FS) % 1; const g = ph < .6 ? Math.sin(Math.PI * ph / .6) ** 2 : 0, d = g - z; z = g; return bq.reduce((a, b) => a + b.run(d * (2 + 660 / f)), 0) * Math.min(1, i % FS / 900, (FS - i % FS) / 900) + .0005 * rnd(); }); };
// độ lệch đo bằng cách dò sáu họa âm, không dùng bộ dò nốt của ứng dụng
const lech = (y, s) => { const f0 = 440 * 2 ** ((NOT[s] - 69) / 12); let best = 0, at = 0; for (let c = -90; c <= 90; c += 3) { let e = 0; for (let h = 1; h <= 6; h++) { const w = PI2 * f0 * 2 ** (c / 1200) * h / FS; let C = 0, Q = 0; for (let i = (s + .5) * FS | 0; i < (s + .9) * FS; i++) { C += y[i] * Math.cos(w * i); Q += y[i] * Math.sin(w * i); } e += C * C + Q * Q; } if (e > best) { best = e; at = c; } } return at; };
test('chỉnh đúng nốt: kéo giọng lệch về đúng nốt, tắt thì để nguyên', () => {
  for (const c of [36, -30]) { const x = hatNot(c), het = chay(x, { ...MOC, not: 1 }).ra, vua = chay(x, { ...MOC, not: .5 }).ra, tat = chay(x, MOC).ra; NOT.forEach((_, s) => { const a = Math.abs(lech(het, s)), b = Math.abs(lech(vua, s)), t = Math.abs(lech(tat, s)); assert.ok(a <= 6 && b < Math.abs(c) * .75 && t > Math.abs(c) - 4, `nốt ${s}: ${t} → ${b} → ${a}`); }); }
});
test('chỉnh đúng nốt: không thêm tiếng lách tách, giọng đúng sẵn gần như giữ nguyên', () => {
  // phần nằm ngoài họa âm so với bản không chỉnh
  const ban = (y, cent) => { let te = 1e9; for (let s = 1; s < 5; s++) { const n = .4 * FS | 0, a = (s + .5) * FS | 0, f = 440 * 2 ** ((NOT[s] - 69 + cent / 100) / 12), W = new Float64Array(n).map((_, i) => 1 - Math.cos(PI2 * i / n)); let tong = 0, hoa = 0; for (let i = 0; i < n; i++) tong += (y[a + i] * W[i]) ** 2; for (let h = 1; h * f < 9000; h++) for (let k = -2; k <= 2; k++) { const w = PI2 * (h * f / FS + k / n); let C = 0, Q = 0; for (let i = 0; i < n; i++) { C += y[a + i] * W[i] * Math.cos(w * i); Q += y[a + i] * W[i] * Math.sin(w * i); } hoa += 2 * (C * C + Q * Q) / n; } te = Math.min(te, 10 * Math.log10(hoa / Math.max(1e-12, tong - hoa))); } return te; };
  const x = hatNot(30), goc = ban(chay(x, MOC).ra, 30), sau = ban(chay(x, { ...MOC, not: 1 }).ra, 0); assert.ok(sau > goc - 1, `sạch ${goc} → ${sau} dB`); const q = chay(hatNot(0, 25), { ...MOC, not: .5 }), g = chay(hatNot(0, 25), MOC); assert.ok(Math.abs(db(q.ra, 1, 5) - db(g.ra, 1, 5)) < .5);
});
// mic Bluetooth giả lập: chỉ thu tới 7 kHz, cứ khoảng 0,3 giây rớt một gói 7,5 ms
const hepBT = (x, rot = 1) => { const b = [.51, .6, .9, 2.56, .51, .6, .9, 2.56].map(q => new Biquad(coef('LPQ', 7000, 0, q, FS))), r = ngau(5), y = x.map(s => b.reduce((s, c) => c.run(s), s + 4e-4 * r())), khe = []; if (rot) for (let i = FS; i < y.length - 960; i += Math.round(FS * (.3 + .1 * r()))) { y.fill(0, i, i + 360); khe.push(i); } return { y, khe }; };
test('mic Bluetooth: vá chỗ rớt tiếng, còn mic dây thì không đụng tới', () => {
  const { y, khe } = hepBT(giong), sach = hepBT(giong, 0).y, va = x => { const m = new Mic(FS); return { m, z: x.map(v => m.lapKhe(v, m.va(v))) }; }, a = va(y), b = va(sach);
  const co = khe.filter(i => db(sach.subarray(i - 960, i)) > -34 && db(sach.subarray(i, i + 360)) > -34), lech = z => { let e = 0, s = 0; for (const i of co) for (let j = 0; j < 456; j++) { e += (z(i + j) - sach[i + j]) ** 2; s += sach[i + j] ** 2; } return 10 * Math.log10(e / s); };
  const truoc = lech(i => y[i]), sau = lech(i => a.z[i + 63]); assert.ok(co.length > 12 && truoc > -4 && sau < -11, JSON.stringify({ n: co.length, truoc, sau }));
  assert.equal(b.m.khe, 0); assert.equal(va(giong).m.khe, 0); const m = new Mic(FS); assert.ok(sach.every((v, i) => m.va(v) === b.z[i]), 'đụng vào chỗ không rớt');
});
test('mic Bluetooth: tự nhận ra khi mic chỉ thu dải hẹp, và không tăng vùng không có tiếng', () => {
  const p = kieu('Karaoke', { tu: 1, vang: 0 }), { y } = hepBT(giong), cao = o => { const b = [.54, 1.3].map(q => new Biquad(coef('HPQ', 7500, 0, q, FS))); return db(o.map(s => b.reduce((s, c) => c.run(s), s)), 4) - db(o, 4); };
  const a = chay(y, p), d = chay(giong, p), b = chay(y, { ...p, bt: true }); assert.ok(a.m.hep && !d.m.hep, `${a.m.dc} ${d.m.dc}`); assert.ok(b.m.gg[5] <= .01 && cao(b.ra) < cao(a.ra) - .8, `${cao(a.ra)} ${cao(b.ra)}`);
});
test('hát chưa ổn thì bấm: nút nào cũng đổi đúng thông số có thật và nằm trong khoảng cho phép', () => {
  const lay = (t, k) => new Function('return ' + html.match(new RegExp(`const ${t} = (\\{${k}\\});?( //.*)?\\n`))[1])(), KA = lay('KA', '.*?'), MIEN = lay('KA_MIEN', '.*?'), FIX = lay('KA_FIX', '[\\s\\S]*?\\n');
  assert.equal(Object.keys(FIX).length, 9); for (const [ten, cong, lam] of Object.values(FIX)) { assert.ok(ten && lam); for (const k in cong) assert.ok(MIEN[k] && (k === 'vang' || k in KA), k); } for (const k in MIEN) if (k !== 'vang') assert.ok(KA[k] >= MIEN[k][0] && KA[k] <= MIEN[k][1], k);
});
test('micro: đủ nhanh để chạy trực tiếp', () => { const t = performance.now(); chay(giong, kieu('Karaoke')); assert.ok(performance.now() - t < 9000 * .4); });
/* ---- mic ăn nhập với nhạc ---- */
const doan = (a, b) => html.slice(html.indexOf(a), html.indexOf(b, html.indexOf(a))), dongCo = s => html.split('\n').find(l => l.startsWith(s));
test('bật mic: nhạc để nguyên từng mẫu, chỉ khi người hát tự kéo mới nhường, và nhường thì đứng yên suốt bài, không tụt lên tụt xuống theo câu hát', () => {
  const nhuong = (chua, dang, tu = 0) => new Function('hS', 'tuCh', 'ka', 'kaS', dongCo('function chuaDb()') + ';return chuaDb()')(() => ({ chua }), { chua: tu }, { node: 1, dang }, () => ({ rieng: 0 }));
  assert.strictEqual(nhuong(50, true), nhuong(50, false)); assert.ok(nhuong(50, true) <= 2.01 && nhuong(50, true, 15) < 3.6); assert.ok(nhuong(85, true) > 5 && nhuong(100, true) === 8); // người hát tự kéo thì vẫn đủ sức
  assert.ok(!/if \(dh !== k\.dang\)/.test(html)); assert.strictEqual(+html.match(/nhac: (\d+), not/)[1], 100);
  const hS = new Function('S', dongCo('function hS()') + ';return hS()')({ hat: {} }); assert.ok(hS.ca === 0 && hS.chua === 0 && !hS.tram && !hS.nen && !hS.sang); assert.strictEqual(nhuong(hS.chua, true), 0);
});
test('bản karaoke, hoặc chưa biết tên bài, thì không bớt phần giữa của nhạc', () => {
  const ca = (...a) => hat(...a).ca, hat = (ten, ep, goc = 80) => new Function('baiDang', 'hS', 'tuCh', doan('const LA_KA', ', baiDang =') + ';const hatMo = true, bypass = false, theNay = "hat", coTach = () => true, tongHat = () => 0, chuaDb = () => 0;' + doan('function hatP() {', '\nfunction baiVe') + ';return hatP()')(() => ten, () => ({ ca: goc, tram: 0, nen: 0, sang: 0 }), { ca: 0, ep });
  for (const t of ['', 'Duyên phận KARAOKE Tone Nữ', 'Beat chuẩn Lạc trôi', 'Nhạc sống Thành phố buồn', 'Hello (Instrumental)']) assert.strictEqual(ca(t), 0, t); assert.strictEqual(ca('Duyên phận – Như Quỳnh'), .8); assert.strictEqual(hat('Duyên phận – Như Quỳnh', false, 0).bat, false, 'chưa chỉnh gì thì nhạc đi thẳng'); assert.strictEqual(hat('Duyên phận – Như Quỳnh').bat, true); assert.strictEqual(ca('', true), .8, 'chưa biết tên mà tự bấm thì vẫn bớt');
});
test('cân giọng theo độ to thật: bass to mấy cũng không đẩy giọng vọt ra ngoài nhạc', () => {
  const can = (nhac, giong) => { // nhac, giong: dB; trả về giọng hơn nhạc bao nhiêu sau khi tự cân
    let t = 0; const k = { node: { port: { postMessage() { } } }, tg: 0, ha: 0, nh: 0, nhN: 0, gi: 0, giN: 0, gm: -99, nm: -99, tran: 6, canLuc: 0 }, o = { tu: 1, nhac: 90, to: 100, kieu: 'Mộc' }, e = { textContent: '' };
    const f = new Function('kaS', 'mucNhac', 'kaGui', 'push', '$', doan('const dB10', '\n') + ';' + doan('const CAO_HON', ';') + ';' + doan('const CAN_TEN', '\n') + '\n' + doan('function kaCan', "\n$('kaTu')") + ';return kaCan')(() => o, () => nhac === null ? null : nhac - k.ha, () => { }, () => { }, () => e);
    for (let i = 0; i < 900; i++) f(k, { hat: 1, rm: [10 ** ((giong + k.tg - (i % 5 === 4 ? 25 : 0)) / 10)], gg: [0, 0, 0, 0, 0, 0], hoc: 999 }, t += 64); if (nhac === null) return k.tg; return giong + k.tg - (nhac - k.ha); };
  assert.strictEqual(can(null, -20), 0, 'không đo được nhạc thì đừng đoán'); for (const [n, g] of [[-20, -18], [-26, -14], [-14, -16]]) { const d = can(n, g); assert.ok(d > -.5 && d < 2.5, `nhạc ${n}, giọng ${g}: hơn ${d.toFixed(1)} dB`); }
});
test('nhạc từ loa lọt vào mic: lúc nghỉ hát thì khép lại, giọng vẫn nguyên', () => {
  const rnd = ngau(3), nhac = giong.map((_, i) => .05 * (Math.sin(PI2 * 330 * i / FS) + Math.sin(PI2 * 495 * i / FS) + .5 * rnd()) * (.6 + .4 * Math.cos(PI2 * 2 * i / FS))), nghi = new Float64Array(2 * FS);
  const hat = new Float64Array(3 * (giong.length + nghi.length)); for (let k = 0; k < 3; k++) hat.set(giong, k * 11 * FS + 2 * FS); const loa = hat.map((_, i) => nhac[i % nhac.length] * .5), x = hat.map((s, i) => s + loa[i]);
  const ra = bao => { const m = new Mic(FS), y = new Float64Array(x.length), L = new Float32Array(128), R = new Float32Array(128); m.set({ ...kieu('Mộc'), vang: 0, nhac: 1 }); for (let i = 0; i + 128 <= x.length; i += 128) { if (bao && i % 3072 === 0) m.nhac(db(nhac, .2, 1.2)); m.block(x.subarray(i, i + 128), L, R); y.set(L, i); } return y; }, a = ra(false), b = ra(true);
  const lang = y => db(y, 22.8, 23.9), co = y => db(y, 25, 27); assert.ok(lang(b) < lang(a) - 4, `lúc nghỉ: ${lang(a).toFixed(1)} → ${lang(b).toFixed(1)}`); assert.ok(Math.abs(co(a) - co(b)) < 1.5, `đang hát: ${co(a).toFixed(1)} → ${co(b).toFixed(1)}`);
});
test('mic cắm jack rất yếu: giọng vẫn ra to như mic khỏe, và ồn không dâng theo', () => {
  const rnd = ngau(11), ra = d => { const nen = new Float64Array(giong.length + FS); nen.set(giong, FS); return chay(nen.map(s => s * 10 ** (d / 20) + .00025 * rnd()), { ...kieu('Karaoke'), nhac: 1 }, -20); }, to = db(ra(0).ra, 6, 10); for (const d of [-20, -30, -40]) { const r = ra(d), x = db(r.ra, 6, 10); assert.ok(Math.abs(x - to) < 3, `mic yếu ${d} dB: ${x.toFixed(1)} thay vì ${to.toFixed(1)}`); }
  const r = ra(-30); assert.ok(db(r.sach, 7.75, 7.95) < db(r.sach, 6, 7.4) - 15, 'lúc nghỉ phải im'); assert.strictEqual(chay(giong, { ...kieu('Karaoke'), nhac: 1 }).m.nh1, 1, 'mic khỏe thì không đụng');
});
test('máy không đo được nhạc thì mic không hiểu nhầm là nhạc rất to', () => {
  const m = new Mic(FS), k = new Mic(FS), L = new Float32Array(128), R = new Float32Array(128), a = new Float32Array(128); for (let i = 0; i + 128 <= 5 * FS; i += 128) { m.nhac(null); m.block(giong.subarray(i, i + 128), L, R); k.block(giong.subarray(i, i + 128), a, R); assert.deepStrictEqual(L, a); }
});
