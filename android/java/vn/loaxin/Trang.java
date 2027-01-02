package vn.loaxin;

import android.annotation.SuppressLint;
import android.content.Context;
import android.content.Intent;
import android.content.MutableContextWrapper;
import android.graphics.Color;
import android.net.Uri;
import android.os.Handler;
import android.os.Looper;
import android.util.Log;
import android.view.ViewGroup;
import android.webkit.ConsoleMessage;
import android.webkit.JavascriptInterface;
import android.webkit.PermissionRequest;
import android.webkit.RenderProcessGoneDetail;
import android.webkit.ValueCallback;
import android.webkit.WebChromeClient;
import android.webkit.WebResourceRequest;
import android.webkit.WebResourceResponse;
import android.webkit.WebSettings;
import android.webkit.WebView;
import android.webkit.WebViewClient;

import java.io.ByteArrayInputStream;
import java.io.ByteArrayOutputStream;
import java.io.IOException;
import java.io.InputStream;
import java.nio.charset.StandardCharsets;

/** Bảng điều khiển (index.html). Dịch vụ giữ nó nên thoát màn hình vẫn đổi loa, đổi thể loại và phát file nhạc được. */
final class Trang {
    private static final String GOC = "https://loaxin.invalid/"; // địa chỉ giả, mọi thứ lấy trong gói ứng dụng
    private final DichVu dv;
    private final MutableContextWrapper khung;
    private final Handler chinh = new Handler(Looper.getMainLooper());
    WebView web;
    boolean san;
    private int sap;

    Trang(DichVu dv) {
        this.dv = dv;
        khung = new MutableContextWrapper(dv);
        tao(false);
    }

    @SuppressLint({"SetJavaScriptEnabled", "JavascriptInterface"})
    private void tao(boolean trong) {
        san = false;
        web = new WebView(khung);
        web.setBackgroundColor(Color.rgb(0x0f, 0x11, 0x17));
        web.setRendererPriorityPolicy(WebView.RENDERER_PRIORITY_IMPORTANT, false);
        WebSettings s = web.getSettings();
        s.setJavaScriptEnabled(true);
        s.setMediaPlaybackRequiresUserGesture(false);
        s.setAllowFileAccess(false);
        s.setTextZoom(100);
        web.addJavascriptInterface(new Cau(), "LoaAnd");
        web.setWebViewClient(new WebViewClient() {
            @Override
            public WebResourceResponse shouldInterceptRequest(WebView w, WebResourceRequest r) {
                String u = r.getUrl().toString();
                if (u.equals(GOC)) return new WebResourceResponse("text/html", "utf-8", new ByteArrayInputStream(trang()));
                if (!u.startsWith("http")) return null; // blob:, data:
                return new WebResourceResponse("text/plain", "utf-8", 404, "khong co", null, new ByteArrayInputStream(new byte[0]));
            }

            @Override
            public boolean shouldOverrideUrlLoading(WebView w, WebResourceRequest r) { return true; }

            @Override
            public boolean onRenderProcessGone(WebView w, RenderProcessGoneDetail d) { // máy thiếu bộ nhớ: dựng lại trang, bộ chỉnh âm vẫn chạy
                ViewGroup cha = (ViewGroup) w.getParent();
                if (cha != null) cha.removeView(w);
                w.destroy();
                tao(++sap > 3); // sập liên tục thì để trang trống, đừng dựng lại mãi cho tốn pin
                if (cha != null) cha.addView(web);
                return true;
            }
        });
        web.setWebChromeClient(new WebChromeClient() {
            @Override
            public boolean onShowFileChooser(WebView w, ValueCallback<Uri[]> cb, FileChooserParams p) {
                ManHinh m = ManHinh.dangMo;
                if (m == null) return false;
                m.chonFile(cb);
                return true;
            }

            @Override
            public void onPermissionRequest(PermissionRequest r) {
                ManHinh m = ManHinh.dangMo;
                boolean mic = r.getOrigin().toString().startsWith("https://loaxin.invalid") && r.getResources().length == 1 && PermissionRequest.RESOURCE_AUDIO_CAPTURE.equals(r.getResources()[0]);
                if (!mic || m == null) r.deny();
                else m.xinMicro(ok -> { if (ok) r.grant(r.getResources()); else r.deny(); });
            }

            @Override
            public boolean onConsoleMessage(ConsoleMessage c) {
                Log.i("LoaXin", "trang: " + c.message() + " dòng " + c.lineNumber());
                return true;
            }
        });
        if (trong) web.loadDataWithBaseURL(null, "<body style='font:18px sans-serif;padding:24px;background:#0f1117;color:#f2f1ee'>Không hiện được giao diện. Hãy cập nhật Android System WebView trong CH Play rồi mở lại. Bộ chỉnh âm vẫn đang chạy với mức lần trước.", "text/html", "utf-8", null); else web.loadUrl(GOC);
    }

    private byte[] trang() {
        try (InputStream in = dv.getAssets().open("index.html")) {
            ByteArrayOutputStream o = new ByteArrayOutputStream();
            byte[] b = new byte[16384];
            for (int n; (n = in.read(b)) > 0; ) o.write(b, 0, n);
            String luu = dv.luu.getString("s", "null").replace("<", "\\u003c");
            return new String(o.toByteArray(), StandardCharsets.UTF_8).replaceFirst("<head>",
                    java.util.regex.Matcher.quoteReplacement("<head><script>window.NATIVE={and:1,s:" + luu + "}</script>")).getBytes(StandardCharsets.UTF_8);
        } catch (IOException e) {
            return "Không đọc được giao diện".getBytes(StandardCharsets.UTF_8);
        }
    }

    void gan(ManHinh m, ViewGroup cho) {
        khung.setBaseContext(m);
        lenh("toanManHinh(false)"); // cửa sổ mới luôn mở ở cỡ thường
        ViewGroup cu = (ViewGroup) web.getParent();
        if (cu != null) cu.removeView(web);
        cho.addView(web, new ViewGroup.LayoutParams(-1, -1));
    }

    void go(ViewGroup cho) {
        if (web.getParent() != cho) return;
        cho.removeView(web);
        khung.setBaseContext(dv);
    }

    private static boolean laYT(String link) { return link.startsWith("https://www.youtube.com/") || link.startsWith("https://music.youtube.com/"); }

    void gui(String json) { if (san) web.evaluateJavascript("nhan(" + json + ")", null); }

    void lenh(String js) { if (san) web.evaluateJavascript(js, null); }

    void huy() {
        ViewGroup cha = (ViewGroup) web.getParent();
        if (cha != null) cha.removeView(web);
        web.destroy();
    }

    /** Các hàm trang gọi được. Trang chỉ nạp từ gói ứng dụng nên không có trang lạ nào chạm tới. */
    private final class Cau {
        private final BanThu banThu = new BanThu(dv);

        /** Lưu bản thu: mở, thêm từng khúc base64, rồi xong. */
        @JavascriptInterface
        public boolean ghiMo(String ten) { return banThu.mo(ten); }

        @JavascriptInterface
        public boolean ghiThem(String b64) { return banThu.them(b64); }

        @JavascriptInterface
        public String ghiXong() { return banThu.xong(); }

        @JavascriptInterface
        public void ghiChia() { chinh.post(() -> banThu.chia(ManHinh.dangMo != null ? ManHinh.dangMo : dv)); }

        @JavascriptInterface
        public void san() { chinh.post(() -> { san = true; dv.guiTrangThai(); }); }

        @JavascriptInterface
        public void dat(String json) { chinh.post(() -> dv.dat(json)); }

        @JavascriptInterface
        public void mo(String link) {
            if (laYT(link)) chinh.post(() -> { if (ManHinh.dangMo != null) ManHinh.dangMo.xemYT(link); });
        }

        @JavascriptInterface
        public void toan(boolean co) { chinh.post(() -> { if (ManHinh.dangMo != null) ManHinh.dangMo.toan(co); }); }

        @JavascriptInterface
        public void hienYT() { chinh.post(() -> { ManHinh m = ManHinh.dangMo; if (m != null && m.yt != null) m.yt.chia(false); }); }

        @JavascriptInterface
        public void dongYT() { chinh.post(() -> { if (ManHinh.dangMo != null) ManHinh.dangMo.dongYT(); }); }

        /** Mở bằng ứng dụng YouTube của máy, nơi người dùng đã đăng nhập. */
        @JavascriptInterface
        public void moNgoai(String link) {
            if (!laYT(link)) return;
            chinh.post(() -> {
                Context c = ManHinh.dangMo != null ? ManHinh.dangMo : dv;
                try {
                    c.startActivity(new Intent(Intent.ACTION_VIEW, Uri.parse(link)).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK));
                } catch (RuntimeException e) {
                    lenh("ytNote('Máy chưa có ứng dụng YouTube hay trình duyệt nào để mở.')");
                }
            });
        }

        /** Mở trang Bluetooth trong cài đặt của điện thoại. */
        @JavascriptInterface
        public void moBlue() {
            chinh.post(() -> {
                Context c = ManHinh.dangMo != null ? ManHinh.dangMo : dv;
                try {
                    c.startActivity(new Intent(android.provider.Settings.ACTION_BLUETOOTH_SETTINGS).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK));
                } catch (RuntimeException e) {
                    Log.w("LoaXin", "không mở được cài đặt Bluetooth", e);
                }
            });
        }

        @JavascriptInterface
        public void nhac(String viec) { chinh.post(() -> dv.nhac(viec)); }

        @JavascriptInterface
        public void hen(boolean co) { chinh.post(() -> dv.hen(co)); }

        @JavascriptInterface
        public void choHinh() { chinh.post(() -> { if (ManHinh.dangMo != null) ManHinh.dangMo.xinMicro(ok -> dv.guiTrangThai()); }); }

        @JavascriptInterface
        public void choNen() { chinh.post(() -> { if (ManHinh.dangMo != null) ManHinh.dangMo.xinChayNen(); }); }
    }
}
