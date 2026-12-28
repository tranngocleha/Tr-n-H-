package com.lanadmin.agent;

import android.Manifest;
import android.app.admin.DevicePolicyManager;
import android.content.ComponentName;
import android.content.Context;
import android.content.Intent;
import android.content.pm.PackageManager;
import android.content.pm.ResolveInfo;
import android.net.Uri;
import android.os.Build;
import android.os.Bundle;
import android.os.UserManager;
import com.lanadmin.protocol.BlockList;
import java.util.ArrayList;
import java.util.Arrays;
import java.util.HashSet;
import java.util.List;
import java.util.Set;
import org.json.JSONArray;
import org.json.JSONException;
import org.json.JSONObject;

/** Các việc cần quyền Device Owner. */
final class Policy {
    private static final String CHROME = "com.android.chrome";

    private final Context context;
    private final DevicePolicyManager manager;
    private final ComponentName admin;

    Policy(Context context) {
        this.context = context;
        manager = context.getSystemService(DevicePolicyManager.class);
        admin = new ComponentName(context, AdminReceiver.class);
    }

    boolean isOwner() {
        return manager.isDeviceOwnerApp(context.getPackageName());
    }

    private void requireOwner() {
        if (!isOwner()) throw new IllegalStateException("Tablet chưa đặt agent làm Device Owner nên không làm được.");
    }

    /** Không cho gỡ, buộc dừng hay vào chế độ an toàn. */
    void protect() {
        if (!isOwner()) return;
        manager.setUninstallBlocked(admin, context.getPackageName(), true);
        manager.addUserRestriction(admin, UserManager.DISALLOW_SAFE_BOOT);
        manager.addUserRestriction(admin, UserManager.DISALLOW_FACTORY_RESET);
        if (Build.VERSION.SDK_INT >= 30)
            manager.setUserControlDisabledPackages(admin, Arrays.asList(context.getPackageName()));
    }

    private static final String[] LOCATION = {Manifest.permission.ACCESS_FINE_LOCATION,
            Manifest.permission.ACCESS_COARSE_LOCATION, Manifest.permission.ACCESS_BACKGROUND_LOCATION};

    /** Máy của đơn vị: Device Owner tự cấp quyền vị trí và bật Vị trí; người dùng không tắt được. */
    void allowLocation() {
        if (!isOwner()) return;
        for (String permission : LOCATION)
            manager.setPermissionGrantState(admin, context.getPackageName(), permission,
                    DevicePolicyManager.PERMISSION_GRANT_STATE_GRANTED);
        // Android 10 không bật hộ được, nên cũng không khóa mục Vị trí để còn bật tay.
        if (Build.VERSION.SDK_INT >= 30) {
            manager.setLocationEnabled(admin, true);
            manager.addUserRestriction(admin, UserManager.DISALLOW_CONFIG_LOCATION);
        }
    }

    /** Đang khóa thì luôn cấm cài file APK; lượt được duyệt chỉ mở kho ứng dụng. */
    void gateInstalls(boolean locked, boolean approved) {
        set(UserManager.DISALLOW_INSTALL_APPS, locked && !approved);
        set(UserManager.DISALLOW_INSTALL_UNKNOWN_SOURCES, locked);
        manager.setShortSupportMessage(admin, locked ? "Muốn cài ứng dụng, mở LanAdmin Agent và bấm Xin cài ứng dụng." : null);
    }

    void lock() {
        requireOwner();
        manager.lockNow();
    }

    void reboot() {
        requireOwner();
        manager.reboot(admin);
    }

    private static final String[] USB = {UserManager.DISALLOW_USB_FILE_TRANSFER, UserManager.DISALLOW_MOUNT_PHYSICAL_MEDIA};

    String restrictions() {
        requireOwner();
        Bundle set = manager.getUserRestrictions(admin);
        return "{\"Usb\":" + set.getBoolean(USB[0]) + ",\"Cd\":false,\"Print\":"
                + set.getBoolean(UserManager.DISALLOW_PRINTING) + ",\"Internet\":false}";
    }

    void restrict(String json) throws JSONException {
        requireOwner();
        JSONObject wanted = new JSONObject(json);
        if (wanted.optBoolean("Cd")) throw new IllegalStateException("Tablet không có ổ CD/DVD.");
        if (wanted.optBoolean("Internet")) throw new IllegalStateException("Tablet chưa hỗ trợ chặn Internet, hãy dùng Chặn app/web.");
        for (String key : USB) set(key, wanted.optBoolean("Usb"));
        set(UserManager.DISALLOW_PRINTING, wanted.optBoolean("Print"));
    }

    private void set(String restriction, boolean on) {
        if (on) manager.addUserRestriction(admin, restriction);
        else manager.clearUserRestriction(admin, restriction);
    }

    void mute(boolean on) {
        requireOwner();
        manager.setMasterVolumeMuted(admin, on);
    }

    /** Cho phép màn hình che dùng chế độ ghim, để không thoát ra được. */
    void allowLockTask(boolean on) {
        requireOwner();
        manager.setLockTaskPackages(admin, on ? new String[] {context.getPackageName()} : new String[0]);
    }

    /** Đưa máy về đúng danh sách: ẩn khóa ứng dụng thừa, mở lại ứng dụng đã bỏ chặn. */
    void apply(BlockList blocks) {
        requireOwner();
        Set<String> wanted = new HashSet<>();
        for (String app : blocks.apps) {
            // Tên .exe là của máy Windows.
            if (!app.toLowerCase(java.util.Locale.ROOT).endsWith(".exe") && !app.equals(context.getPackageName())) wanted.add(app);
        }
        // Chính sách chặn web chỉ Chrome thực hiện, nên khóa các trình duyệt khác để không đi vòng được.
        if (!blocks.sites.isEmpty()) wanted.addAll(otherBrowsers());

        List<String> suspend = new ArrayList<>();
        List<String> release = new ArrayList<>();
        for (android.content.pm.PackageInfo info : context.getPackageManager().getInstalledPackages(0)) {
            (wanted.contains(info.packageName) ? suspend : release).add(info.packageName);
        }
        manager.setPackagesSuspended(admin, release.toArray(new String[0]), false);
        manager.setPackagesSuspended(admin, suspend.toArray(new String[0]), true);

        Bundle chrome = manager.getApplicationRestrictions(admin, CHROME);
        if (blocks.sites.isEmpty()) chrome.remove("URLBlocklist");
        else chrome.putString("URLBlocklist", new JSONArray(blocks.sites).toString());
        manager.setApplicationRestrictions(admin, CHROME, chrome);
    }

    private Set<String> otherBrowsers() {
        Intent web = new Intent(Intent.ACTION_VIEW, Uri.parse("http://example.com"))
                .addCategory(Intent.CATEGORY_BROWSABLE);
        Set<String> found = new HashSet<>();
        for (ResolveInfo info : context.getPackageManager().queryIntentActivities(web, PackageManager.MATCH_ALL))
            found.add(info.activityInfo.packageName);
        found.remove(CHROME);
        return found;
    }

    /** Bỏ mọi chặn và trả lại quyền Device Owner. */
    @SuppressWarnings("deprecation")
    void release() {
        if (!isOwner()) return;
        apply(BlockList.empty());
        gateInstalls(false, false);
        manager.clearUserRestriction(admin, UserManager.DISALLOW_CONFIG_LOCATION);
        for (String permission : LOCATION)
            manager.setPermissionGrantState(admin, context.getPackageName(), permission,
                    DevicePolicyManager.PERMISSION_GRANT_STATE_DEFAULT);
        for (String key : USB) set(key, false);
        set(UserManager.DISALLOW_PRINTING, false);
        mute(false);
        allowLockTask(false);
        manager.setUninstallBlocked(admin, context.getPackageName(), false);
        manager.clearUserRestriction(admin, UserManager.DISALLOW_SAFE_BOOT);
        manager.clearUserRestriction(admin, UserManager.DISALLOW_FACTORY_RESET);
        if (Build.VERSION.SDK_INT >= 30) manager.setUserControlDisabledPackages(admin, new ArrayList<>());
        manager.clearDeviceOwnerApp(context.getPackageName());
    }
}
