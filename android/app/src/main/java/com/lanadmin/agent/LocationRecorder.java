package com.lanadmin.agent;

import android.Manifest;
import android.content.Context;
import android.content.pm.PackageManager;
import android.location.Location;
import android.location.LocationListener;
import android.location.LocationManager;
import android.os.Build;
import android.os.Bundle;
import android.os.Looper;
import android.util.Log;
import com.lanadmin.protocol.LocationHistory;
import java.io.FileInputStream;
import java.io.FileOutputStream;
import java.io.IOException;
import java.nio.charset.StandardCharsets;
import java.time.Instant;
import java.time.ZoneId;
import java.time.format.DateTimeFormatter;
import java.util.ArrayList;
import java.util.List;
import java.util.Locale;
import java.util.concurrent.CountDownLatch;
import java.util.concurrent.TimeUnit;

/** Tự ghi vị trí 10 phút một lần, lưu trong máy 7 ngày. Máy ra khỏi mạng vẫn ghi, về mạng thì xem được. */
final class LocationRecorder implements LocationListener {
    private static final long INTERVAL_MS = 10 * 60_000;
    private static final String FILE = "locations.json";

    private final Context context;
    private final LocationManager manager;
    private long lastStamp;
    private volatile CountDownLatch waiting;
    private boolean started;

    LocationRecorder(Context context) {
        this.context = context;
        manager = context.getSystemService(LocationManager.class);
    }

    static boolean permitted(Context context) {
        return context.checkSelfPermission(Manifest.permission.ACCESS_FINE_LOCATION) == PackageManager.PERMISSION_GRANTED;
    }

    private List<String> providers() {
        List<String> found = new ArrayList<>();
        List<String> all = manager.getAllProviders();
        if (Build.VERSION.SDK_INT >= 31 && all.contains(LocationManager.FUSED_PROVIDER)) found.add(LocationManager.FUSED_PROVIDER);
        else {
            if (all.contains(LocationManager.GPS_PROVIDER)) found.add(LocationManager.GPS_PROVIDER);
            if (all.contains(LocationManager.NETWORK_PROVIDER)) found.add(LocationManager.NETWORK_PROVIDER);
        }
        return found;
    }

    /** Gọi nhiều lần cũng được; chưa có quyền thì chưa làm gì. */
    synchronized void start() {
        if (started || !permitted(context)) return;
        try {
            for (String provider : providers()) {
                manager.requestLocationUpdates(provider, INTERVAL_MS, 0, this, Looper.getMainLooper());
                Location last = manager.getLastKnownLocation(provider);
                if (last != null && System.currentTimeMillis() - last.getTime() < INTERVAL_MS) record(last);
            }
            started = true;
        } catch (SecurityException e) {
            Log.w("LanAdmin", "Không theo dõi được vị trí", e);
        }
    }

    synchronized void stop() {
        manager.removeUpdates(this);
        started = false;
    }

    /** Lịch sử đã lưu; nếu bản mới nhất cũ quá 2 phút thì xin vị trí mới, chờ tối đa 8 giây. */
    String history() throws InterruptedException {
        if (!permitted(context)) throw new IllegalStateException("Tablet chưa cấp quyền vị trí cho LanAdmin Agent.");
        if (!manager.isLocationEnabled()) throw new IllegalStateException("Tablet đang tắt Vị trí trong Cài đặt.");
        start();
        boolean stale;
        synchronized (this) {
            stale = System.currentTimeMillis() - lastStamp > 2 * 60_000;
        }
        if (stale) requestNow();
        return read();
    }

    @SuppressWarnings("deprecation")
    private void requestNow() throws InterruptedException {
        CountDownLatch latch = new CountDownLatch(1);
        waiting = latch;
        LocationListener once = new LocationListener() {
            @Override
            public void onLocationChanged(Location location) {
                record(location);
            }

            @Override
            public void onStatusChanged(String provider, int status, Bundle extras) {}

            @Override
            public void onProviderEnabled(String provider) {}

            @Override
            public void onProviderDisabled(String provider) {}
        };
        try {
            for (String provider : providers()) manager.requestSingleUpdate(provider, once, Looper.getMainLooper());
            latch.await(8, TimeUnit.SECONDS);
        } catch (SecurityException e) {
            throw new IllegalStateException("Tablet không cho đọc vị trí.");
        } finally {
            manager.removeUpdates(once);
        }
    }

    private synchronized void record(Location location) {
        // Nhiều nguồn cùng báo: mỗi phút giữ một mục là đủ.
        long stamp = System.currentTimeMillis();
        if (stamp - lastStamp >= 60_000) {
            String time = DateTimeFormatter.ofPattern("yyyy-MM-dd'T'HH:mm:ss", Locale.ROOT)
                    .withZone(ZoneId.systemDefault()).format(Instant.ofEpochMilli(stamp));
            try {
                String updated = LocationHistory.add(read(), stamp, time, location.getLatitude(), location.getLongitude(),
                        Math.round(location.getAccuracy()));
                try (FileOutputStream out = context.openFileOutput(FILE, Context.MODE_PRIVATE)) {
                    out.write(updated.getBytes(StandardCharsets.UTF_8));
                }
                lastStamp = stamp;
            } catch (Exception e) {
                Log.w("LanAdmin", "Không lưu được vị trí", e);
            }
        }
        CountDownLatch latch = waiting;
        if (latch != null) latch.countDown();
    }

    private synchronized String read() {
        try (FileInputStream in = context.openFileInput(FILE)) {
            java.io.ByteArrayOutputStream bytes = new java.io.ByteArrayOutputStream();
            byte[] buffer = new byte[8192];
            for (int n; (n = in.read(buffer)) > 0; ) bytes.write(buffer, 0, n);
            return new String(bytes.toByteArray(), StandardCharsets.UTF_8);
        } catch (IOException e) {
            return "[]"; // Chưa ghi lần nào.
        }
    }

    void clear() {
        context.deleteFile(FILE);
    }

    @Override
    public void onLocationChanged(Location location) {
        record(location);
    }

    // Android 10 bắt buộc có các hàm này.
    @Override
    public void onStatusChanged(String provider, int status, Bundle extras) {}

    @Override
    public void onProviderEnabled(String provider) {}

    @Override
    public void onProviderDisabled(String provider) {}
}
