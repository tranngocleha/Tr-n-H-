package com.lanadmin.agent;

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

    void lock() {
        requireOwner();
        manager.lockNow();
    }

    void reboot() {
        requireOwner();
        manager.reboot(admin);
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
        manager.setUninstallBlocked(admin, context.getPackageName(), false);
        manager.clearUserRestriction(admin, UserManager.DISALLOW_SAFE_BOOT);
        manager.clearUserRestriction(admin, UserManager.DISALLOW_FACTORY_RESET);
        if (Build.VERSION.SDK_INT >= 30) manager.setUserControlDisabledPackages(admin, new ArrayList<>());
        manager.clearDeviceOwnerApp(context.getPackageName());
    }
}
