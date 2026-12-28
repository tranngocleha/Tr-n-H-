package vn.loaxin;

import android.Manifest;
import android.annotation.SuppressLint;
import android.app.Activity;
import android.content.ClipData;
import android.content.Intent;
import android.content.pm.PackageManager;
import android.net.Uri;
import android.os.Build;
import android.os.Bundle;
import android.os.Handler;
import android.provider.Settings;
import android.webkit.ValueCallback;
import android.widget.FrameLayout;

import java.util.function.Consumer;

/** Cửa sổ ứng dụng: chỉ là chỗ hiện bảng điều khiển mà dịch vụ đang giữ. */
public final class ManHinh extends Activity {
    static ManHinh dangMo;
    private FrameLayout cho;
    private boolean thay;
    private ValueCallback<Uri[]> doiFile;
    private Consumer<Boolean> doiMicro;

    @Override
    protected void onCreate(Bundle b) {
        super.onCreate(b);
        dangMo = this;
        cho = new FrameLayout(this);
        setContentView(cho);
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
    protected void onStart() { super.onStart(); thay = true; if (DichVu.may != null) DichVu.may.nhinThay(true); }

    @Override
    protected void onStop() { thay = false; if (DichVu.may != null) DichVu.may.nhinThay(false); super.onStop(); }

    @Override
    protected void onDestroy() {
        if (doiFile != null) doiFile.onReceiveValue(null);
        if (DichVu.may != null && DichVu.may.trang != null) DichVu.may.trang.go(cho);
        if (dangMo == this) dangMo = null;
        super.onDestroy();
    }

    @Override
    @SuppressWarnings("deprecation")
    public void onBackPressed() { moveTaskToBack(true); } // quay lại là về màn hình chính, nhạc vẫn được chỉnh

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
        requestPermissions(new String[]{Manifest.permission.RECORD_AUDIO}, 3);
    }

    @Override
    public void onRequestPermissionsResult(int ma, String[] q, int[] kq) {
        if (ma != 3 || doiMicro == null) return;
        doiMicro.accept(kq.length > 0 && kq[0] == PackageManager.PERMISSION_GRANTED);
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
