package com.lanadmin.agent;

import android.app.AppOpsManager;
import android.app.Notification;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.PendingIntent;
import android.app.Service;
import android.app.usage.UsageEvents;
import android.app.usage.UsageStatsManager;
import android.content.BroadcastReceiver;
import android.content.Context;
import android.content.Intent;
import android.content.IntentFilter;
import android.content.pm.PackageManager;
import android.content.pm.ServiceInfo;
import android.media.projection.MediaProjectionManager;
import android.net.wifi.WifiManager;
import android.os.BatteryManager;
import android.os.Build;
import android.os.Environment;
import android.os.Handler;
import android.os.IBinder;
import android.os.Looper;
import android.os.PowerManager;
import android.os.Process;
import android.os.StatFs;
import android.os.SystemClock;
import android.provider.Settings;
import android.security.keystore.KeyGenParameterSpec;
import android.security.keystore.KeyProperties;
import android.util.Log;
import android.widget.Toast;
import com.lanadmin.protocol.Actions;
import com.lanadmin.protocol.AgentServer;
import com.lanadmin.protocol.BlockList;
import com.lanadmin.protocol.Credential;
import com.lanadmin.protocol.ForegroundTime;
import com.lanadmin.protocol.InstallGate;
import java.io.IOException;
import java.net.DatagramPacket;
import java.net.DatagramSocket;
import java.net.InetSocketAddress;
import java.nio.charset.StandardCharsets;
import java.security.KeyPairGenerator;
import java.security.KeyStore;
import java.security.spec.ECGenParameterSpec;
import java.time.Instant;
import java.time.LocalDate;
import java.time.ZoneId;
import java.time.format.DateTimeFormatter;
import java.util.Locale;
import org.json.JSONArray;
import org.json.JSONException;
import org.json.JSONObject;
import java.util.ArrayList;
import java.util.List;
import javax.net.ssl.KeyManagerFactory;
import javax.net.ssl.SSLContext;

/** Dịch vụ nền có thông báo cố định, để người cầm máy luôn biết máy đang được quản lý. */
public final class AgentService extends Service implements Actions {
    static final String EXTRA_RESULT = "result";
    static final String EXTRA_DATA = "data";
    private static final int CONTROL_PORT = 47800;
    private static final int DISCOVERY_PORT = 47801;
    private static final int BLOCKER_PORT = 47802; // Bảng điều khiển gửi lệnh chặn tới cổng này.
    private static final String TAG = "LanAdmin";
    private static final String KEY_ALIAS = "lanadmin-tls";

    private final Handler main = new Handler(Looper.getMainLooper());
    private final List<String> admins = new ArrayList<>();
    private final List<AgentServer> servers = new ArrayList<>();
    private Policy policy;
    private LocationRecorder locations;
    private DatagramSocket discovery;
    private WifiManager.MulticastLock multicast;
    private WifiManager.WifiLock wifi;
    private volatile ScreenCapture capture;
    private Runnable pendingRestart;
    private InstallGate gate;
    private final Runnable closeInstalls = this::applyGate;
    static AgentService running; // Để màn hình chính gửi yêu cầu xin cài.

    // Ứng dụng mới cài cũng phải bị chặn nếu nằm trong danh sách.
    private final BroadcastReceiver installed = new BroadcastReceiver() {
        @Override
        public void onReceive(Context context, Intent intent) {
            // Cập nhật ứng dụng có sẵn không tính là cài mới.
            if (!intent.getBooleanExtra(Intent.EXTRA_REPLACING, false) && intent.getData() != null
                    && gate.open(SystemClock.elapsedRealtime())) {
                gate.installed(label(intent.getData().getSchemeSpecificPart()));
                applyGate();
            }
            reapply();
        }
    };

    @Override
    public void onCreate() {
        super.onCreate();
        policy = new Policy(this);
        gate = new InstallGate(Store.installs(this));
        running = this;
        getSystemService(NotificationManager.class).createNotificationChannel(
                new NotificationChannel("agent", "Trạng thái quản lý", NotificationManager.IMPORTANCE_LOW));
        locations = new LocationRecorder(this);
        policy.allowLocation(); // Phải có quyền trước khi khai báo dịch vụ loại "location".
        startForeground(1, notification(), serviceTypes());

        IntentFilter filter = new IntentFilter(Intent.ACTION_PACKAGE_ADDED);
        filter.addDataScheme("package");
        registerReceiver(installed, filter);

        WifiManager manager = getSystemService(WifiManager.class);
        multicast = manager.createMulticastLock(TAG); // Không có khóa này thì Android bỏ gói broadcast.
        multicast.acquire();
        wifi = manager.createWifiLock(WifiManager.WIFI_MODE_FULL_HIGH_PERF, TAG);
        wifi.acquire();

        policy.protect();
        applyGate();
        reapply();
        startServers();
        locations.start();
    }

    private int serviceTypes() {
        int types = ServiceInfo.FOREGROUND_SERVICE_TYPE_CONNECTED_DEVICE;
        if (LocationRecorder.permitted(this)) types |= ServiceInfo.FOREGROUND_SERVICE_TYPE_LOCATION;
        return types;
    }

    /** Áp dụng trạng thái khóa cài đặt và lưu lại; hẹn giờ khóa khi hết lượt duyệt. */
    private synchronized void applyGate() {
        long uptime = SystemClock.elapsedRealtime();
        gate.expire(uptime);
        Store.saveInstalls(this, gate.toJson());
        main.removeCallbacks(closeInstalls);
        if (policy.isOwner()) policy.gateInstalls(gate.locked(), gate.open(uptime));
        if (gate.open(uptime)) main.postDelayed(closeInstalls, InstallGate.WINDOW_MS);
    }

    @Override
    public String getInstalls() {
        return gate.toJson();
    }

    @Override
    public synchronized void setInstallLock(boolean on) {
        if (!policy.isOwner()) throw new IllegalStateException("Cần Device Owner để khóa cài đặt.");
        gate.setLocked(on);
        applyGate();
    }

    @Override
    public synchronized void decideInstall(String id, boolean approve) {
        gate.decide(id, approve, SystemClock.elapsedRealtime());
        applyGate();
        String text = approve
                ? "Đã được duyệt cài: " + gate.text() + ".\nMở CH Play và cài trong 10 phút (một ứng dụng)."
                : "Yêu cầu cài " + gate.text() + " không được duyệt.";
        main.post(() -> showMessage(text));
    }

    /** Người dùng tablet xin cài ứng dụng. */
    synchronized void askInstall(String text) {
        gate.ask(text, System.currentTimeMillis());
        applyGate();
    }

    private void reapply() {
        if (!policy.isOwner()) return;
        try {
            policy.apply(Store.blocks(this));
        } catch (RuntimeException e) {
            Log.w(TAG, "Không áp dụng được danh sách chặn", e);
        }
    }

    private void startServers() {
        Credential credential = Store.credential(this);
        if (credential == null) return;
        try {
            KeyStore store = KeyStore.getInstance("AndroidKeyStore");
            store.load(null);
            if (!store.containsAlias(KEY_ALIAS)) {
                // AndroidKeyStore tự tạo chứng chỉ tự ký; khóa riêng không rời khỏi máy.
                KeyPairGenerator generator = KeyPairGenerator.getInstance(KeyProperties.KEY_ALGORITHM_EC, "AndroidKeyStore");
                generator.initialize(new KeyGenParameterSpec.Builder(KEY_ALIAS, KeyProperties.PURPOSE_SIGN)
                        .setAlgorithmParameterSpec(new ECGenParameterSpec("secp256r1"))
                        .setDigests(KeyProperties.DIGEST_NONE, KeyProperties.DIGEST_SHA256,
                                KeyProperties.DIGEST_SHA384, KeyProperties.DIGEST_SHA512)
                        .build());
                generator.generateKeyPair();
            }
            KeyManagerFactory keys = KeyManagerFactory.getInstance(KeyManagerFactory.getDefaultAlgorithm());
            keys.init(store, null);
            SSLContext tls = SSLContext.getInstance("TLS");
            tls.init(keys.getKeyManagers(), null, null);
            byte[] certificate = store.getCertificate(KEY_ALIAS).getEncoded();
            for (int port : new int[] {CONTROL_PORT, BLOCKER_PORT})
                servers.add(new AgentServer(credential, this, tls, certificate, port));
            discovery = new DatagramSocket(null);
            discovery.setReuseAddress(true);
            discovery.bind(new InetSocketAddress(DISCOVERY_PORT));
            new Thread(this::answerDiscovery, "discovery").start();
        } catch (Exception e) {
            Log.e(TAG, "Không khởi động được agent", e);
            Toast.makeText(this, "LanAdmin không khởi động được: " + e.getMessage(), Toast.LENGTH_LONG).show();
        }
    }

    private void answerDiscovery() {
        byte[] buffer = new byte[64];
        String name = Settings.Global.getString(getContentResolver(), Settings.Global.DEVICE_NAME);
        byte[] reply = ("LANADMIN!|" + CONTROL_PORT + "|" + (name == null ? Build.MODEL : name))
                .getBytes(StandardCharsets.UTF_8);
        while (!discovery.isClosed()) {
            try {
                DatagramPacket request = new DatagramPacket(buffer, buffer.length);
                discovery.receive(request);
                if ("LANADMIN?".equals(new String(buffer, 0, request.getLength(), StandardCharsets.UTF_8))) {
                    discovery.send(new DatagramPacket(reply, reply.length, request.getSocketAddress()));
                    if (gate.pending()) {
                        byte[] notice = "LANADMIN!REQ".getBytes(StandardCharsets.UTF_8);
                        discovery.send(new DatagramPacket(notice, notice.length, request.getSocketAddress()));
                    }
                }
            } catch (IOException e) {
                Log.d(TAG, "Lỗi tìm máy", e);
            }
        }
    }

    @Override
    public int onStartCommand(Intent intent, int flags, int startId) {
        if (intent != null && intent.hasExtra(EXTRA_DATA)) startCapture(intent);
        else if (servers.isEmpty()) startServers();
        return START_STICKY;
    }

    @SuppressWarnings("deprecation")
    private void startCapture(Intent intent) {
        // Android 14: phải khai báo loại mediaProjection trước khi lấy MediaProjection.
        startForeground(1, notification(), serviceTypes() | ServiceInfo.FOREGROUND_SERVICE_TYPE_MEDIA_PROJECTION);
        if (capture != null) capture.close();
        Intent data = intent.getParcelableExtra(EXTRA_DATA);
        capture = new ScreenCapture(this, getSystemService(MediaProjectionManager.class)
                .getMediaProjection(intent.getIntExtra(EXTRA_RESULT, 0), data), stopped -> {
                    if (capture == stopped) capture = null; // Phiên cũ dừng không được xóa phiên mới.
                });
    }

    private Notification notification() {
        String text = admins.isEmpty() ? "Tablet này đang được quản lý" + (LocationRecorder.permitted(this) ? ", có ghi vị trí" : "")
                : "Quản trị viên (" + String.join(", ", admins) + ") đang kết nối";
        return new Notification.Builder(this, "agent")
                .setSmallIcon(android.R.drawable.ic_lock_idle_lock)
                .setContentTitle("LanAdmin")
                .setContentText(text)
                .setOngoing(true)
                .setContentIntent(PendingIntent.getActivity(this, 0, new Intent(this, MainActivity.class),
                        PendingIntent.FLAG_IMMUTABLE))
                .build();
    }

    @Override
    public void sessionChanged(String adminAddress, boolean connected) {
        main.post(() -> {
            boolean wasEmpty = admins.isEmpty();
            if (connected) admins.add(adminAddress);
            else admins.remove(adminAddress);
            getSystemService(NotificationManager.class).notify(1, notification());
            if (wasEmpty && connected)
                Toast.makeText(this, "Quản trị viên đang kết nối tới máy này", Toast.LENGTH_LONG).show();
        });
    }

    @Override
    public byte[] captureScreen(int maxWidth) throws Exception {
        ScreenCapture current = capture;
        if (current == null)
            throw new IllegalStateException("Tablet chưa bật chia sẻ màn hình (mở LanAdmin Agent trên tablet).");
        return current.jpeg(maxWidth);
    }

    @Override
    public void lock() {
        policy.lock();
    }

    @Override
    public void showMessage(String text) {
        startActivity(new Intent(this, MessageActivity.class)
                .putExtra(Intent.EXTRA_TEXT, text)
                .addFlags(Intent.FLAG_ACTIVITY_NEW_TASK | Intent.FLAG_ACTIVITY_MULTIPLE_TASK));
        if (!policy.isOwner())
            throw new IllegalStateException("Tablet chưa là Device Owner nên tin nhắn có thể không hiện.");
    }

    @Override
    public synchronized void restart(int delaySeconds) {
        if (!policy.isOwner()) throw new IllegalStateException("Cần Device Owner để khởi động lại.");
        cancelPending();
        pendingRestart = policy::reboot;
        // Chờ ít nhất 1 giây để kịp trả lời bảng điều khiển trước khi máy tắt.
        main.postDelayed(pendingRestart, Math.max(1, delaySeconds) * 1000L);
        main.post(() -> Toast.makeText(this, "Quản trị viên sẽ khởi động lại máy sau " + delaySeconds + " giây. Hãy lưu công việc.",
                Toast.LENGTH_LONG).show());
    }

    @Override
    public synchronized void cancelRestart() {
        if (pendingRestart == null) throw new IllegalStateException("Không có lịch khởi động lại.");
        cancelPending();
    }

    private void cancelPending() {
        if (pendingRestart != null) main.removeCallbacks(pendingRestart);
        pendingRestart = null;
    }

    @Override
    public BlockList getBlocks() {
        return Store.blocks(this);
    }

    @Override
    public synchronized void setBlocks(BlockList blocks) {
        policy.apply(blocks);
        Store.save(this, blocks);
    }

    @Override
    public String getRestrictions() {
        return policy.restrictions();
    }

    @Override
    public void setRestrictions(String json) throws JSONException {
        policy.restrict(json);
    }

    @Override
    public void setMute(boolean on) {
        policy.mute(on);
    }

    @Override
    public void setBlank(boolean on) {
        policy.allowLockTask(on || BlankActivity.isShowing()); // Đang bỏ che thì gỡ ghim trước rồi mới thu quyền.
        main.post(() -> {
            BlankActivity.wanted = on;
            if (on) {
                startActivity(new Intent(this, BlankActivity.class).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK));
            } else {
                BlankActivity.close();
                policy.allowLockTask(false);
            }
        });
    }

    /** Thời gian mỗi ứng dụng ở phía trước trong ngày. Android chỉ giữ chi tiết này trong ít ngày. */
    @Override
    public String getActivity(String day) throws JSONException {
        AppOpsManager ops = getSystemService(AppOpsManager.class);
        if (ops.unsafeCheckOpNoThrow(AppOpsManager.OPSTR_GET_USAGE_STATS, Process.myUid(), getPackageName())
                != AppOpsManager.MODE_ALLOWED)
            throw new IllegalStateException("Tablet chưa cấp quyền Truy cập dữ liệu sử dụng (mở LanAdmin Agent).");
        LocalDate date = LocalDate.parse(day);
        ZoneId zone = ZoneId.systemDefault();
        long from = date.atStartOfDay(zone).toInstant().toEpochMilli();
        long to = date.plusDays(1).atStartOfDay(zone).toInstant().toEpochMilli();
        long now = System.currentTimeMillis();

        ForegroundTime time = new ForegroundTime(from, to);
        // Lùi vài giờ để tính cả ứng dụng mở từ trước nửa đêm.
        UsageEvents events = getSystemService(UsageStatsManager.class).queryEvents(from - 6 * 3600_000L, Math.min(to, now));
        UsageEvents.Event event = new UsageEvents.Event();
        while (events.getNextEvent(event)) {
            switch (event.getEventType()) {
                case UsageEvents.Event.ACTIVITY_RESUMED:
                    time.resumed(event.getPackageName(), event.getTimeStamp());
                    break;
                case UsageEvents.Event.ACTIVITY_PAUSED:
                    time.paused(event.getPackageName(), event.getTimeStamp());
                    break;
                case UsageEvents.Event.SCREEN_NON_INTERACTIVE:
                case UsageEvents.Event.KEYGUARD_SHOWN:
                case UsageEvents.Event.DEVICE_SHUTDOWN:
                    time.screenOff(event.getTimeStamp());
                    break;
                default:
                    break;
            }
        }

        JSONArray list = new JSONArray();
        DateTimeFormatter format = DateTimeFormatter.ofPattern("yyyy-MM-dd'T'HH:mm:ss", Locale.ROOT).withZone(zone);
        for (ForegroundTime.Entry entry : time.finish(Math.min(to, now))) {
            if (entry.app.equals(getPackageName())) continue;
            list.put(new JSONObject()
                    .put("App", entry.app)
                    .put("Title", label(entry.app))
                    .put("Seconds", entry.millis / 1000)
                    .put("First", format.format(Instant.ofEpochMilli(entry.first)))
                    .put("Last", format.format(Instant.ofEpochMilli(entry.last))));
        }
        return list.toString();
    }

    private String label(String app) {
        try {
            PackageManager packages = getPackageManager();
            return packages.getApplicationLabel(packages.getApplicationInfo(app, 0)).toString();
        } catch (PackageManager.NameNotFoundException e) {
            return app;
        }
    }

    @Override
    public String getLocations() throws InterruptedException {
        return locations.history();
    }

    @Override
    public String getInfo() {
        BatteryManager battery = getSystemService(BatteryManager.class);
        StatFs disk = new StatFs(Environment.getDataDirectory().getPath());
        return "Model: " + Build.MANUFACTURER + " " + Build.MODEL
                + "\nAndroid: " + Build.VERSION.RELEASE
                + "\nPin: " + battery.getIntProperty(BatteryManager.BATTERY_PROPERTY_CAPACITY) + "%"
                + (battery.isCharging() ? " (đang sạc)" : "")
                + "\nBộ nhớ trống: " + disk.getAvailableBytes() / (1 << 30) + " / " + disk.getTotalBytes() / (1 << 30) + " GB"
                + "\nMàn hình: " + (getSystemService(PowerManager.class).isInteractive() ? "đang bật" : "đang tắt")
                + "\nỨng dụng đang mở: " + foregroundApp()
                + "\nDevice Owner: " + (policy.isOwner() ? "có" : "không")
                + "\nChia sẻ màn hình: " + (capture != null ? "đang bật" : "tắt");
    }

    private String foregroundApp() {
        long now = System.currentTimeMillis();
        UsageEvents events = getSystemService(UsageStatsManager.class).queryEvents(now - 12 * 3600_000L, now);
        UsageEvents.Event event = new UsageEvents.Event();
        String last = null;
        while (events.getNextEvent(event))
            if (event.getEventType() == UsageEvents.Event.ACTIVITY_RESUMED) last = event.getPackageName();
        return last == null ? "không rõ (cần cấp quyền Truy cập dữ liệu sử dụng)" : last;
    }

    @Override
    public IBinder onBind(Intent intent) {
        return null;
    }

    @Override
    public void onDestroy() {
        locations.stop();
        main.removeCallbacks(closeInstalls);
        running = null;
        for (AgentServer server : servers) server.close();
        servers.clear();
        if (discovery != null) discovery.close();
        if (capture != null) capture.close();
        cancelPending();
        unregisterReceiver(installed);
        multicast.release();
        wifi.release();
        super.onDestroy();
    }
}
