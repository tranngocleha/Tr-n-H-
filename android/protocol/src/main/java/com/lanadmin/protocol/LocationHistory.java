package com.lanadmin.protocol;

import org.json.JSONArray;
import org.json.JSONException;
import org.json.JSONObject;

/** Lịch sử vị trí dạng JSON (cùng tên trường với LocationFix của .NET), giữ 7 ngày. */
public final class LocationHistory {
    public static final int MAX_ENTRIES = 1500;
    public static final long KEEP_MS = 7L * 24 * 3600_000;

    private LocationHistory() {}

    /** Thêm một vị trí và bỏ mục quá cũ. {@code Stamp} là mốc thời gian để dọn. */
    public static String add(String history, long stamp, String time, double latitude, double longitude, int accuracy)
            throws JSONException {
        JSONArray old;
        try {
            old = new JSONArray(history);
        } catch (JSONException e) {
            old = new JSONArray(); // File hỏng thì ghi lại từ đầu.
        }
        JSONArray kept = new JSONArray();
        for (int i = Math.max(0, old.length() - MAX_ENTRIES + 1); i < old.length(); i++) {
            JSONObject entry = old.getJSONObject(i);
            if (stamp - entry.optLong("Stamp") <= KEEP_MS) kept.put(entry);
        }
        kept.put(new JSONObject().put("Stamp", stamp).put("Time", time).put("Latitude", latitude)
                .put("Longitude", longitude).put("AccuracyMeters", accuracy));
        return kept.toString();
    }
}
