package com.lanadmin.protocol;

import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;

/** Cộng thời gian mỗi ứng dụng ở phía trước trong một khoảng, từ các sự kiện theo thứ tự thời gian. */
public final class ForegroundTime {
    public static final class Entry {
        public final String app;
        public long millis;
        public long first;
        public long last;

        private Entry(String app, long first) {
            this.app = app;
            this.first = first;
        }
    }

    private final long from;
    private final long to;
    private final Map<String, Entry> entries = new LinkedHashMap<>();
    private String current;
    private long since;

    public ForegroundTime(long from, long to) {
        this.from = from;
        this.to = to;
    }

    public void resumed(String app, long time) {
        close(time);
        current = app;
        since = time;
    }

    public void paused(String app, long time) {
        if (app.equals(current)) close(time);
    }

    public void screenOff(long time) {
        close(time);
    }

    /** @param now thời điểm kết thúc cho ứng dụng còn đang mở. */
    public List<Entry> finish(long now) {
        close(now);
        return new ArrayList<>(entries.values());
    }

    private void close(long time) {
        if (current != null) {
            long start = Math.max(since, from);
            long end = Math.min(time, to);
            if (end > start) {
                Entry entry = entries.computeIfAbsent(current, app -> new Entry(app, start));
                entry.millis += end - start;
                entry.last = end;
            }
        }
        current = null;
    }
}
