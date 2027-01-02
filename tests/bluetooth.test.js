// Thanh báo Bluetooth: nói đúng tình trạng, đưa đúng nút. Chạy: node --test
const { test } = require('node:test'), assert = require('node:assert'), fs = require('fs'), path = require('path');
const doc = f => fs.readFileSync(path.join(__dirname, '..', f), 'utf8'), html = doc('index.html'), i = html.indexOf('function btNoi'), btNoi = new Function(html.slice(i, html.indexOf('let btCu', i)) + ';return btNoi')();
const ws = o => ({ ten: 'WS-858', loa: true, mic: true, phat: false, goi: false, ...o });
test('mỗi tình trạng Bluetooth có câu và nút riêng', () => {
  for (const [bt, kieu, chu, mo] of [
    [{ song: 1, ds: [ws({ phat: true })] }, 'ok', /đã nối “WS-858”, nhạc đang ra đó/, undefined], [{ song: 1, ds: [ws()] }, 'khac', /nhưng nhạc đang ra “Loa máy”/, 'tieng'],
    [{ song: 1, ds: [ws({ phat: true, goi: true })] }, 'khac', /chế độ cuộc gọi/, 'tieng'], [{ song: 1, ds: [ws({ loa: false })] }, 'khac', /đã nối mic/, 'bluetooth'], [{ song: 1, ds: [ws({ loa: false, mic: false })] }, 'khac', /chưa phát được nhạc/, 'bluetooth'],
    [{ song: 1, ds: [] }, 'cho', /chưa nối/, 'bluetooth'], [{ song: 0, ds: [] }, 'cho', /chưa nối/, 'bluetooth'], [{ song: 2, ds: [] }, 'tat', /đang tắt/, 'bluetooth'], [{ song: 3, ds: [] }, 'khong', /không có Bluetooth/, undefined],
  ]) { const r = btNoi(bt, 'Loa máy'); assert.strictEqual(r.kieu, kieu); assert.match(r.chu, chu); assert.strictEqual(r.mo, mo); assert.strictEqual(!!r.nut, !!mo); }
  assert.match(btNoi({ song: 1, ds: [ws({ phat: true }), ws({ ten: 'JBL' })] }).chu, /Cũng đang nối “JBL”/);
});
test('nút chỉ gọi những trang cài đặt mà bộ máy Windows nhận', () => {
  const go = doc('windows/blue.go'), goi = new Set([...html.slice(i, html.indexOf('let btCu', i)).matchAll(/mo: '(\w+)'/g)].map(m => m[1])); assert.ok(goi.size === 2); for (const g of goi) assert.ok(go.includes(`"${g}": `), g);
  assert.ok(doc('android/java/vn/loaxin/Trang.java').includes('public void moBlue()'));
});
