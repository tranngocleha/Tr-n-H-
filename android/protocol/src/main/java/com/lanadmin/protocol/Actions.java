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
    void sessionChanged(String adminAddress, boolean connected);
}
