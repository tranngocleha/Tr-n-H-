package com.lanadmin.protocol;

import java.nio.charset.StandardCharsets;
import java.security.GeneralSecurityException;
import java.security.MessageDigest;
import java.security.SecureRandom;
import javax.crypto.Mac;
import javax.crypto.SecretKeyFactory;
import javax.crypto.spec.PBEKeySpec;
import javax.crypto.spec.SecretKeySpec;

/** Giống Auth.cs: PBKDF2-SHA256 và chữ ký HMAC gắn với vân tay chứng chỉ TLS. */
public final class Credential {
    public static final int MIN_PASSWORD_LENGTH = 10;
    private static final int ITERATIONS = 600_000;

    public final byte[] salt;
    public final byte[] key;

    public Credential(byte[] salt, byte[] key) {
        this.salt = salt;
        this.key = key;
    }

    public static Credential create(String password) throws GeneralSecurityException {
        if (password.length() < MIN_PASSWORD_LENGTH)
            throw new IllegalArgumentException("Mật khẩu cần ít nhất " + MIN_PASSWORD_LENGTH + " ký tự.");
        byte[] salt = random();
        return new Credential(salt, derive(password, salt));
    }

    public boolean verify(String password) throws GeneralSecurityException {
        return MessageDigest.isEqual(key, derive(password, salt));
    }

    static byte[] random() {
        byte[] bytes = new byte[32];
        new SecureRandom().nextBytes(bytes);
        return bytes;
    }

    private static byte[] derive(String password, byte[] salt) throws GeneralSecurityException {
        PBEKeySpec spec = new PBEKeySpec(password.toCharArray(), salt, ITERATIONS, 256);
        return SecretKeyFactory.getInstance("PBKDF2WithHmacSHA256").generateSecret(spec).getEncoded();
    }

    byte[] proof(String role, byte[] agentNonce, byte[] adminNonce, byte[] certHash) throws GeneralSecurityException {
        Mac mac = Mac.getInstance("HmacSHA256");
        mac.init(new SecretKeySpec(key, "HmacSHA256"));
        mac.update(role.getBytes(StandardCharsets.US_ASCII));
        mac.update(agentNonce);
        mac.update(adminNonce);
        return mac.doFinal(certHash);
    }
}
