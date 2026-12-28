package com.lanadmin.protocol;

import static org.junit.Assert.assertEquals;

import java.util.List;
import org.junit.Test;

public class ForegroundTimeTest {
    @Test
    public void timeIsClippedToTheDayAndStopsWhenTheScreenIsOff() {
        ForegroundTime time = new ForegroundTime(1000, 100_000);
        time.resumed("a", 0);       // Mở từ hôm trước.
        time.paused("a", 5000);     // 4000 trong ngày.
        time.resumed("b", 6000);
        time.screenOff(8000);       // b: 2000.
        time.paused("b", 50_000);   // Không tính thêm.
        time.resumed("a", 90_000);
        List<ForegroundTime.Entry> entries = time.finish(200_000); // a: thêm 10000, cắt ở cuối ngày.

        assertEquals(2, entries.size());
        assertEquals(14_000, entries.get(0).millis);
        assertEquals(1000, entries.get(0).first);
        assertEquals(100_000, entries.get(0).last);
        assertEquals(2000, entries.get(1).millis);
    }
}
