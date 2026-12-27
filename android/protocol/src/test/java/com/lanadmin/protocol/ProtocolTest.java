package com.lanadmin.protocol;

import static org.junit.Assert.*;

import java.io.ByteArrayInputStream;
import java.io.ByteArrayOutputStream;
import java.io.IOException;
import java.util.Arrays;
import org.junit.Test;

public class ProtocolTest {
    @Test
    public void packetRoundTrip() throws Exception {
        ByteArrayOutputStream out = new ByteArrayOutputStream();
        Packet.write(out, new Packet(Command.SET_BLOCKS, "xin chào", new byte[] {1, 2}));
        Packet packet = Packet.read(new ByteArrayInputStream(out.toByteArray()), Packet.MAX_FRAME);
        assertEquals(Command.SET_BLOCKS, packet.command);
        assertEquals("xin chào", packet.text);
        assertArrayEquals(new byte[] {1, 2}, packet.data);
    }

    @Test(expected = IOException.class)
    public void oversizedFrameIsRefused() throws Exception {
        Packet.read(new ByteArrayInputStream(new byte[] {0x7f, -1, -1, -1}), Packet.MAX_FRAME);
    }

    @Test
    public void blockListIsNormalized() {
        BlockList list = BlockList.parse("{\"Sites\":[\"https://www.A.com/x\",\"a.com\",\"báo.vn\"],\"Apps\":[\"com.zing.zalo\"]}");
        assertEquals(Arrays.asList("a.com", "xn--bo-mia.vn"), list.sites);
        assertEquals(Arrays.asList("com.zing.zalo"), list.apps);
    }

    @Test(expected = IllegalArgumentException.class)
    public void badSiteIsRefused() {
        BlockList.parse("{\"Sites\":[\"127.0.0.1\"],\"Apps\":[]}");
    }

    @Test
    public void passwordIsVerified() throws Exception {
        Credential credential = Credential.create("mật-khẩu-thử-nghiệm");
        assertTrue(credential.verify("mật-khẩu-thử-nghiệm"));
        assertFalse(credential.verify("sai-mat-khau-123"));
    }
}
