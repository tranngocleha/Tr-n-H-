package com.lanadmin.protocol;

import java.io.DataInputStream;
import java.io.IOException;
import java.io.InputStream;
import java.io.OutputStream;
import java.nio.ByteBuffer;
import java.nio.charset.StandardCharsets;
import java.util.Base64;
import org.json.JSONException;
import org.json.JSONObject;

/** Khung: 4 byte độ dài (big-endian) + JSON. */
public final class Packet {
    public static final int MAX_FRAME = 16 * 1024 * 1024;
    public static final int MAX_HANDSHAKE_FRAME = 4096;

    public final Command command;
    public final String text;
    public final byte[] data;

    public Packet(Command command, String text, byte[] data) {
        this.command = command;
        this.text = text;
        this.data = data;
    }

    public static void write(OutputStream out, Packet packet) throws IOException {
        byte[] body;
        try {
            JSONObject json = new JSONObject().put("Command", packet.command.ordinal());
            if (packet.text != null) json.put("Text", packet.text);
            if (packet.data != null) json.put("Data", Base64.getEncoder().encodeToString(packet.data));
            body = json.toString().getBytes(StandardCharsets.UTF_8);
        } catch (JSONException e) {
            throw new IOException(e);
        }
        if (body.length > MAX_FRAME) throw new IOException("Gói tin quá lớn.");
        out.write(ByteBuffer.allocate(4 + body.length).putInt(body.length).put(body).array());
        out.flush();
    }

    public static Packet read(InputStream in, int maxFrame) throws IOException {
        DataInputStream data = new DataInputStream(in);
        int length = data.readInt();
        if (length <= 0 || length > maxFrame) throw new IOException("Độ dài gói tin không hợp lệ.");
        byte[] body = new byte[length];
        data.readFully(body);
        try {
            JSONObject json = new JSONObject(new String(body, StandardCharsets.UTF_8));
            int command = json.getInt("Command");
            if (command < 0 || command >= Command.values().length) throw new IOException("Lệnh không hợp lệ.");
            String text = json.isNull("Text") ? null : json.getString("Text");
            byte[] bytes = json.isNull("Data") ? null : Base64.getDecoder().decode(json.getString("Data"));
            return new Packet(Command.values()[command], text, bytes);
        } catch (JSONException | IllegalArgumentException e) {
            throw new IOException("Dữ liệu sai.", e);
        }
    }
}
