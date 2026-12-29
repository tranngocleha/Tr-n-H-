package com.lanadmin.protocol;

import java.text.SimpleDateFormat;
import java.util.Date;
import java.util.Locale;
import org.json.JSONException;
import org.json.JSONObject;

/**
 * Trạng thái khóa cài ứng dụng và yêu cầu đang chờ duyệt. Lưu được thành JSON.
 * Thời hạn mở khóa tính bằng đồng hồ từ lúc bật máy (không đổi được trong Cài đặt) và không lưu,
 * nên khởi động lại là khóa lại.
 */
public final class InstallGate {
    public static final long WINDOW_MS = 10 * 60_000;
    public static final int MAX_TEXT = 200;

    private boolean locked = true; // Mặc định khóa; chỉ bảng điều khiển mở được.
    private String installed;
    private JSONObject request;
    private long openUntil;

    public InstallGate(String saved) {
        try {
            JSONObject json = new JSONObject(saved);
            // Chỉ lần mở khóa của quản trị viên mới được giữ; trạng thái bản cũ lưu cũng thành khóa.
            locked = !json.optBoolean("Unlocked");
            installed = json.isNull("Installed") ? null : json.optString("Installed", null);
            request = json.optJSONObject("Request");
        } catch (JSONException e) {
            // Chưa lưu lần nào.
        }
    }

    public synchronized boolean locked() {
        return locked;
    }

    public synchronized void setLocked(boolean on) {
        locked = on;
        openUntil = 0;
    }

    /** Đang trong thời gian được duyệt. */
    public synchronized boolean open(long uptime) {
        return uptime < openUntil;
    }

    public synchronized String status() {
        return request == null ? "" : request.optString("Status");
    }

    public synchronized String text() {
        return request == null ? "" : request.optString("Text");
    }

    public synchronized boolean pending() {
        return locked && status().equals("pending");
    }

    /** Người dùng tablet xin cài; yêu cầu mới thay yêu cầu cũ. */
    public synchronized void ask(String text, long now) {
        String trimmed = text == null ? "" : text.trim();
        if (!locked) throw new IllegalStateException("Máy đang không khóa cài đặt, có thể cài luôn.");
        if (trimmed.isEmpty() || trimmed.length() > MAX_TEXT)
            throw new IllegalArgumentException("Nhập tên ứng dụng (tối đa " + MAX_TEXT + " ký tự).");
        openUntil = 0;
        try {
            request = new JSONObject().put("Id", Long.toString(now)).put("Text", trimmed)
                    .put("Time", new SimpleDateFormat("yyyy-MM-dd'T'HH:mm:ss", Locale.ROOT).format(new Date(now)))
                    .put("Status", "pending");
        } catch (JSONException e) {
            throw new IllegalStateException(e);
        }
    }

    /** Quản trị viên trả lời đúng yêu cầu có mã {@code id}, để không duyệt nhầm yêu cầu vừa đổi. */
    public synchronized void decide(String id, boolean approve, long uptime) {
        if (request == null || !request.optString("Id").equals(id) || !status().equals("pending"))
            throw new IllegalStateException("Yêu cầu này không còn chờ duyệt, hãy làm mới danh sách.");
        setStatus(approve ? "approved" : "denied");
        openUntil = approve ? uptime + WINDOW_MS : 0;
        if (approve) installed = null;
    }

    /** Có ứng dụng mới được cài: hết lượt duyệt. */
    public synchronized void installed(String name) {
        if (!locked) return;
        installed = name;
        if (status().equals("approved")) setStatus("installed");
        openUntil = 0;
    }

    /** Hết giờ, hoặc máy khởi động lại khi đang được duyệt. */
    public synchronized void expire(long uptime) {
        if (status().equals("approved") && !open(uptime)) setStatus("expired");
    }

    private void setStatus(String status) {
        try {
            request.put("Status", status);
        } catch (JSONException e) {
            throw new IllegalStateException(e);
        }
    }

    /** Cùng dạng với InstallState của .NET. */
    public synchronized String toJson() {
        try {
            return new JSONObject().put("Locked", locked).put("Unlocked", !locked)
                    .put("Installed", installed == null ? JSONObject.NULL : installed)
                    .put("Request", request == null ? JSONObject.NULL : request)
                    .toString();
        } catch (JSONException e) {
            throw new IllegalStateException(e);
        }
    }
}
