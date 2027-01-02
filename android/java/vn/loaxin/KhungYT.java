package vn.loaxin;

import android.annotation.SuppressLint;
import android.content.Intent;
import android.content.pm.ActivityInfo;
import android.content.res.Configuration;
import android.graphics.Color;
import android.net.Uri;
import android.view.View;
import android.view.ViewGroup;
import android.webkit.RenderProcessGoneDetail;
import android.webkit.WebChromeClient;
import android.webkit.WebResourceRequest;
import android.webkit.WebSettings;
import android.webkit.WebView;
import android.webkit.WebViewClient;
import android.widget.Button;
import android.widget.FrameLayout;
import android.widget.LinearLayout;
import android.widget.Toast;

import java.util.Locale;

/**
 * Xem YouTube ngay trong ứng dụng: trang YouTube nguyên bản trong một trình duyệt riêng, không có cầu nối nào tới HinatechMusic.
 * Tiếng của nó đi qua đầu ra chung của máy nên được chỉnh như mọi ứng dụng khác.
 */
final class KhungYT {
    private final ManHinh m;
    private final LinearLayout khung;
    private final Button chinh;
    private final WebView web;
    private View toanManHinh;
    private WebChromeClient.CustomViewCallback xongToan;
    private boolean chia;

    @SuppressLint("SetJavaScriptEnabled")
    KhungYT(ManHinh m) {
        this.m = m;
        khung = new LinearLayout(m);
        khung.setOrientation(LinearLayout.VERTICAL);
        LinearLayout thanh = new LinearLayout(m);
        thanh.setBackgroundColor(Color.rgb(0x18, 0x1b, 0x24));
        thanh.addView(nut("Quay lại", this::lui), o());
        chinh = nut("Chỉnh âm", () -> chia(!chia));
        thanh.addView(chinh, o());
        thanh.addView(nut("Đóng", m::dongYT), o());
        khung.addView(thanh, new LinearLayout.LayoutParams(-1, -2));
        web = new WebView(m);
        WebSettings s = web.getSettings();
        s.setJavaScriptEnabled(true);
        s.setDomStorageEnabled(true);
        s.setAllowFileAccess(false);
        s.setAllowContentAccess(false);
        web.setWebViewClient(new WebViewClient() {
            @Override
            public boolean shouldOverrideUrlLoading(WebView w, WebResourceRequest r) {
                if (!r.isForMainFrame()) return false;
                Uri u = r.getUrl();
                if (choVao(u.getScheme(), u.getHost())) return false;
                if (!r.hasGesture()) return !"accounts.google.com".equals(u.getHost()); // YouTube tự ghé trang này để hỏi trạng thái rồi quay về
                if ("accounts.google.com".equals(u.getHost())) Toast.makeText(m, "Google không cho đăng nhập trong khung này. Muốn dùng tài khoản của bạn, bấm “Mở app YouTube” trong HinatechMusic.", Toast.LENGTH_LONG).show();
                else if ("https".equals(u.getScheme()) || "http".equals(u.getScheme())) try { // đường dẫn ngoài YouTube: mở bằng trình duyệt của máy
                    m.startActivity(new Intent(Intent.ACTION_VIEW, u));
                } catch (RuntimeException ignored) {
                }
                return true;
            }

            @Override
            public boolean onRenderProcessGone(WebView w, RenderProcessGoneDetail d) {
                m.dongYT();
                Toast.makeText(m, "Máy thiếu bộ nhớ nên YouTube đã đóng. Bạn mở lại nhé.", Toast.LENGTH_LONG).show();
                return true;
            }
        });
        web.setWebChromeClient(new WebChromeClient() {
            @Override
            public void onReceivedTitle(WebView w, String t) { if (DichVu.may != null) DichVu.may.guiTrangThai(); }

            @Override
            public void onShowCustomView(View v, CustomViewCallback cb) {
                if (toanManHinh != null) { cb.onCustomViewHidden(); return; }
                toanManHinh = v;
                xongToan = cb;
                v.setBackgroundColor(Color.BLACK);
                m.goc.addView(v, new FrameLayout.LayoutParams(-1, -1));
                m.setRequestedOrientation(ActivityInfo.SCREEN_ORIENTATION_SENSOR_LANDSCAPE);
                anThanh(true);
            }

            @Override
            public void onHideCustomView() { boToan(); }
        });
        khung.addView(web, new LinearLayout.LayoutParams(-1, 0, 1));
        m.doc.addView(khung, 0);
        xoay(m.getResources().getConfiguration());
        chia(false);
    }

    /** Chỉ trang của YouTube được mở trong khung. */
    static boolean choVao(String kieu, String may) {
        if (!"https".equals(kieu) || may == null) return false;
        String h = may.toLowerCase(Locale.ROOT);
        return h.equals("youtube.com") || h.endsWith(".youtube.com") || h.equals("youtu.be") || h.equals("consent.google.com");
    }

    void mo(String link) { web.loadUrl(link); }

    /** Phát hoặc tạm dừng video đang xem. */
    void phat(boolean co) { web.evaluateJavascript("document.querySelectorAll('video').forEach(v=>v." + (co ? "play" : "pause") + "())", null); }

    /** Màn hình đôi: YouTube một nửa, bảng chỉnh một nửa. */
    void chia(boolean co) {
        chia = co;
        chinh.setText(co ? "Xem to" : "Chỉnh âm");
        m.cho.setVisibility(co ? View.VISIBLE : View.GONE);
        if (co && DichVu.may != null && DichVu.may.trang != null) DichVu.may.trang.lenh("document.getElementById('presets').scrollIntoView()");
    }

    void xoay(Configuration c) {
        boolean ngang = c.orientation == Configuration.ORIENTATION_LANDSCAPE;
        m.doc.setOrientation(ngang ? LinearLayout.HORIZONTAL : LinearLayout.VERTICAL);
        for (View v : new View[]{khung, m.cho}) v.setLayoutParams(new LinearLayout.LayoutParams(ngang ? 0 : -1, ngang ? -1 : 0, 1));
    }

    /** Thu lại còn một chấm, không ẩn hẳn vì ẩn thì YouTube dừng phát. */
    void thu() {
        m.doc.setOrientation(LinearLayout.VERTICAL);
        khung.setLayoutParams(new LinearLayout.LayoutParams(-1, 1));
        m.cho.setLayoutParams(new LinearLayout.LayoutParams(-1, 0, 1));
    }

    /** Nút quay lại: thoát toàn màn hình, lùi trang, rồi mới đóng. */
    void lui() {
        if (toanManHinh != null) boToan(); else if (web.canGoBack()) web.goBack(); else m.dongYT();
    }

    String bai() { return tenBai(web.getTitle()); }

    static String tenBai(String t) {
        if (t == null) return "";
        t = t.trim().replaceFirst("^\\([0-9+]+\\) ", "");
        for (String duoi : new String[]{" - YouTube Music", " - YouTube"}) if (t.endsWith(duoi)) return t.substring(0, t.length() - duoi.length());
        return "";
    }

    /** Cửa sổ khuất thì YouTube dừng, như trong mọi trình duyệt. */
    void hien(boolean co) { if (co) web.onResume(); else web.onPause(); }

    void huy() {
        boToan();
        m.doc.removeView(khung);
        khung.removeView(web);
        web.destroy();
        m.cho.setVisibility(View.VISIBLE);
    }

    private void boToan() {
        if (toanManHinh == null) return;
        m.goc.removeView(toanManHinh);
        toanManHinh = null;
        m.setRequestedOrientation(ActivityInfo.SCREEN_ORIENTATION_UNSPECIFIED);
        anThanh(false);
        xongToan.onCustomViewHidden();
    }

    @SuppressWarnings("deprecation")
    private void anThanh(boolean an) {
        m.getWindow().getDecorView().setSystemUiVisibility(an ? View.SYSTEM_UI_FLAG_FULLSCREEN | View.SYSTEM_UI_FLAG_HIDE_NAVIGATION | View.SYSTEM_UI_FLAG_IMMERSIVE_STICKY : 0);
    }

    private Button nut(String chu, Runnable viec) {
        Button b = new Button(m, null, android.R.attr.borderlessButtonStyle);
        b.setText(chu);
        b.setAllCaps(false);
        b.setTextColor(Color.WHITE);
        b.setOnClickListener(v -> viec.run());
        return b;
    }

    private static ViewGroup.LayoutParams o() { return new LinearLayout.LayoutParams(0, -2, 1); }
}
