package com.lanadmin.protocol;

import java.io.IOException;
import java.net.InetAddress;
import java.net.ServerSocket;
import java.net.Socket;
import java.nio.charset.StandardCharsets;
import java.security.GeneralSecurityException;
import java.security.MessageDigest;
import java.util.Arrays;
import java.util.Map;
import java.util.concurrent.ConcurrentHashMap;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;
import java.util.concurrent.Semaphore;
import javax.net.ssl.SSLContext;
import javax.net.ssl.SSLSocket;

/** Bản Java của AgentServer.cs, cùng giao thức và cùng giới hạn. */
public final class AgentServer implements AutoCloseable {
    public static final int MAX_IMAGE_WIDTH = 1600;
    private static final int MAX_FAILURES = 5;
    private static final long LOCKOUT_MS = 5 * 60_000;
    private static final int HANDSHAKE_MS = 15_000;

    private static final class Failure {
        int count;
        long last;
    }

    private final Credential credential;
    private final Actions actions;
    private final SSLContext tls;
    private final byte[] certHash;
    private final ServerSocket listener;
    private final ExecutorService threads = Executors.newCachedThreadPool();
    private final Semaphore slots = new Semaphore(16);
    private final Map<InetAddress, Failure> failures = new ConcurrentHashMap<>();
    private final Map<Socket, Boolean> clients = new ConcurrentHashMap<>();

    /** @param certificate chứng chỉ (DER) mà {@code tls} trình ra, để gắn vào chữ ký. */
    public AgentServer(Credential credential, Actions actions, SSLContext tls, byte[] certificate, int port)
            throws IOException, GeneralSecurityException {
        this.credential = credential;
        this.actions = actions;
        this.tls = tls;
        this.certHash = MessageDigest.getInstance("SHA-256").digest(certificate);
        this.listener = new ServerSocket(port);
        threads.execute(this::acceptLoop);
    }

    public int port() {
        return listener.getLocalPort();
    }

    private void acceptLoop() {
        while (!listener.isClosed()) {
            try {
                Socket socket = listener.accept();
                if (slots.tryAcquire()) threads.execute(() -> handle(socket));
                else socket.close();
            } catch (IOException e) {
                // Đang đóng, hoặc lỗi một kết nối.
            }
        }
    }

    private void handle(Socket plain) {
        String session = null;
        clients.put(plain, true);
        try (Socket owner = plain) {
            InetAddress remote = plain.getInetAddress();
            if (lockedOut(remote)) return;
            plain.setSoTimeout(HANDSHAKE_MS);
            try (SSLSocket socket = (SSLSocket) tls.getSocketFactory()
                    .createSocket(plain, remote.getHostAddress(), plain.getPort(), true)) {
                socket.setUseClientMode(false);
                socket.startHandshake();
                if (!authenticate(socket, remote)) return;
                plain.setSoTimeout(0);
                session = remote.getHostAddress();
                actions.sessionChanged(session, true);
                byte[] lastScreen = null; // Băm ảnh đã gửi: màn hình không đổi thì không gửi lại.
                while (!listener.isClosed()) {
                    Packet request = Packet.read(socket.getInputStream(), Packet.MAX_FRAME);
                    Packet reply = execute(request);
                    if (request.command == Command.SCREENSHOT) {
                        byte[] hash = reply.command == Command.OK && reply.data != null
                                ? MessageDigest.getInstance("SHA-256").digest(reply.data) : null;
                        if (hash != null && MessageDigest.isEqual(hash, lastScreen)) reply = new Packet(Command.OK, null, null);
                        lastScreen = hash;
                    }
                    Packet.write(socket.getOutputStream(), reply);
                }
            }
        } catch (IOException | GeneralSecurityException e) {
            // Mất kết nối hoặc dữ liệu sai: đóng phiên.
        } finally {
            clients.remove(plain);
            if (session != null) actions.sessionChanged(session, false);
            slots.release();
        }
    }

    private boolean authenticate(SSLSocket socket, InetAddress remote) throws IOException, GeneralSecurityException {
        byte[] agentNonce = Credential.random();
        byte[] hello = Arrays.copyOf(credential.salt, 64);
        System.arraycopy(agentNonce, 0, hello, 32, 32);
        Packet.write(socket.getOutputStream(), new Packet(Command.HELLO, null, hello));

        Packet reply = Packet.read(socket.getInputStream(), Packet.MAX_HANDSHAKE_FRAME);
        if (reply.command == Command.AUTH && reply.data != null && reply.data.length == 64) {
            byte[] adminNonce = Arrays.copyOf(reply.data, 32);
            byte[] expected = credential.proof("admin", agentNonce, adminNonce, certHash);
            if (MessageDigest.isEqual(expected, Arrays.copyOfRange(reply.data, 32, 64))) {
                failures.remove(remote);
                Packet.write(socket.getOutputStream(),
                        new Packet(Command.OK, null, credential.proof("agent", agentNonce, adminNonce, certHash)));
                return true;
            }
        }

        Failure failure = failures.computeIfAbsent(remote, k -> new Failure());
        synchronized (failure) {
            failure.count++;
            failure.last = System.currentTimeMillis();
        }
        Packet.write(socket.getOutputStream(), new Packet(Command.ERROR, "Sai mật khẩu.", null));
        return false;
    }

    private boolean lockedOut(InetAddress address) {
        Failure failure = failures.get(address);
        if (failure == null) return false;
        if (System.currentTimeMillis() - failure.last > LOCKOUT_MS) {
            failures.remove(address);
            return false;
        }
        return failure.count >= MAX_FAILURES;
    }

    private Packet execute(Packet request) {
        try {
            byte[] data = null;
            switch (request.command) {
                case SCREENSHOT:
                    data = actions.captureScreen(width(request.text));
                    break;
                case LOCK:
                    actions.lock();
                    break;
                case MESSAGE:
                    String text = request.text == null ? "" : request.text.trim();
                    if (text.isEmpty() || text.length() > 1000) return error("Tin nhắn phải từ 1 đến 1000 ký tự.");
                    actions.showMessage(text);
                    break;
                case RESTART:
                    actions.restart(delay(request.text));
                    break;
                case CANCEL_SHUTDOWN:
                    actions.cancelRestart();
                    break;
                case SHUTDOWN:
                    return error("Android không cho tắt máy từ xa. Hãy dùng Khóa máy.");
                case SET_BLOCKS:
                    actions.setBlocks(BlockList.parse(request.text == null ? "" : request.text));
                    break;
                case GET_BLOCKS:
                    data = actions.getBlocks().toJson().getBytes(StandardCharsets.UTF_8);
                    break;
                case GET_RESTRICTIONS:
                    data = actions.getRestrictions().getBytes(StandardCharsets.UTF_8);
                    break;
                case SET_RESTRICTIONS:
                    if (request.text == null) return error("Thiếu danh sách hạn chế.");
                    actions.setRestrictions(request.text);
                    break;
                case SET_MUTE:
                    actions.setMute("1".equals(request.text));
                    break;
                case SET_BLANK:
                    actions.setBlank("1".equals(request.text));
                    break;
                case GET_ACTIVITY:
                    if (request.text == null || !request.text.matches("\\d{4}-\\d{2}-\\d{2}")) return error("Ngày không hợp lệ.");
                    data = actions.getActivity(request.text).getBytes(StandardCharsets.UTF_8);
                    break;
                case GET_LOCATIONS:
                    data = actions.getLocations().getBytes(StandardCharsets.UTF_8);
                    break;
                case GET_INSTALLS:
                    data = actions.getInstalls().getBytes(StandardCharsets.UTF_8);
                    break;
                case SET_INSTALL_LOCK:
                    actions.setInstallLock("1".equals(request.text));
                    break;
                case DECIDE_INSTALL:
                    if (request.text == null || !request.text.matches("[^|]+\\|[01]")) return error("Trả lời không hợp lệ.");
                    actions.decideInstall(request.text.substring(0, request.text.length() - 2), request.text.endsWith("1"));
                    break;
                case GET_INFO:
                    data = actions.getInfo().getBytes(StandardCharsets.UTF_8);
                    break;
                default:
                    return error("Máy tính bảng không hỗ trợ lệnh này.");
            }
            return new Packet(Command.OK, null, data);
        } catch (Exception e) {
            return error(e.getMessage() == null ? e.toString() : e.getMessage());
        }
    }

    private static int width(String text) {
        try {
            return Math.max(160, Math.min(MAX_IMAGE_WIDTH, Integer.parseInt(text)));
        } catch (NumberFormatException e) {
            return MAX_IMAGE_WIDTH;
        }
    }

    private static int delay(String text) {
        try {
            return Math.max(0, Math.min(600, Integer.parseInt(text)));
        } catch (NumberFormatException e) {
            return 30;
        }
    }

    private static Packet error(String message) {
        return new Packet(Command.ERROR, message, null);
    }

    @Override
    public void close() {
        try {
            listener.close();
        } catch (IOException ignored) {
        }
        for (Socket socket : clients.keySet()) {
            try {
                socket.close();
            } catch (IOException ignored) {
            }
        }
        threads.shutdown();
    }
}
