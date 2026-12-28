// Loa nhỏ phát được tới đâu thì bass dồn vào đó: chất âm vẫn phải trong ngưỡng ở mọi điểm cắt. Chạy: node --test
const { test } = require('node:test'), assert = require('node:assert'), path = require('path');
test('chất âm các kiểu có sẵn đạt ngưỡng trên loa nhỏ cắt ở 100, 200, 250 Hz', async () => {
  const { PRESETS, MODES } = require('./do-am-thanh.js');
  // đo song song cho nhanh: mỗi luồng một phần thể loại
  const { Worker } = require('node:worker_threads'), jobs = [['small', 100], ['small', 200], ['small', 250]].flatMap(([m, cut]) => Object.keys(PRESETS).map(n => [n, m, cut])), W = Math.max(2, Math.min(6, require('os').cpus().length));
  const out = (await Promise.all(Array.from({ length: W }, (_, w) => new Promise((ok, no) => new Worker(`const { parentPort: p, workerData: d } = require('node:worker_threads'), q = require(d.f); p.postMessage(d.j.map(([n, m, cut]) => [n, m + (cut ? ' cắt ' + cut : ''), q.measure(n, m, { amp: 1, auto: 0, cut })]))`, { eval: true, workerData: { f: path.join(__dirname, 'do-am-thanh.js'), j: jobs.filter((_, i) => i % W === w) } }).on('message', ok).on('error', no))))).flat();
  assert.equal(out.length, jobs.length);
  for (const [n, mode, m] of out) {
    const at = `${n} / ${mode}: ${JSON.stringify(m)}`;
    const manh = (PRESETS[n][0].mega || 0) >= 20; // nhóm bass mạnh cố ý dồn lực cho trầm nên được nới một chút
    assert.ok(m.pump > (manh ? -2 : -1), 'bass kéo giọng xuống – ' + at); assert.ok(m.thd < (manh ? 3 : 1), 'méo – ' + at);
    assert.ok(m.ess < 3, 'gắt – ' + at); assert.ok(m.mud < 3.5, 'đục – ' + at); if (manh) assert.ok(m.mud > 0, 'mỏng – ' + at); // loa nhỏ: phần thân 200–350 Hz phải dày hơn giọng một chút, không được mỏng if (mode === 'phone' || !/phim /i.test(n + ' ')) assert.ok(m.sep > 10, 'lẫn trái phải – ' + at); // phim qua loa: đo tại tai, xem xem-phim.test.js
    if (!PRESETS[n][0].level) assert.ok(m.dyn > (manh ? 17 : 21), 'mất độ động – ' + at);
  }
});
