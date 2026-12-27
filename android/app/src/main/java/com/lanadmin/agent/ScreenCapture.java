package com.lanadmin.agent;

import android.content.Context;
import android.graphics.Bitmap;
import android.graphics.PixelFormat;
import android.hardware.display.DisplayManager;
import android.hardware.display.VirtualDisplay;
import android.media.Image;
import android.media.ImageReader;
import android.media.projection.MediaProjection;
import android.os.Handler;
import android.os.Looper;
import android.util.DisplayMetrics;
import android.view.Display;
import java.io.ByteArrayOutputStream;
import java.nio.ByteBuffer;

/** Chụp màn hình qua MediaProjection, chỉ sau khi người cầm máy đã đồng ý. */
final class ScreenCapture {
    private final Context context;
    private final MediaProjection projection;
    private VirtualDisplay display;
    private ImageReader reader;
    private Bitmap last;

    ScreenCapture(Context context, MediaProjection projection, java.util.function.Consumer<ScreenCapture> onStopped) {
        this.context = context;
        this.projection = projection;
        projection.registerCallback(new MediaProjection.Callback() {
            @Override
            public void onStop() {
                close();
                onStopped.accept(ScreenCapture.this);
            }
        }, new Handler(Looper.getMainLooper()));
        DisplayMetrics size = size();
        reader = ImageReader.newInstance(size.widthPixels, size.heightPixels, PixelFormat.RGBA_8888, 2);
        display = projection.createVirtualDisplay("LanAdmin", size.widthPixels, size.heightPixels, size.densityDpi,
                DisplayManager.VIRTUAL_DISPLAY_FLAG_AUTO_MIRROR, reader.getSurface(), null, null);
    }

    @SuppressWarnings("deprecation")
    private DisplayMetrics size() {
        DisplayMetrics metrics = new DisplayMetrics();
        context.getSystemService(DisplayManager.class).getDisplay(Display.DEFAULT_DISPLAY).getRealMetrics(metrics);
        return metrics;
    }

    synchronized byte[] jpeg(int maxWidth) throws InterruptedException {
        if (display == null) throw new IllegalStateException("Chia sẻ màn hình đã tắt.");
        resizeIfRotated();
        // Khung đầu tiên đến chậm một chút; màn hình đứng yên thì không có khung mới, dùng khung cũ.
        for (int i = 0; i < 20; i++) {
            try (Image image = reader.acquireLatestImage()) {
                if (image != null) {
                    last = toBitmap(image);
                    break;
                }
            }
            if (last != null) break;
            Thread.sleep(50);
        }
        if (last == null) throw new IllegalStateException("Chưa chụp được màn hình.");
        float scale = Math.min(1f, (float) maxWidth / last.getWidth());
        Bitmap scaled = Bitmap.createScaledBitmap(last, Math.round(last.getWidth() * scale),
                Math.round(last.getHeight() * scale), true);
        ByteArrayOutputStream out = new ByteArrayOutputStream();
        scaled.compress(Bitmap.CompressFormat.JPEG, 60, out);
        return out.toByteArray();
    }

    private void resizeIfRotated() {
        DisplayMetrics size = size();
        if (size.widthPixels == reader.getWidth() && size.heightPixels == reader.getHeight()) return;
        ImageReader old = reader;
        reader = ImageReader.newInstance(size.widthPixels, size.heightPixels, PixelFormat.RGBA_8888, 2);
        display.resize(size.widthPixels, size.heightPixels, size.densityDpi);
        display.setSurface(reader.getSurface());
        old.close();
        last = null;
    }

    private static Bitmap toBitmap(Image image) {
        Image.Plane plane = image.getPlanes()[0];
        ByteBuffer buffer = plane.getBuffer();
        int padded = plane.getRowStride() / plane.getPixelStride(); // Hàng có thể có phần đệm.
        Bitmap bitmap = Bitmap.createBitmap(padded, image.getHeight(), Bitmap.Config.ARGB_8888);
        bitmap.copyPixelsFromBuffer(buffer);
        return Bitmap.createBitmap(bitmap, 0, 0, image.getWidth(), image.getHeight());
    }

    synchronized void close() {
        if (display == null) return;
        display.release();
        display = null;
        reader.close();
        projection.stop();
    }
}
