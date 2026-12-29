package com.lanadmin.protocol;

import static org.junit.Assert.assertEquals;
import static org.junit.Assert.assertFalse;
import static org.junit.Assert.assertThrows;
import static org.junit.Assert.assertTrue;

import org.json.JSONObject;
import org.junit.Test;

public class InstallGateTest {
    @Test
    public void onlyAnApprovedRequestOpensTheGateForOneApp() throws Exception {
        InstallGate gate = new InstallGate("");
        assertTrue(gate.locked());
        gate.setLocked(false);
        assertThrows(IllegalStateException.class, () -> gate.ask("Zalo", 1));
        assertFalse(new InstallGate(gate.toJson()).locked());
        assertTrue(new InstallGate("{\"Locked\":false}").locked()); // Trạng thái do bản cũ lưu.
        gate.setLocked(true);
        gate.ask("Zalo", 1000);
        assertTrue(gate.pending());
        assertFalse(gate.open(0));
        assertThrows(IllegalStateException.class, () -> gate.decide("khác", true, 0));

        gate.decide("1000", true, 500);
        assertTrue(gate.open(500));
        assertThrows(IllegalStateException.class, () -> gate.decide("1000", true, 600)); // Không gia hạn được.
        gate.installed("Zalo");
        assertFalse(gate.open(600));
        assertEquals("installed", gate.status());

        InstallGate saved = new InstallGate(gate.toJson());
        assertTrue(saved.locked());
        assertEquals("Zalo", new JSONObject(saved.toJson()).getString("Installed"));
    }

    @Test
    public void approvalEndsAfterTheWindowOrAReboot() {
        InstallGate gate = new InstallGate("");
        gate.setLocked(true);
        gate.ask("Game", 7);
        gate.decide("7", true, 0);
        assertTrue(gate.open(InstallGate.WINDOW_MS - 1));
        assertFalse(gate.open(InstallGate.WINDOW_MS));

        InstallGate rebooted = new InstallGate(gate.toJson());
        assertFalse(rebooted.open(0));
        rebooted.expire(0);
        assertEquals("expired", rebooted.status());
    }
}
