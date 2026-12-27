package com.lanadmin.protocol;

import java.net.IDN;
import java.net.URI;
import java.net.URISyntaxException;
import java.util.ArrayList;
import java.util.LinkedHashSet;
import java.util.List;
import java.util.regex.Pattern;
import org.json.JSONArray;
import org.json.JSONException;
import org.json.JSONObject;

/** Danh sách chặn do bảng điều khiển gửi xuống (đã chuẩn hóa ở đó, kiểm lại ở đây). */
public final class BlockList {
    private static final int MAX_ENTRIES = 500;
    private static final Pattern HOST = Pattern.compile("([a-z0-9_-]{1,63}\\.)+[a-z0-9-]{2,63}");

    public final List<String> sites;
    public final List<String> apps;

    private BlockList(List<String> sites, List<String> apps) {
        this.sites = sites;
        this.apps = apps;
    }

    public static BlockList empty() {
        return new BlockList(new ArrayList<>(), new ArrayList<>());
    }

    public static BlockList parse(String text) {
        try {
            JSONObject json = new JSONObject(text);
            LinkedHashSet<String> sites = new LinkedHashSet<>();
            LinkedHashSet<String> apps = new LinkedHashSet<>();
            JSONArray array = json.getJSONArray("Sites");
            for (int i = 0; i < array.length(); i++) sites.add(site(array.getString(i)));
            array = json.getJSONArray("Apps");
            for (int i = 0; i < array.length(); i++) apps.add(array.getString(i).trim());
            if (sites.size() > MAX_ENTRIES || apps.size() > MAX_ENTRIES)
                throw new IllegalArgumentException("Danh sách chặn quá dài.");
            return new BlockList(new ArrayList<>(sites), new ArrayList<>(apps));
        } catch (JSONException e) {
            throw new IllegalArgumentException("Thiếu danh sách chặn.", e);
        }
    }

    private static String site(String input) {
        try {
            String text = input.trim();
            if (!text.contains("://")) text = "http://" + text;
            // URI của Java không nhận tên miền có dấu, nên đổi sang punycode trước.
            int start = text.indexOf("://") + 3;
            int end = start;
            while (end < text.length() && "/:?#".indexOf(text.charAt(end)) < 0) end++;
            String host = new URI("http://" + IDN.toASCII(text.substring(start, end)).toLowerCase()).getHost();
            if (host != null && host.startsWith("www.")) host = host.substring(4);
            if (host != null && HOST.matcher(host).matches() && !host.matches("[0-9.]+")) return host;
        } catch (URISyntaxException | IllegalArgumentException ignored) {
        }
        throw new IllegalArgumentException("Website không hợp lệ: " + input);
    }

    public String toJson() {
        try {
            return new JSONObject().put("Sites", new JSONArray(sites)).put("Apps", new JSONArray(apps)).toString();
        } catch (JSONException e) {
            throw new IllegalStateException(e);
        }
    }
}
