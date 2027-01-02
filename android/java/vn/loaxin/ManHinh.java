package vn.loaxin;

import android.Manifest;
import android.annotation.SuppressLint;
import android.app.Activity;
import android.content.ClipData;
import android.content.Intent;
import android.content.pm.PackageManager;
import android.content.res.Configuration;
import android.net.Uri;
import android.os.Build;
import android.os.Bundle;
import android.os.Handler;
import android.os.SystemClock;
import android.provider.Settings;
import android.util.Log;
import android.view.View;
import android.view.WindowManager;
import android.webkit.ValueCallback;
import android.widget.FrameLayout;
import android.widget.LinearLayout;
import android.widget.Toast;

import java.util.function.Consumer;

/** Cửa sổ ứng dụng: chỉ là chỗ hiện bảng điều khiển mà dịch vụ đang giữ. */
public final class ManHinh extends Activity {
    static ManHinh dangMo;
    FrameLayout goc, cho; // goc: cả cửa sổ; cho: chỗ của bảng điều khiển
    LinearLayout doc;
    KhungYT yt;
    private boolean thay, toan;
    private long sapLuc = -60001, hoiLuc;
    private ValueCallback<Uri[]> doiFile;
    private Consumer<Boolean> doiMicro;

    @Override
    protected void onCreate(Bundle b) {
        super.onCreate(b);
        dangMo = this;
        cho = new FrameLayout(this);
        doc = new LinearLayout(this);
        doc.setOrientation(LinearLayout.VERTICAL);
        doc.addView(cho, new LinearLayout.LayoutParams(-1, 0, 1));
        goc = new FrameLayout(this);
        goc.addView(doc);
        setContentView(goc);
        startForegroundService(new Intent(this, DichVu.class));
        if (Build.VERSION.SDK_INT >= 33 && b == null && checkSelfPermission(Manifest.permission.POST_NOTIFICATIONS) != PackageManager.PERMISSION_GRANTED)
            requestPermissions(new String[]{Manifest.permission.POST_NOTIFICATIONS}, 1);
        gan();
    }

    /** Dịch vụ dựng trang không đồng thời với cửa sổ nên chờ tới khi có. */
    private void gan() {
        DichVu d = DichVu.may;
        if (isDestroyed()) return;
        if (d == null || d.trang == null) { new Handler(getMainLooper()).postDelayed(this::gan, 30); return; }
        d.trang.gan(this, cho);
        d.nhinThay(thay);
    }

    @Override
    protected void onStart() { super.onStart(); thay = true; if (yt != null) yt.hien(true); if (DichVu.may != null) DichVu.may.nhinThay(true); }

    @Override
    protected void onStop() { thay = false; if (yt != null) yt.hien(false); if (DichVu.may != null) DichVu.may.nhinThay(false); super.onStop(); }

    @Override
    protected void onDestroy() {
        if (doiFile != null) doiFile.onReceiveValue(null);
        if (yt != null) { yt.huy(); yt = null; }
        if (DichVu.may != null && DichVu.may.trang != null) DichVu.may.trang.go(cho);
        if (dangMo == this) dangMo = null;
        super.onDestroy();
    }

    @Override
    @SuppressWarnings("deprecation")
    public void onBackPressed() { if (toan && DichVu.may != null && DichVu.may.trang != null) DichVu.may.trang.lenh("toanManHinh(false)"); else if (yt != null) yt.lui(); else moveTaskToBack(true); } // quay lại là về màn hình chính, nhạc vẫn được chỉnh

    @Override
    public void onConfigurationChanged(Configuration c) {
        super.onConfigurationChanged(c);
        if (yt != null) { yt.xoay(c); if (toan) yt.thu(); } else { doc.setOrientation(LinearLayout.VERTICAL); cho.setLayoutParams(new LinearLayout.LayoutParams(-1, 0, 1)); }
    }

    /** Hình theo nhạc phủ kín màn hình: ẩn thanh của máy, giữ màn hình sáng, thu khung YouTube lại một chấm để tiếng vẫn chạy. */
    @SuppressWarnings("deprecation")
    void toan(boolean co) {
        toan = co;
        getWindow().getDecorView().setSystemUiVisibility(co ? View.SYSTEM_UI_FLAG_FULLSCREEN | View.SYSTEM_UI_FLAG_HIDE_NAVIGATION | View.SYSTEM_UI_FLAG_IMMERSIVE_STICKY : 0);
        if (co) getWindow().addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON); else getWindow().clearFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON);
        if (yt != null) { if (co) yt.thu(); else yt.xoay(getResources().getConfiguration()); }
    }

    void xemYT(String link) {
        try {
            if (yt == null) yt = new KhungYT(this);
            yt.mo(link);
        } catch (RuntimeException e) { // máy không dựng được trình duyệt bên trong
            Log.w("LoaXin", "không dựng được khung YouTube", e);
            moNgoai(link);
            return;
        }
        if (DichVu.may != null) DichVu.may.guiTrangThai();
    }

    /** Trang YouTube sập vì máy thiếu bộ nhớ: tự mở lại một lần, vẫn sập thì nói rõ và đưa nút mở bằng app. */
    void ytSap(String link) {
        dongYT();
        boolean lai = SystemClock.elapsedRealtime() - sapLuc > 60000;
        sapLuc = SystemClock.elapsedRealtime();
        new Handler(getMainLooper()).postDelayed(() -> {
            if (isDestroyed() || yt != null) return;
            xemYT(link);
            if (!lai && yt != null) yt.hong("Máy không đủ bộ nhớ để mở YouTube trong khung này. Hãy tắt bớt ứng dụng rồi bấm Thử lại, hoặc mở bằng app YouTube. Tiếng vẫn được HinatechMusic chỉnh.", "sập hai lần");
        }, 800);
    }

    /** Mở bằng app YouTube của máy, không có thì bằng trình duyệt. */
    void moNgoai(String link) {
        try {
            startActivity(new Intent(Intent.ACTION_VIEW, Uri.parse(link)).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK));
        } catch (RuntimeException e) {
            Toast.makeText(this, "Máy chưa có app YouTube hay trình duyệt nào để mở.", Toast.LENGTH_LONG).show();
        }
    }

    void dongYT() {
        if (yt == null) return;
        yt.huy();
        yt = null;
        doc.setOrientation(LinearLayout.VERTICAL);
        cho.setLayoutParams(new LinearLayout.LayoutParams(-1, 0, 1));
        if (DichVu.may != null) DichVu.may.guiTrangThai();
    }

    void chonFile(ValueCallback<Uri[]> cb) {
        if (doiFile != null) doiFile.onReceiveValue(null);
        doiFile = cb;
        try {
            startActivityForResult(new Intent(Intent.ACTION_OPEN_DOCUMENT).addCategory(Intent.CATEGORY_OPENABLE).setType("*/*")
                    .putExtra(Intent.EXTRA_MIME_TYPES, new String[]{"audio/*", "video/mp4", "application/ogg"}).putExtra(Intent.EXTRA_ALLOW_MULTIPLE, true), 2);
        } catch (RuntimeException e) {
            doiFile = null;
            cb.onReceiveValue(null);
        }
    }

    @Override
    protected void onActivityResult(int ma, int kq, Intent d) {
        if (ma != 2 || doiFile == null) return;
        Uri[] r = null;
        if (kq == RESULT_OK && d != null) {
            ClipData c = d.getClipData();
            r = c == null ? new Uri[]{d.getData()} : new Uri[c.getItemCount()];
            if (c != null) for (int i = 0; i < r.length; i++) r[i] = c.getItemAt(i).getUri();
            for (Uri u : r) try { getContentResolver().takePersistableUriPermission(u, Intent.FLAG_GRANT_READ_URI_PERMISSION); } catch (RuntimeException ignored) { } // để còn đọc được khi cửa sổ đã đóng
        }
        doiFile.onReceiveValue(r);
        doiFile = null;
    }

    void xinMicro(Consumer<Boolean> xong) {
        if (checkSelfPermission(Manifest.permission.RECORD_AUDIO) == PackageManager.PERMISSION_GRANTED) { xong.accept(true); return; }
        doiMicro = xong;
        hoiLuc = SystemClock.elapsedRealtime();
        requestPermissions(new String[]{Manifest.permission.RECORD_AUDIO}, 3);
    }

    @Override
    public void onRequestPermissionsResult(int ma, String[] q, int[] kq) {
        if (ma != 3 || doiMicro == null) return;
        boolean duoc = kq.length > 0 && kq[0] == PackageManager.PERMISSION_GRANTED;
        if (!duoc && kq.length > 0 && SystemClock.elapsedRealtime() - hoiLuc < 400) { // Android không hỏi nữa vì đã từ chối trước đó: nút bấm sẽ như bị hỏng, nên đưa thẳng tới chỗ bật
            Toast.makeText(this, "Máy đang chặn quyền này. Vào Quyền, chọn Micrô, rồi chọn Cho phép.", Toast.LENGTH_LONG).show();
            try { startActivity(new Intent(Settings.ACTION_APPLICATION_DETAILS_SETTINGS, Uri.fromParts("package", getPackageName(), null))); } catch (RuntimeException ignored) { }
        }
        doiMicro.accept(duoc);
        doiMicro = null;
    }

    @SuppressLint("BatteryLife")
    void xinChayNen() {
        try {
            startActivity(new Intent(Settings.ACTION_REQUEST_IGNORE_BATTERY_OPTIMIZATIONS, Uri.parse("package:" + getPackageName())));
        } catch (RuntimeException e) {
            startActivity(new Intent(Settings.ACTION_SETTINGS));
        }
    }
}
