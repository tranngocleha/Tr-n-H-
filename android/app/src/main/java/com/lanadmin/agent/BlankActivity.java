package com.lanadmin.agent;

import android.app.Activity;
import android.graphics.Color;
import android.os.Bundle;
import android.view.Gravity;
import android.view.WindowManager;
import android.widget.TextView;

/** Che đen màn hình và ghim lại cho tới khi quản trị viên bỏ che. */
public final class BlankActivity extends Activity {
    static boolean wanted; // Tiến trình khởi động lại thì là false, màn hình che tự đóng.
    private static BlankActivity current;

    static boolean isShowing() {
        return current != null;
    }

    static void close() {
        if (current == null) return;
        current.stopLockTask();
        current.finish();
        current = null;
    }

    @Override
    protected void onCreate(Bundle state) {
        super.onCreate(state);
        current = this;
        setShowWhenLocked(true);
        setTurnScreenOn(true);
        getWindow().addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON);
        TextView text = new TextView(this);
        text.setText("Quản trị viên đang tạm khóa màn hình.\nVui lòng chờ.");
        text.setTextColor(Color.WHITE);
        text.setTextSize(24);
        text.setGravity(Gravity.CENTER);
        text.setBackgroundColor(Color.BLACK);
        setContentView(text);
    }

    @Override
    protected void onResume() {
        super.onResume();
        if (wanted) startLockTask();
        else {
            stopLockTask();
            finish();
        }
    }

    @Override
    public void onBackPressed() {
        // Không cho thoát bằng nút Quay lại.
    }

    @Override
    protected void onDestroy() {
        if (current == this) current = null;
        super.onDestroy();
    }
}
