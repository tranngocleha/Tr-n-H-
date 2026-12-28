package com.lanadmin.agent;

import android.Manifest;
import android.app.Activity;
import android.app.AlertDialog;
import android.content.Intent;
import android.media.projection.MediaProjectionConfig;
import android.media.projection.MediaProjectionManager;
import android.os.Build;
import android.os.Bundle;
import android.provider.Settings;
import android.text.InputType;
import android.widget.Button;
import android.widget.EditText;
import android.widget.LinearLayout;
import android.widget.TextView;
import android.widget.Toast;
import com.lanadmin.protocol.Credential;
import com.lanadmin.protocol.InstallGate;
import java.security.GeneralSecurityException;
import java.util.function.Consumer;

public final class MainActivity extends Activity {
    private static final int CAPTURE_REQUEST = 1;

    private LinearLayout layout;

    @Override
    protected void onCreate(Bundle state) {
        super.onCreate(state);
        layout = new LinearLayout(this);
        layout.setOrientation(LinearLayout.VERTICAL);
        layout.setPadding(48, 48, 48, 48);
        setContentView(layout);
        if (Build.VERSION.SDK_INT >= 33) requestPermissions(new String[] {Manifest.permission.POST_NOTIFICATIONS}, 0);
        show();
    }

    private void show() {
        layout.removeAllViews();
        TextView status = new TextView(this);
        status.setTextSize(18);
        layout.addView(status);
        TextView copyright = new TextView(this);
        copyright.setText("Bản quyền © 2026 tranhait.id.vn");
        layout.addView(copyright);
        if (Store.credential(this) == null) {
            status.setText("Đặt mật khẩu quản trị (ít nhất " + Credential.MIN_PASSWORD_LENGTH
                    + " ký tự, giống mật khẩu dùng ở bảng điều khiển).");
            EditText password = passwordBox();
            layout.addView(password);
            button("Lưu và bắt đầu", () -> {
                try {
                    Store.save(this, Credential.create(password.getText().toString()));
                    startForegroundService(new Intent(this, AgentService.class));
                    show();
                } catch (IllegalArgumentException | GeneralSecurityException e) {
                    toast(e.getMessage());
                }
            });
            return;
        }
        startForegroundService(new Intent(this, AgentService.class));
        status.setText("Tablet này đang được quản lý, vị trí được ghi lại.\nDevice Owner: " + (new Policy(this).isOwner() ? "có" : "không"));
        InstallGate gate = new InstallGate(Store.installs(this));
        if (gate.locked()) {
            TextView install = new TextView(this);
            String state = gate.status().equals("pending") ? "Đang chờ quản trị viên duyệt: " + gate.text()
                    : gate.status().equals("approved") ? "Đã được duyệt, cài trong 10 phút: " + gate.text()
                    : gate.status().equals("denied") ? "Không được duyệt: " + gate.text() : "";
            install.setText("Máy đang khóa cài ứng dụng.\n" + state);
            layout.addView(install);
            button("Xin cài ứng dụng", this::askInstall);
        }
        button("Bật chia sẻ màn hình", this::askCapture);
        button("Cho phép xem ứng dụng đang mở", () -> startActivity(new Intent(Settings.ACTION_USAGE_ACCESS_SETTINGS)));
        button("Gỡ quản lý (cần mật khẩu)", () -> withPassword(password -> {
            new Policy(this).release();
            stopService(new Intent(this, AgentService.class));
            new LocationRecorder(this).clear();
            Store.clear(this);
            toast("Đã gỡ quản lý. Giờ có thể gỡ cài đặt ứng dụng.");
            show();
        }));
    }

    private void askInstall() {
        EditText name = new EditText(this);
        name.setHint("Tên ứng dụng và lý do");
        name.setFilters(new android.text.InputFilter[] {new android.text.InputFilter.LengthFilter(InstallGate.MAX_TEXT)});
        new AlertDialog.Builder(this).setTitle("Xin cài ứng dụng").setView(name)
                .setPositiveButton("Gửi", (dialog, which) -> {
                    AgentService service = AgentService.running;
                    try {
                        if (service == null) throw new IllegalStateException("Agent chưa chạy, hãy thử lại sau.");
                        service.askInstall(name.getText().toString());
                        toast("Đã gửi. Chờ quản trị viên duyệt.");
                        show();
                    } catch (IllegalStateException | IllegalArgumentException e) {
                        toast(e.getMessage());
                    }
                })
                .setNegativeButton("Hủy", null)
                .show();
    }

    @Override
    protected void onResume() {
        super.onResume();
        if (Store.credential(this) != null) show(); // Cập nhật trạng thái duyệt, không xóa ô đang gõ mật khẩu.
    }

    private void askCapture() {
        MediaProjectionManager manager = getSystemService(MediaProjectionManager.class);
        Intent intent = Build.VERSION.SDK_INT >= 34
                ? manager.createScreenCaptureIntent(MediaProjectionConfig.createConfigForDefaultDisplay())
                : manager.createScreenCaptureIntent();
        startActivityForResult(intent, CAPTURE_REQUEST);
    }

    @Override
    protected void onActivityResult(int request, int result, Intent data) {
        if (request == CAPTURE_REQUEST && result == RESULT_OK && data != null) {
            startForegroundService(new Intent(this, AgentService.class)
                    .putExtra(AgentService.EXTRA_RESULT, result)
                    .putExtra(AgentService.EXTRA_DATA, data));
            toast("Đã bật chia sẻ màn hình.");
        }
    }

    private void withPassword(Consumer<String> then) {
        EditText box = passwordBox();
        new AlertDialog.Builder(this).setTitle("Mật khẩu quản trị").setView(box)
                .setNegativeButton("Hủy", null)
                .setPositiveButton("Đồng ý", (dialog, which) -> {
                    String password = box.getText().toString();
                    try {
                        if (Store.credential(this).verify(password)) then.accept(password);
                        else toast("Sai mật khẩu.");
                    } catch (GeneralSecurityException e) {
                        toast(e.getMessage());
                    }
                }).show();
    }

    private EditText passwordBox() {
        EditText box = new EditText(this);
        box.setInputType(InputType.TYPE_CLASS_TEXT | InputType.TYPE_TEXT_VARIATION_PASSWORD);
        return box;
    }

    private void button(String text, Runnable action) {
        Button button = new Button(this);
        button.setText(text);
        button.setOnClickListener(v -> action.run());
        layout.addView(button);
    }

    private void toast(String text) {
        Toast.makeText(this, text, Toast.LENGTH_LONG).show();
    }
}
