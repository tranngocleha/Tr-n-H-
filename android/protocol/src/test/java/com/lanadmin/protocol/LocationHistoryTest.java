package com.lanadmin.protocol;

import static org.junit.Assert.assertEquals;

import org.json.JSONArray;
import org.junit.Test;

public class LocationHistoryTest {
    @Test
    public void oldEntriesAreDropped() throws Exception {
        String history = LocationHistory.add("hỏng", 0, "2026-01-01T08:00:00", 10, 106, 20);
        history = LocationHistory.add(history, 1000, "2026-01-01T08:00:01", 10.5, 106.5, 30);
        assertEquals(2, new JSONArray(history).length());
        history = LocationHistory.add(history, LocationHistory.KEEP_MS + 500, "2026-01-08T08:00:00", 11, 107, 40);
        JSONArray list = new JSONArray(history);
        assertEquals(2, list.length());
        assertEquals(40, list.getJSONObject(1).getInt("AccuracyMeters"));
    }
}
