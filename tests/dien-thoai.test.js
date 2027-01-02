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
