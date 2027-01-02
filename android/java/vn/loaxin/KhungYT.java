package vn.loaxin;

import android.annotation.SuppressLint;
import android.content.Intent;
import android.content.pm.ActivityInfo;
import android.content.res.Configuration;
import android.graphics.Bitmap;
import android.graphics.Color;
import android.net.Uri;
import android.net.http.SslError;
import android.os.Handler;
import android.os.Looper;
import android.os.SystemClock;
import android.util.Log;
import android.view.Gravity;
import android.view.View;
import android.view.ViewGroup;
import android.webkit.RenderProcessGoneDetail;
import android.webkit.SslErrorHandler;
import android.webkit.WebChromeClient;
import android.webkit.WebResourceError;
import android.webkit.WebResourceRequest;
import android.webkit.WebResourceResponse;
import android.webkit.WebSettings;
import android.webkit.WebView;
import android.webkit.WebViewClient;
import android.widget.Button;
import android.widget.FrameLayout;
import android.widget.LinearLayout;
import android.widget.ProgressBar;
import android.widget.TextView;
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
    private final FrameLayout cho; // chỗ của trang, báo lỗi hiện đè lên
    private final ProgressBar dangTai;
    private final LinearLayout bao;
    private final TextView baoChu;
    private final Handler hen = new Handler(Looper.getMainLooper());
    private String link = "";
    private boolean loi, trong; // trong: báo vì nhìn vào thấy trang trống, trang hiện ra muộn thì tự bỏ lời báo
    private long loiLuc;
    private int lanDo;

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
        dangTai = new ProgressBar(m, null, android.R.attr.progressBarStyleHorizontal);
        khung.addView(dangTai, new LinearLayout.LayoutParams(-1, Math.round(4 * m.getResources().getDisplayMetrics().density)));
        web = new WebView(m);
        web.setBackgroundColor(Color.rgb(0x0f, 0x11, 0x17));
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
                if (!r.hasGesture()) return !laGoogle(u.getScheme(), u.getHost()); // YouTube tự ghé trang của Google để hỏi trạng thái hoặc xác nhận rồi quay về, chặn thì trang trắng
                if ("accounts.google.com".equals(u.getHost())) Toast.makeText(m, "Google không cho đăng nhập trong khung này. Muốn dùng tài khoản của bạn, bấm “Mở app YouTube” trong HinatechMusic.", Toast.LENGTH_LONG).show();
                else if ("https".equals(u.getScheme()) || "http".equals(u.getScheme())) try { // đường dẫn ngoài YouTube: mở bằng trình duyệt của máy
                    m.startActivity(new Intent(Intent.ACTION_VIEW, u));
                } catch (RuntimeException ignored) {
                }
                return true;
            }

            @Override
            public void onPageStarted(WebView w, String u, Bitmap b) { if (choVao(Uri.parse(u).getScheme(), Uri.parse(u).getHost())) {
                link = u;
                if (loi && SystemClock.elapsedRealtime() - loiLuc < 1500) return; // trang báo lỗi của trình duyệt cũng gọi vào đây, đừng xóa lời vừa báo
                loi = false;
                bao.setVisibility(View.GONE);
            } henDo(); }

            @Override
            public void onReceivedError(WebView w, WebResourceRequest r, WebResourceError e) {
                if (r.isForMainFrame()) hong(e.getErrorCode() == ERROR_FAILED_SSL_HANDSHAKE ? MANG_LA : "Không tải được YouTube. Hãy kiểm tra Wi-Fi hoặc mạng của máy rồi bấm Thử lại.", String.valueOf(e.getDescription()));
            }

            @Override
            public void onReceivedHttpError(WebView w, WebResourceRequest r, WebResourceResponse p) {
                if (r.isForMainFrame() && choVao("https", r.getUrl().getHost())) hong("YouTube đang từ chối mở trong khung này. Bấm Thử lại, hoặc mở bằng app YouTube.", "mã " + p.getStatusCode());
            }

            @Override
            public void onReceivedSslError(WebView w, SslErrorHandler h, SslError e) { // luôn hủy, không bao giờ bỏ qua lỗi bảo mật
                h.cancel();
                if (choVao("https", Uri.parse(e.getUrl()).getHost())) hong(e.getPrimaryError() == SslError.SSL_UNTRUSTED || e.getPrimaryError() == SslError.SSL_IDMISMATCH ? MANG_LA : NGAY_GIO, "lỗi bảo mật " + e.getPrimaryError());
            }

            @Override
            public boolean onRenderProcessGone(WebView w, RenderProcessGoneDetail d) {
                m.ytSap(link);
                return true;
            }
        });
        web.setWebChromeClient(new WebChromeClient() {
            @Override
            public void onProgressChanged(WebView w, int p) { dangTai.setProgress(p); dangTai.setVisibility(p < 100 ? View.VISIBLE : View.INVISIBLE); }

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
        cho = new FrameLayout(m);
        cho.addView(web, new FrameLayout.LayoutParams(-1, -1));
        bao = new LinearLayout(m);
        bao.setOrientation(LinearLayout.VERTICAL);
        bao.setGravity(Gravity.CENTER);
        bao.setBackgroundColor(Color.rgb(0x0f, 0x11, 0x17));
        int le = Math.round(24 * m.getResources().getDisplayMetrics().density);
        bao.setPadding(le, le, le, le);
        baoChu = new TextView(m);
        baoChu.setTextColor(Color.WHITE);
        baoChu.setTextSize(18);
        baoChu.setGravity(Gravity.CENTER);
        bao.addView(baoChu, new LinearLayout.LayoutParams(-1, -2));
        for (Button b : new Button[]{nut("Thử lại", () -> mo(link)), nut("Mở bằng app YouTube", () -> m.moNgoai(link))}) {
            LinearLayout.LayoutParams p = new LinearLayout.LayoutParams(le * 10, -2);
            p.topMargin = le / 2;
            b.setBackgroundColor(Color.rgb(0x2a, 0x2f, 0x3d));
            bao.addView(b, p);
        }
        bao.setVisibility(View.GONE);
        cho.addView(bao, new FrameLayout.LayoutParams(-1, -1));
        khung.addView(cho, new LinearLayout.LayoutParams(-1, 0, 1));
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

    /** Trang Google mà YouTube tự ghé qua: hỏi trạng thái, đồng ý cookie, xác nhận không phải máy. */
    static boolean laGoogle(String kieu, String may) {
        return "https".equals(kieu) && may != null && may.toLowerCase(Locale.ROOT).matches("(accounts|consent|www)\\.google(\\.com?)?\\.[a-z]{2,3}");
    }

    private static final String NGAY_GIO = "Không mở được kết nối an toàn tới YouTube. Thường là do ngày giờ của máy bị sai: vào Cài đặt, bật Ngày giờ tự động, rồi bấm Thử lại.";

    private static final String MANG_LA = "Mạng đang dùng chặn hoặc đổi hướng YouTube. Nếu là Wi-Fi công cộng thì mở trình duyệt để đăng nhập Wi-Fi; nếu có phần mềm chặn quảng cáo hay VPN thì tắt thử; rồi bấm Thử lại. Máy quá cũ thì mở bằng app YouTube.";

    void mo(String l) {
        link = l;
        loi = false;
        bao.setVisibility(View.GONE);
        web.loadUrl(l);
        henDo();
    }

    /** Lỗi thì nói rõ vì sao và đưa đường khác, đừng để trang trắng. */
    void hong(String chu, String ma) {
        Log.w("LoaXin", "YouTube: " + chu + " (" + ma + ")");
        loi = true;
        trong = false;
        loiLuc = SystemClock.elapsedRealtime();
        baoChu.setText(chu);
        bao.setVisibility(View.VISIBLE);
    }

    /** Trang tải xong mà vẫn trống (trình duyệt của máy quá cũ, mạng treo) thì không có lỗi nào được báo, phải tự nhìn vào trang. */
    private void henDo() {
        hen.removeCallbacksAndMessages(null);
        lanDo = 0;
        hen.postDelayed(this::do1, 5000);
    }

    private void do1() {
        if (loi && !trong) return;
        web.evaluateJavascript("document.body?document.body.innerText.trim().length+document.querySelectorAll('video,img,input').length:0", s -> {
            if (loi && !trong || khung.getParent() == null) return;
            int n = 0;
            try { n = Integer.parseInt(s); } catch (NumberFormatException ignored) { }
            if (n > 8) { loi = trong = false; bao.setVisibility(View.GONE); return; }
            if (trong) { hen.postDelayed(this::do1, 4000); return; }
            if (++lanDo < 5) { hen.postDelayed(this::do1, 4000); return; } // mạng chậm thì chờ tới khoảng 20 giây
            int ban = banWebView();
            hong(ban > 0 && ban < 100 ? "Trình duyệt bên trong máy (Android System WebView) đang ở bản " + ban + ", quá cũ nên YouTube không hiện. Hãy cập nhật nó trong CH Play rồi bấm Thử lại, hoặc mở bằng app YouTube. Tiếng vẫn được HinatechMusic chỉnh."
                    : "YouTube tải mãi chưa xong. Kiểm tra mạng rồi bấm Thử lại, hoặc mở bằng app YouTube. Tiếng vẫn được HinatechMusic chỉnh.", "trang trống, WebView " + ban);
            trong = true;
            hen.postDelayed(this::do1, 4000);
        });
    }

    private static int banWebView() {
        try {
            return Integer.parseInt(WebView.getCurrentWebViewPackage().versionName.split("\\.")[0]);
        } catch (RuntimeException e) {
            return 0;
        }
    }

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
        hen.removeCallbacksAndMessages(null);
        boToan();
        m.doc.removeView(khung);
        cho.removeView(web);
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
