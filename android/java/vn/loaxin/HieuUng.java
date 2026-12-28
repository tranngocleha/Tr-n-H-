package vn.loaxin;

import android.media.audiofx.AudioEffect;
import android.media.audiofx.DynamicsProcessing;
import android.util.Log;

import org.json.JSONArray;
import org.json.JSONException;
import org.json.JSONObject;

import java.util.HashMap;
import java.util.Map;

/**
 * Bộ chỉnh âm của Android (DynamicsProcessing) gắn vào đầu ra chung của máy, tức là mọi ứng dụng.
 * Máy nào không cho gắn vào đầu ra chung thì gắn riêng cho từng ứng dụng nhạc có thông báo phiên phát của nó.
 */
final class HieuUng {
    private static final int UU_TIEN = 1000;
    private static final int[] SO_DAI = {64, 31, 15, 10}; // máy không nhận nhiều dải thì giảm dần

    private final Map<Integer, Gan> gan = new HashMap<>();
    private static final class Gan {
        final DynamicsProcessing d;
        final Map<String, String> cu = new HashMap<>();

        Gan(DynamicsProcessing d) { this.d = d; }
    }

    private JSONObject goi;
    private int soDai = -1;
    boolean chung; // đã gắn được vào đầu ra chung
    String loi = "";

    /** Gắn lại từ đầu: khi mở ứng dụng, khi đổi loa hoặc tai nghe, khi bộ âm thanh của máy khởi động lại. */
    synchronized void ganLai() {
        bo(0);
        chung = them(0);
        if (chung) for (Integer p : gan.keySet().toArray(new Integer[0])) if (p != 0) bo(p); // tránh xử lý hai lần
    }

    /** Một ứng dụng nhạc báo mở hoặc đóng phiên phát. */
    synchronized void phien(int id, boolean mo) {
        if (id <= 0 || chung) return;
        if (mo) them(id); else bo(id);
    }

    synchronized void dat(JSONObject g) {
        goi = g;
        boolean hong = false;
        for (Gan e : gan.values()) {
            try {
                nap(e.d, e.cu, g);
            } catch (RuntimeException | JSONException x) {
                Log.w("LoaXin", "không nạp được thông số, gắn lại", x);
                hong = true;
            }
        }
        if (hong || !chung) ganLai();
    }

    synchronized boolean dangXuLy() {
        for (Gan g : gan.values()) {
            try {
                if (g.d.getEnabled() && g.d.hasControl()) return true;
            } catch (RuntimeException ignored) {
            }
        }
        return false;
    }

    /** Bộ hiệu ứng bị máy thu lại (bộ âm thanh khởi động lại, ứng dụng khác giành) thì gắn lại. */
    synchronized void kiemTra() {
        if (goi != null && goi.optBoolean("bat") && !gan.isEmpty() && !dangXuLy()) ganLai();
    }

    synchronized int soPhien() { return gan.size(); }

    synchronized void tat() {
        for (Integer p : gan.keySet().toArray(new Integer[0])) bo(p);
        chung = false;
    }

    private void bo(int id) {
        Gan g = gan.remove(id);
        if (g != null) g.d.release();
    }

    private boolean them(int id) {
        if (goi == null) return false;
        if (gan.containsKey(id)) return true;
        for (int i = Math.max(0, soDai); i < SO_DAI.length; i++) {
            DynamicsProcessing d = null;
            try {
                int n = Math.min(SO_DAI[i], goi.getJSONArray("f").length()), m = goi.getJSONArray("mbc").length();
                d = new DynamicsProcessing(UU_TIEN, id, new DynamicsProcessing.Config.Builder(
                        DynamicsProcessing.VARIANT_FAVOR_FREQUENCY_RESOLUTION, 2, true, n, true, m, false, 0, true)
                        .setPreferredFrameDuration(40).build());
                Gan g = new Gan(d);
                nap(d, g.cu, goi);
                d.setControlStatusListener((e, co) -> Log.i("LoaXin", "quyền điều khiển: " + co));
                gan.put(id, g);
                soDai = i;
                loi = "";
                Log.i("LoaXin", "đã gắn vào " + (id == 0 ? "đầu ra chung" : "phiên " + id) + ", " + n + " dải");
                return true;
            } catch (RuntimeException | JSONException x) { // UnsupportedOperationException, IllegalArgumentException...
                Log.w("LoaXin", "không gắn được " + id + " với " + SO_DAI[i] + " dải", x);
                loi = String.valueOf(x.getMessage());
                if (d != null) d.release();
            }
        }
        return false;
    }

    /** Chỉ gửi dải nào thật sự đổi, để kéo thanh trượt vẫn mượt. */
    private static void nap(DynamicsProcessing d, Map<String, String> cu, JSONObject g) throws JSONException {
        boolean bat = g.getBoolean("bat");
        if (bat) {
            JSONArray f = g.getJSONArray("f"), v = g.getJSONArray("v"), mb = g.getJSONArray("mbc"), li = g.getJSONArray("lim");
            int n = d.getConfig().getPreEqBandCount(), m = f.length();
            for (int b = 0; b < n; b++) { // ít dải hơn thì gộp trung bình
                int tu = b * m / n, toi = (b + 1) * m / n;
                float s = 0;
                for (int k = tu; k < toi; k++) s += (float) v.getDouble(k);
                float tan = so(f, toi - 1), db = s / (toi - tu);
                if (moi(cu, "e" + b, tan + "," + db)) d.setPreEqBandAllChannelsTo(b, new DynamicsProcessing.EqBand(true, tan, db));
            }
            for (int b = 0; b < mb.length(); b++) {
                JSONArray q = mb.getJSONArray(b);
                if (moi(cu, "m" + b, q.toString())) d.setMbcBandAllChannelsTo(b, new DynamicsProcessing.MbcBand(true, so(q, 0), so(q, 1), so(q, 2), so(q, 3), so(q, 4), so(q, 5), -90, 1, 0, so(q, 6)));
            }
            if (moi(cu, "l", li.toString())) d.setLimiterAllChannelsTo(new DynamicsProcessing.Limiter(true, true, 0, so(li, 0), so(li, 1), so(li, 2), so(li, 3), so(li, 4)));
        }
        if (d.getEnabled() != bat && d.setEnabled(bat) != AudioEffect.SUCCESS) throw new IllegalStateException("máy không cho bật");
    }

    private static boolean moi(Map<String, String> cu, String k, String v) { return !v.equals(cu.put(k, v)); }

    private static float so(JSONArray a, int i) throws JSONException { return (float) a.getDouble(i); }
}
