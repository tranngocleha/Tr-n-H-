package vn.loaxin;

import android.Manifest;
import android.app.Notification;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.PendingIntent;
import android.app.Service;
import android.content.BroadcastReceiver;
import android.content.Context;
import android.content.Intent;
import android.content.IntentFilter;
import android.content.SharedPreferences;
import android.content.pm.PackageManager;
import android.content.pm.ServiceInfo;
import android.database.ContentObserver;
import android.graphics.drawable.Icon;
import android.media.AudioDeviceCallback;
import android.media.AudioDeviceInfo;
import android.media.AudioFocusRequest;
import android.media.AudioManager;
import android.media.AudioPlaybackConfiguration;
import android.media.audiofx.AudioEffect;
import android.media.audiofx.Visualizer;
import android.os.Build;
import android.os.Handler;
import android.os.IBinder;
import android.os.Looper;
import android.os.PowerManager;
import android.provider.Settings;
import android.util.Log;
import android.view.KeyEvent;

import org.json.JSONArray;
import org.json.JSONException;
import org.json.JSONObject;

import java.util.List;

/** Dịch vụ chạy nền: giữ bộ chỉnh âm và bảng điều khiển, kể cả khi tắt màn hình hoặc vuốt bỏ ứng dụng. */
public final class DichVu extends Service {
    static final String DOI = "vn.loaxin.DOI", THOAT = "vn.loaxin.THOAT";
    static DichVu may;

    final HieuUng hieuUng = new HieuUng();
    private final Handler chinh = new Handler(Looper.getMainLooper());
    SharedPreferences luu;
    Trang trang;
    private AudioManager am;
    private Visualizer hinh;
    private int imLang; // số lần liền nghe ra im lặng
    private boolean chay, hien, goc;
    private String kieu = "", thongBaoCu = "", loaCu = "";
    private int dem;
    private AudioFocusRequest xinIm;

    @Override
    public void onCreate() {
        super.onCreate();
        may = this;
        luu = getSharedPreferences("loaxin", MODE_PRIVATE);
        am = getSystemService(AudioManager.class);
        getSystemService(NotificationManager.class).createNotificationChannel(new NotificationChannel("chay", "Đang chạy", NotificationManager.IMPORTANCE_LOW));
        JSONObject g = null;
        try { g = new JSONObject(luu.getString("g", "")); kieu = g.optString("ten"); } catch (JSONException ignored) { }
        if (!chayNen()) return; // báo với Android trước, vì dựng giao diện trên máy chậm mất vài giây
        if (g != null) hieuUng.dat(g); // áp dụng ngay mức lần trước, không chờ giao diện
        loaCu = Loa.dangPhat(am).toString();
        am.registerAudioDeviceCallback(doiLoa, chinh);
        am.registerAudioPlaybackCallback(coNhac, chinh);
        IntentFilter f = new IntentFilter(AudioEffect.ACTION_OPEN_AUDIO_EFFECT_CONTROL_SESSION);
        f.addAction(AudioEffect.ACTION_CLOSE_AUDIO_EFFECT_CONTROL_SESSION);
        if (Build.VERSION.SDK_INT >= 33) registerReceiver(phien, f, Context.RECEIVER_EXPORTED); else registerReceiver(phien, f);
        getContentResolver().registerContentObserver(Settings.System.CONTENT_URI, true, doiTo);
        chay = true;
        chinh.post(() -> trang = new Trang(this)); // dựng giao diện sau cùng: trên máy yếu mất nhiều giây, Android tưởng dịch vụ bị treo
    }

    private boolean chayNen() {
        try {
            Notification n = thongBao();
            if (Build.VERSION.SDK_INT >= 34) startForeground(1, n, ServiceInfo.FOREGROUND_SERVICE_TYPE_SPECIAL_USE); else startForeground(1, n);
            return true;
        } catch (RuntimeException e) { // Android 12+ có thể không cho dựng lại khi đang ở nền
            Log.w("LoaXin", "không chạy nền được", e);
            stopSelf();
            return false;
        }
    }

    @Override
    public int onStartCommand(Intent i, int co, int id) {
        if (!chay) return START_NOT_STICKY;
        String a = i == null ? null : i.getAction();
        if (DOI.equals(a) && trang != null) trang.lenh("document.getElementById('bypass').click()");
        if (THOAT.equals(a)) {
            if (ManHinh.dangMo != null) ManHinh.dangMo.finishAndRemoveTask();
            stopForeground(STOP_FOREGROUND_REMOVE);
            stopSelf();
            return START_NOT_STICKY;
        }
        return START_STICKY;
    }

    @Override
    public void onDestroy() {
        may = null;
        chinh.removeCallbacksAndMessages(null);
        if (!chay) { super.onDestroy(); return; }
        am.unregisterAudioDeviceCallback(doiLoa);
        am.unregisterAudioPlaybackCallback(coNhac);
        imLang(false);
        unregisterReceiver(phien);
        getContentResolver().unregisterContentObserver(doiTo);
        dungHinh();
        hieuUng.tat();
        if (trang != null) trang.huy();
        super.onDestroy();
    }

    @Override
    public IBinder onBind(Intent i) { return null; }

    /** Thông số mới từ bảng điều khiển. */
    void dat(String json) {
        try {
            JSONObject o = new JSONObject(json), g = o.getJSONObject("g");
            imLang(g.optBoolean("im"));
            hieuUng.dat(g);
            goc = g.optBoolean("goc");
            kieu = g.optString("ten");
            SharedPreferences.Editor e = luu.edit().putString("s", o.getJSONObject("s").toString());
            if (!g.optBoolean("tam")) e.putString("g", g.toString()); // "tam": đang phát file hoặc đo loa, không phải mức để dùng lần sau
            e.apply();
        } catch (JSONException e) {
            Log.w("LoaXin", "thông số hỏng", e);
        }
        capNhatThongBao();
        guiTrangThai();
    }

    /** Ba nút điều khiển nhạc và hẹn giờ: gửi phím nhạc như tai nghe Bluetooth vẫn gửi, ứng dụng nào đang phát thì nhận. */
    void nhac(String viec) {
        int phim;
        switch (viec) {
            case "phat": phim = KeyEvent.KEYCODE_MEDIA_PLAY; break;
            case "dung": case "het": phim = KeyEvent.KEYCODE_MEDIA_PAUSE; break;
            case "tiep": phim = KeyEvent.KEYCODE_MEDIA_NEXT; break;
            case "lui": phim = KeyEvent.KEYCODE_MEDIA_PREVIOUS; break;
            default: return;
        }
        boolean yt = ManHinh.dangMo != null && ManHinh.dangMo.yt != null;
        if (yt && (phim == KeyEvent.KEYCODE_MEDIA_PLAY || phim == KeyEvent.KEYCODE_MEDIA_PAUSE)) ManHinh.dangMo.yt.phat(phim == KeyEvent.KEYCODE_MEDIA_PLAY);
        if (!yt || viec.equals("het")) for (int k : new int[]{KeyEvent.ACTION_DOWN, KeyEvent.ACTION_UP}) am.dispatchMediaKeyEvent(new KeyEvent(k, phim));
        chinh.postDelayed(this::guiTrangThai, 400);
    }

    /** Khi tắt màn hình, đồng hồ của trang chạy rất thưa nên dịch vụ nhắc trang mỗi giây cho tới lúc hết giờ. */
    void hen(boolean co) {
        chinh.removeCallbacks(nhacGio);
        if (co) chinh.post(nhacGio);
    }

    private final Runnable nhacGio = new Runnable() {
        @Override
        public void run() {
            guiTrangThai(); // để trang biết nhạc đã dừng chưa
            if (trang != null) trang.lenh("henNhip()");
            chinh.postDelayed(this, 1000);
        }
    };

    /** Lúc thử loa cần yên lặng: nhờ ứng dụng đang phát tạm dừng, xong thì trả lại. */
    private void imLang(boolean co) {
        if (co == (xinIm != null)) return;
        if (co) am.requestAudioFocus(xinIm = new AudioFocusRequest.Builder(AudioManager.AUDIOFOCUS_GAIN_TRANSIENT).build());
        else { am.abandonAudioFocusRequest(xinIm); xinIm = null; }
    }

    /* ---- thông báo ---- */

    private Notification thongBao() {
        PendingIntent mo = PendingIntent.getActivity(this, 0, new Intent(this, ManHinh.class), PendingIntent.FLAG_IMMUTABLE);
        return new Notification.Builder(this, "chay").setSmallIcon(R.drawable.loa).setOngoing(true).setShowWhen(false).setContentIntent(mo)
                .setContentTitle(goc ? "Đang nghe tiếng gốc" : "Đang chỉnh âm cho mọi ứng dụng").setContentText(kieu.isEmpty() ? null : kieu)
                .addAction(nut(DOI, goc ? "Bật chỉnh âm" : "Nghe tiếng gốc")).addAction(nut(THOAT, "Tắt hẳn")).build();
    }

    private Notification.Action nut(String viec, String chu) {
        PendingIntent p = PendingIntent.getService(this, 0, new Intent(this, DichVu.class).setAction(viec), PendingIntent.FLAG_IMMUTABLE);
        return new Notification.Action.Builder((Icon) null, chu, p).build();
    }

    private void capNhatThongBao() {
        String moi = goc + kieu;
        if (moi.equals(thongBaoCu)) return;
        thongBaoCu = moi;
        getSystemService(NotificationManager.class).notify(1, thongBao());
    }

    /* ---- đổi loa, đổi ứng dụng ---- */

    private final AudioDeviceCallback doiLoa = new AudioDeviceCallback() {
        @Override
        public void onAudioDevicesAdded(AudioDeviceInfo[] d) { hen(); }

        @Override
        public void onAudioDevicesRemoved(AudioDeviceInfo[] d) { hen(); }

        private void hen() { chinh.removeCallbacks(xong); chinh.postDelayed(xong, 600); }

        private final Runnable xong = () -> {
            JSONObject l = Loa.dangPhat(am);
            String moi = l.toString();
            if (moi.equals(loaCu)) return;
            loaCu = moi;
            hieuUng.ganLai(); // đầu ra mới có thể là luồng khác
            guiTrangThai();
        };
    };

    /** Nút âm lượng của máy: báo cho trang cả khi đang chạy ngầm, để loa máy tính bảng tự giữ trầm lúc vặn to. */
    private final ContentObserver doiTo = new ContentObserver(chinh) {
        private int cu = -1;
        private final Runnable bao = () -> {
            int v = am.getStreamVolume(AudioManager.STREAM_MUSIC);
            if (v == cu) return;
            cu = v;
            guiTrangThai();
        };

        @Override
        public void onChange(boolean tuMinh) { chinh.removeCallbacks(bao); chinh.postDelayed(bao, 250); }
    };

    private final AudioManager.AudioPlaybackCallback coNhac = new AudioManager.AudioPlaybackCallback() {
        @Override
        public void onPlaybackConfigChanged(List<AudioPlaybackConfiguration> c) { hieuUng.kiemTra(); }
    };

    private final BroadcastReceiver phien = new BroadcastReceiver() {
        @Override
        public void onReceive(Context c, Intent i) {
            if (getPackageName().equals(i.getStringExtra(AudioEffect.EXTRA_PACKAGE_NAME))) return;
            hieuUng.phien(i.getIntExtra(AudioEffect.EXTRA_AUDIO_SESSION, 0), AudioEffect.ACTION_OPEN_AUDIO_EFFECT_CONTROL_SESSION.equals(i.getAction()));
            guiTrangThai();
        }
    };

    /* ---- trạng thái cho màn hình: chỉ gửi đều khi người dùng đang nhìn ---- */

    void nhinThay(boolean co) {
        hien = co;
        chinh.removeCallbacks(nhip);
        if (co) chinh.post(nhip); else dungHinh();
        if (trang != null) trang.lenh("eqNghi(" + !co + ")");
    }

    private final Runnable nhip = new Runnable() {
        @Override
        public void run() {
            guiTrangThai();
            chinh.postDelayed(this, hinh != null ? 50 : 500);
        }
    };

    boolean coMicro() { return checkSelfPermission(Manifest.permission.RECORD_AUDIO) == PackageManager.PERMISSION_GRANTED; }

    void guiTrangThai() {
        if (trang == null || !trang.san) return;
        if (hien && hinh == null && coMicro() && dem++ % 10 == 0) moHinh();
        try {
            boolean bat = hieuUng.dangXuLy(), nhac = am.isMusicActive();
            JSONObject st = new JSONObject().put("on", hieuUng.chung || hieuUng.soPhien() > 0).put("bat", bat).put("chung", hieuUng.chung).put("apps", nhac ? 1 : 0);
            JSONObject o = new JSONObject().put("st", st).put("dev", Loa.dangPhat(am)).put("bt", Loa.blue(this, am)).put("m", new JSONObject().put("l", 0).put("r", 0).put("g", 1))
                    .put("vol", am.getStreamVolume(AudioManager.STREAM_MUSIC) / (double) Math.max(1, am.getStreamMaxVolume(AudioManager.STREAM_MUSIC)))
                    .put("hinh", hinh != null).put("nen", getSystemService(PowerManager.class).isIgnoringBatteryOptimizations(getPackageName()));
            if (ManHinh.dangMo != null && ManHinh.dangMo.yt != null) o.put("yt", new JSONObject().put("bai", ManHinh.dangMo.yt.bai()));
            if (hinh != null && nhac) pho(o);
            trang.gui(o.toString());
        } catch (JSONException e) {
            Log.w("LoaXin", "trạng thái", e);
        }
    }

    /** Vừa được cấp quyền: mở ngay, đừng chờ tới lượt thử sau. */
    void hinhNgay() { dem = 0; guiTrangThai(); }

    private void moHinh() {
        try {
            hinh = new Visualizer(0);
            if (hinh.getEnabled()) hinh.setEnabled(false); // ứng dụng khác đang dùng chung thì phải tắt mới đổi cỡ được
            hinh.setCaptureSize(Math.min(1024, Visualizer.getCaptureSizeRange()[1]));
            hinh.setScalingMode(Visualizer.SCALING_MODE_NORMALIZED);
            hinh.setEnabled(true);
            imLang = 0;
        } catch (RuntimeException e) {
            Log.w("LoaXin", "không đọc được phổ", e);
            dungHinh();
        }
    }

    private void dungHinh() {
        if (hinh == null) return;
        hinh.release();
        hinh = null;
    }

    /** 80 dải từ 20 Hz tới 20 kHz, theo dB, cùng kiểu với bản Windows. */
    private void pho(JSONObject o) throws JSONException {
        int n = hinh.getCaptureSize();
        byte[] x = new byte[n];
        boolean co = false;
        if (hinh.getFft(x) == Visualizer.SUCCESS) for (int i = 2; i < n && !co; i++) co = x[i] != 0;
        if (!co) { // có nhạc mà nghe ra im lặng: thường do đầu ra vừa đổi, gắn lại sau khoảng 5 giây
            if (++imLang >= 100) { dungHinh(); moHinh(); }
            return;
        }
        imLang = 0;
        double hz = hinh.getSamplingRate() / 1000. / n;
        JSONArray a = new JSONArray(), tb = new JSONArray(); // a: đỉnh từng dải, để vẽ; tb: năng lượng trung bình, để tự chỉnh Equalizer (Visualizer nghe tiếng trước khi chỉnh)
        for (int i = 0; i < 80; i++) {
            double tu = 20 * Math.pow(1000, i / 80.) / hz, toi = 20 * Math.pow(1000, (i + 1) / 80.) / hz, v = 0;
            int k0 = (int) Math.max(1, Math.round(tu));
            double s = 0;
            int dem = 0;
            for (int k = k0; k <= Math.max(k0, toi) && k < n / 2; k++, dem++) {
                double m = Math.hypot(x[2 * k], x[2 * k + 1]);
                v = Math.max(v, m);
                s += m * m;
            }
            tb.put((int) Math.round(10 * Math.log10(s / Math.max(1, dem) / 16384 + 1e-14)) - 12);
            a.put((int) (20 * Math.log10(v / 128 + 1e-4)) - 12);
        }
        o.put("b", a).put("v", tb);
    }
}
