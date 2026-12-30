// Bản 2.25: bù trầm, sáng khi vặn nhỏ; nhớ thể loại theo bài; bass trên tai nghe không bị ép dẹt.
const { test } = require('node:test'), assert = require('node:assert'), fs = require('fs'), path = require('path');
const html = fs.readFileSync(process.env.TRANG || path.join(__dirname, '../index.html'), 'utf8'), FS = 48000;
const cat = (a, b) => { const i = html.indexOf(a), j = html.indexOf(b, i); assert.ok(i > 0 && j > i, a); return html.slice(i, j); };
test('vặn càng nhỏ thì bù càng nhiều, để to thì không bù', () => {
  const k = (vol, s = {}) => new Function('S', 'NAT', 'nat', cat('function vanNho()', 'function xemNho()') + 'return vanNho()')({ day: 1, preset: 'Nhạc trẻ', auto: 1, vol: 100, ...s }, {}, { vol });
  const a = [1, .8, .6, .4, .2, .1, .03].map(v => k(v)); a.reduce((x, y) => { assert.ok(y >= x, a.join(' ')); return y; });
  assert.equal(a[1], 0); assert.ok(a[4] > .5 && a[6] === 1, a.join(' '));
  assert.equal(k(-1), 0, 'tắt tiếng hoặc không biết âm lượng'); assert.equal(k(.1, { day: 0 }), 0); assert.equal(k(.1, { preset: 'Nguyên bản' }), 0);
});
test('nhớ thể loại theo bài, chỉ giữ 150 bài gần nhất', () => {
  const { khoaBai, ghiNho, daNho } = new Function('PRESETS', cat('const khongDau', '\n') + '\n' + cat('const khoaBai', 'function nhoBai') + cat('const daNho', '\n') + ';return {khoaBai,ghiNho,daNho}')({ 'Dân ca': 1, Rock: 1 });
  const o = {}; for (let i = 0; i < 400; i++) ghiNho(o, khoaBai('Bài hát số ' + i), 'Rock');
  assert.equal(Object.keys(o).length, 150); assert.equal(daNho(o, 'BÀI HÁT SỐ 399'), 'Rock'); assert.equal(daNho(o, 'Bài hát số 3'), '');
  ghiNho(o, khoaBai('Bài hát số 250'), 'Dân ca'); assert.equal(Object.keys(o).at(-1), khoaBai('Bài hát số 250')); assert.equal(daNho(o, 'Bài hát số 250'), 'Dân ca');
  assert.equal(daNho({ [khoaBai('Bài cũ')]: 'Kiểu đã bỏ' }, 'Bài cũ'), ''); assert.equal(daNho(o, ''), '');
});
test('tai nghe, loa lớn: cú trống trầm vẫn đấm khi có tiếng bass ngân to bên dưới', () => {
  const { LoaXin } = new Function(html.match(/<script id="dsp">([\s\S]*?)<\/script>/)[1] + ';return {LoaXin}')(), q = require('./do-am-thanh.js'), N = FS * 6 >> 7 << 7, T = 2 * Math.PI / FS;
  const x = Float64Array.from({ length: N }, (_, i) => { const b = i % 24000; return .16 * Math.sin(T * 55 * i) + .5 * Math.sin(T * 75 * b) * Math.exp(-b / 3000) + .03 * Math.sin(T * 700 * i); });
  for (const mode of ['phone', 'big']) {
    const a = new Float64Array(N), b = new Float64Array(N), d = new LoaXin(FS); d.set({ ...q.params('EDM / Remix', mode), punch: 0, tiet: 0 });
    for (let i = 0; i < N; i += 128) d.process(...[x, x, a, b].map(y => y.subarray(i, i + 128)));
    const rms = (y, i, n) => { let e = 0; for (let k = i; k < i + n; k++) e += y[k] ** 2; return 10 * Math.log10(e / n); }, dap = (y, tre) => { let s = 0; for (let k = 6; k < 11; k++) s += rms(y, k * 24000 + tre, 2400) - rms(y, k * 24000 + tre - 6400, 5236); return s / 5; };
    const m = dap(a, d.lim.n) - dap(x, 0); if (process.env.XEM) console.log(mode, m); assert.ok(m > -5.3, `${mode}: đập đổi ${m.toFixed(2)} dB`);
    assert.ok(a.subarray(FS).every(v => Math.abs(v) <= .9));
  }
});
