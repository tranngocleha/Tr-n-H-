// Bản Android: đổi thông số Loa Xịn sang bộ chỉnh âm của điện thoại. Chạy: node --test
const { test } = require('node:test'), assert = require('node:assert'), fs = require('fs'), path = require('path');
const html = fs.readFileSync(path.join(__dirname, '../index.html'), 'utf8');
const D = new Function(html.match(/<script id="dsp">([\s\S]*?)<\/script>/)[1] + ';return {coef,toneStages,smallHP,magDb}')();
const grab = n => html.match(new RegExp(`const ${n} = \\{[\\s\\S]*?\\n\\};`))[0];
const { TONE, PRESETS, MODES, theoLoa, KNOBS } = new Function(html.match(/const KNOBS = \[[\s\S]*?\n\];/)[0] + html.match(/const TONE = .*/)[0] + grab('PRESETS') + grab('MODES') + html.match(/const theoLoa = .*/)[0] + ';return {TONE,PRESETS,MODES,theoLoa,KNOBS}')();
const { goi, phang } = new Function('toneStages', 'smallHP', 'coef', 'magDb', html.match(/function goi\(p\) \{[\s\S]*?\n\}/)[0] + html.match(/const phang = .*/)[0] + ';return {goi,phang}')(D.toneStages, D.smallHP, D.coef, D.magDb);
function thongSo(mode, n, them = {}) { // giống params() trong trang
  const s = { mode, vol: 100, ...TONE, ...MODES[mode][0], ...PRESETS[n][0], ...theoLoa(mode, n), ...them }, p = { mode, cut: mode === 'small' ? 250 : 0 };
  for (const [k, , , u] of KNOBS) p[k] = u === '%' ? s[k] / 100 : s[k]; p.vol **= 2; PRESETS[n][1].forEach((v, i) => p['eq' + i] = v); return p;
}
const moi = f => { for (const m of Object.keys(MODES)) for (const n of Object.keys(PRESETS)) f(m, n); };
const tai = (g, f) => g.v[g.f.findIndex(c => f <= c)];

test('mọi thể loại, mọi loại loa: gói gửi đi nằm trong giới hạn Android chấp nhận', () => moi((m, n) => {
  const g = goi(thongSo(m, n)), so = [...g.f, ...g.v, ...g.mbc.flat(), ...g.lim];
  assert.ok(so.every(Number.isFinite), m + n); assert.equal(g.f.length, g.v.length); assert.ok(g.f.length <= 64);
  assert.ok(g.f[0] >= 20 && g.f.at(-1) === 20000 && g.f.every((v, i) => !i || v > g.f[i - 1]), 'tần số phải tăng dần, từ 20 tới 20000');
  assert.deepEqual(g.mbc.map(b => b[0]), [140, 500, 4000, 20000]); assert.ok(g.mbc.every(b => b[1] > 0 && b[2] > b[1] && b[3] >= 1 && b[3] <= 50));
}));
test('đường cong trên điện thoại khớp đường cong của Loa Xịn', () => moi((m, n) => {
  const p = thongSo(m, n, { thoai: 0 }), g = goi(p), c = [...D.toneStages(p), ...(m === 'small' ? D.smallHP(p) : [])].map(s => D.coef(...s, 48000));
  // máy chia phổ thành vạch 23,4 Hz; mỗi vạch nhận mức của dải chứa nó
  for (let k = 1, i = 0; k * 23.4375 < 20000; k++) {
    while (Math.round(g.f[i] / 23.4375) < k) i++;
    const f = k * 23.4375, d = Math.max(-30, c.reduce((a, q) => a + D.magDb(q, f, 48000), 0)); if (d > -12) assert.ok(Math.abs(g.v[i] - d) < 2, `${m} ${n} ${f | 0} Hz: ${g.v[i]} / ${d.toFixed(1)}`);
  }
}));
test('bass và khuếch đại nghe ra được, loa điện thoại được dồn vào dải nó phát được', () => {
  const t = goi(thongSo('phone', 'DJ / Vinahouse')), l = goi(thongSo('small', 'DJ / Vinahouse')), goc = goi(thongSo('phone', 'Nguyên bản'));
  assert.ok(tai(t, 60) > 10, 'tai nghe: ' + tai(t, 60)); assert.ok(tai(l, 230) > 5 && tai(l, 50) < -6, `loa: ${tai(l, 230)} ${tai(l, 50)}`); assert.ok(goc.v.every(v => Math.abs(v) < .1));
  assert.ok(goi(thongSo('phone', 'Nhạc trẻ', { amp: 500 })).mbc[2][6] > 10); assert.ok(goi(thongSo('phone', 'Nhạc trẻ', { vol: 0 })).lim[4] <= -80);
});
test('phim: thoại rõ hơn, cảnh mạnh có lực, xem khuya thì đều tiếng', () => {
  const p = n => goi(thongSo('phone', n)), khong = goi(thongSo('phone', 'Xem phim', { thoai: 0, rung: 0 }));
  assert.ok(tai(p('Xem phim'), 2800) > tai(khong, 2800) + .8); assert.ok(p('Phim hành động').mbc[0][3] < khong.mbc[0][3]); assert.ok(p('Phim xem khuya').mbc[1][3] > khong.mbc[1][3] + .5);
});
test('Thoáng: phần nén của điện thoại nhẹ tay hơn, không đẩy to thêm', () => moi((m, n) => {
  const p = { ...thongSo(m, n), phim: PRESETS[n][0].phim || 0 }, a = goi(p), b = goi({ ...p, thoang: 1 });
  a.mbc.forEach((x, i) => { const y = b.mbc[i]; assert.ok(y.every(Number.isFinite) && y[3] >= 1 && y[3] <= x[3] && y[6] <= x[6], m + n); });
  if (n === 'Tự động') assert.ok(b.mbc[0][3] < a.mbc[0][3] - .5 && b.mbc[0][6] < a.mbc[0][6] - 1);
}));
test('“Nguyên bản” tắt hẳn bộ chỉnh âm, mọi thể loại khác thì bật', () => moi((m, n) => assert.equal(phang(thongSo(m, n)), n === 'Nguyên bản', m + n)));
test('loa máy tính bảng: giọng không bị trống kéo theo, phần dưới tầm loa được cắt, điện thoại giữ nguyên', () => moi((m, n) => {
  if (m !== 'small') return; const p = thongSo(m, n), a = goi(p), b = goi({ ...p, cut: 250, bang: 1 }), so = [...b.f, ...b.v, ...b.mbc.flat(), ...b.lim];
  assert.ok(so.every(Number.isFinite), n); assert.deepEqual(b.f, a.f); assert.deepEqual(goi({ ...p, bang: 0 }), a);
  assert.deepEqual(b.mbc.map(x => x[0]), [200, 1000, 4200, 20000]); assert.ok(b.mbc.every(x => x[1] > 0 && x[2] > x[1] && x[3] >= 1 && x[3] <= 50 && x[4] < 0));
  assert.ok(b.mbc[0][3] > b.mbc[1][3], 'dải trầm tự giữ phần của nó'); assert.ok(b.lim[4] === a.lim[4] && b.lim[0] < 3 && b.lim[3] <= a.lim[3]); assert.ok(tai(b, 60) <= -18 && tai(b, 60) <= tai(a, 60), `${n} ${tai(b, 60)} ${tai(a, 60)}`);
}));
test('máy tính bảng: gọi đúng tên máy, YouTube nằm ngay dưới nút phát; YouTube lỗi thì luôn có đường khác', () => {
  const doc = f => fs.readFileSync(path.join(__dirname, '../android/java/vn/loaxin', f), 'utf8'), yt = doc('KhungYT.java'), loa = doc('Loa.java');
  assert.match(loa, /smallestScreenWidthDp >= 600/); assert.match(html, /p\.bang = !BANG \|\| S\.mode === 'phone' \? 0/); assert.match(html, /before\(\$\('ytBox'\)\)/);
  for (const k of ['onReceivedError', 'onReceivedHttpError', 'onReceivedSslError', 'onRenderProcessGone', 'Thử lại', 'Mở bằng app YouTube', 'getCurrentWebViewPackage']) assert.ok(yt.includes(k), k);
  assert.match(yt, /h\.cancel\(\)/); assert.doesNotMatch(yt, /\.proceed\(/); // không bao giờ bỏ qua lỗi bảo mật
});
test('máy tính bảng không ù bùng: trầm chỉ nâng vừa, bốn nấc Bass và nút “Ù, đục” vẫn khác nhau rõ', () => {
  const lo = (n, them) => { const g = goi({ ...thongSo('small', n), cut: 250, bang: 1, ...them }); return [160, 200, 240].reduce((s, f) => s + tai(g, f), 0) / 3; }, cu = (n, them) => { const g = goi({ ...thongSo('small', n), cut: 250, ...them }); return [160, 200, 240].reduce((s, f) => s + tai(g, f), 0) / 3; };
  for (const n of Object.keys(PRESETS)) if (!/Nguyên bản/.test(n)) { const g = goi({ ...thongSo('small', n), cut: 250, bang: 1 }), dinh = Math.max(...g.v.filter((v, i) => g.f[i] < 500)); assert.ok(dinh < 7, `${n} ${dinh}`); assert.ok(lo(n) <= Math.max(cu(n), 3), `${n} ${lo(n)} ${cu(n)}`); } // thể loại vốn ít trầm thì được dày thêm một chút, vẫn xa mức ù
  const nac = [0, .35, .7, 1].map(mega => lo('Tự động', { mega })); nac.forEach((v, i) => assert.ok(!i || v > nac[i - 1] + .6, nac.join())); assert.ok(nac[1] > 1.5, 'vẫn phải dày tiếng ' + nac[1]); assert.ok(nac[3] < 7 && nac[3] < cu('Tự động', { mega: 1 }) - 2, 'Cực đại cũng không bùng ' + nac[3]);
  const p = thongSo('small', 'Tự động'); assert.ok(lo('Tự động', { eq2: p.eq2 - 1, eq3: p.eq3 - 1.5, eq4: p.eq4 - .5 }) < nac[1] - 1);
  const t = thongSo('mix', 'Tự động'), a = goi(t), b = goi({ ...t, bang: 2 }); assert.ok(tai(b, 60) < tai(a, 60) - 3 && tai(b, 60) > 4); assert.deepEqual(b.mbc, a.mbc);
});
test('hình trên Android luôn chạy khi có nhạc: chưa có phổ thì tự đánh nhịp, có phổ thật thì theo nhạc', () => {
  const src = html.match(/let thatLuc = 0[\s\S]*?\nfunction phoNhip[\s\S]*?\n\}/)[0];
  const M = new Function(`let nat = null, AND = true, NB = 48; const audio = { paused: true }, S = { preset: 'Tự động' };${src};return { can: (n, t) => { nat = n; return canNhip(t); }, pho: phoNhip, nhac: v => audio.paused = !v };`)();
  const im = { st: { apps: 1 }, hinh: false }, that = { ...im, hinh: true, b: Array(80).fill(-30) }, rong = { ...im, hinh: true, b: Array(80).fill(-92) };
  assert.equal(M.can({ st: { apps: 0 } }, 1000), false, 'không có nhạc thì đứng yên'); assert.equal(M.can(im, 1500), false); assert.equal(M.can(im, 2100), true); assert.equal(M.can(rong, 2200), true, 'cho quyền rồi mà máy trả về im lặng');
  assert.equal(M.can(that, 3000), false); assert.equal(M.can(rong, 9000), false, 'đoạn lặng của bài'); assert.equal(M.can(rong, 24000), true); M.nhac(true); assert.equal(M.can(im, 90000), false, 'file mở trong ứng dụng dùng phổ thật');
  const tram = Array.from({ length: 120 }, (_, k) => M.pho(4, k * 20)); assert.ok(Math.max(...tram) - Math.min(...tram) > .25, 'phải nhún thấy rõ'); for (let i = 0; i < 48; i++) for (let t = 0; t < 4000; t += 37) { const v = M.pho(i, t); assert.ok(v >= 0 && v <= 1.2, v); }
});
test('máy tính bảng không tẹt, không rè: thân tiếng dày hơn vùng chói, luôn chừa khoảng trống dưới trần', () => {
  const p = n => ({ ...thongSo('small', n), cut: 250, bang: 1, thoang: 1, phim: 0 }), g = goi(p('Tự động')), than = (tai(g, 300) + tai(g, 400) + tai(g, 500)) / 3;
  assert.ok(than > 1.5 && than > tai(g, 3000) + 1.5, `thân ${than} chói ${tai(g, 3000)}`);
  for (const n of Object.keys(PRESETS)) for (const amp of [1, 2, 5]) { const a = goi({ ...p(n), amp }), cu = goi({ ...p(n), bang: 0, amp }); assert.ok(a.lim[3] <= -11 && a.lim[0] <= 1, n); a.mbc.slice(1, 3).forEach(x => assert.ok(x[3] <= 1.3 || PRESETS[n][0].level || PRESETS[n][0].rung < 0 || PRESETS[n][0].phim, n + x[3])); assert.ok(a.mbc[2][6] <= cu.mbc[2][6], n); }
  assert.ok(goi({ ...p('Tự động'), amp: 5 }).mbc[1][6] > g.mbc[1][6] + 1.5, 'Khuếch đại vẫn phải to thêm');
});
test('máy tính bảng mở to không “bụp bụp”: trống tự giữ phần của nó, không kéo giọng; vặn âm lượng máy lên cao thì trầm được giữ thêm', () => {
  for (const n of Object.keys(PRESETS)) { if (n === 'Nguyên bản') continue; const p = { ...thongSo('small', n), cut: 250, bang: 1, thoang: 1, phim: PRESETS[n][0].phim || 0 }, a = goi(p), to = goi({ ...p, lon: 1 }), cu = goi({ ...p, bang: 0 });
    assert.ok(a.mbc[0][0] <= 200 && a.mbc[0][1] <= 10 && a.mbc[0][4] < cu.mbc[0][4] - 2.5, n); // dải trầm giữ sớm và nhanh hơn hẳn cách của điện thoại
    assert.ok(a.mbc[0][3] > a.mbc[1][3] + .8, n); assert.ok(to.mbc[0][4] <= a.mbc[0][4] - 3 && to.mbc[0][3] > a.mbc[0][3], n);
    assert.deepEqual([to.v, to.mbc.slice(1), to.lim], [a.v, a.mbc.slice(1), a.lim], 'vặn to chỉ đụng tới trầm, giọng giữ nguyên'); }
  const ham = html.match(/let lonCu = 0; const lonMay = [\s\S]*?\nfunction xemLon\(\) \{.*\}/)[0], F = (BANG, dev, vol) => new Function('BANG', 'dev', 'nat', ham + ';return { k: lonMay(), x: [xemLon(), xemLon()] }')(BANG, dev, { vol });
  assert.equal(F(true, { bang: true }, .5).k, 0); assert.equal(F(true, { bang: true }, 1).k, 1); assert.deepEqual(F(true, { bang: true }, 1).x, [true, undefined], 'chỉ gửi lại khi âm lượng thật sự đổi');
  assert.deepEqual(F(true, { bang: false }, 1).x, [undefined, undefined]); assert.deepEqual(F(false, { bang: true }, 1).x, [undefined, undefined]);
  assert.match(fs.readFileSync(path.join(__dirname, '../android/java/vn/loaxin/DichVu.java'), 'utf8'), /registerContentObserver\(Settings\.System\.CONTENT_URI, true, doiTo\)/); // chạy ngầm cũng phải biết
});
