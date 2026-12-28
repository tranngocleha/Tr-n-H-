package com.lanadmin.protocol;

/** Thao tác trên máy tính bảng. Lỗi được báo về bảng điều khiển bằng nội dung của ngoại lệ. */
public interface Actions {
    byte[] captureScreen(int maxWidth) throws Exception;
    void lock() throws Exception;
    void showMessage(String text) throws Exception;
    void restart(int delaySeconds) throws Exception;
    void cancelRestart() throws Exception;
    BlockList getBlocks() throws Exception;
    void setBlocks(BlockList blocks) throws Exception;
    String getInfo() throws Exception;
    /* JSON cùng dạng với bản Windows: Restrictions và ActivityEntry[]. */
    default String getRestrictions() throws Exception {
        throw new UnsupportedOperationException("Máy tính bảng không hỗ trợ lệnh này.");
    }

    default void setRestrictions(String json) throws Exception {
        throw new UnsupportedOperationException("Máy tính bảng không hỗ trợ lệnh này.");
    }

    default void setMute(boolean on) throws Exception {
        throw new UnsupportedOperationException("Máy tính bảng không hỗ trợ lệnh này.");
    }

    default void setBlank(boolean on) throws Exception {
        throw new UnsupportedOperationException("Máy tính bảng không hỗ trợ lệnh này.");
    }

    /** @param day dạng yyyy-MM-dd. */
    default String getActivity(String day) throws Exception {
        throw new UnsupportedOperationException("Máy tính bảng không hỗ trợ lệnh này.");
    }

    /** JSON cùng dạng LocationFix[] của .NET. */
    default String getLocations() throws Exception {
        throw new UnsupportedOperationException("Máy tính bảng không hỗ trợ lệnh này.");
    }

    /** JSON cùng dạng InstallState của .NET. */
    default String getInstalls() throws Exception {
        throw new UnsupportedOperationException("Máy tính bảng không hỗ trợ lệnh này.");
    }

    default void setInstallLock(boolean on) throws Exception {
        throw new UnsupportedOperationException("Máy tính bảng không hỗ trợ lệnh này.");
    }

    default void decideInstall(String id, boolean approve) throws Exception {
        throw new UnsupportedOperationException("Máy tính bảng không hỗ trợ lệnh này.");
    }

    void sessionChanged(String adminAddress, boolean connected);
}
