package vn.loaxin;

import android.content.ContentValues;
import android.content.Context;
import android.content.Intent;
import android.net.Uri;
import android.os.Build;
import android.os.Environment;
import android.provider.MediaStore;
import android.util.Base64;
import android.util.Log;
import android.widget.Toast;
import java.io.File;
import java.io.FileOutputStream;
import java.io.OutputStream;

/** Lưu bản thu âm vào thư mục Nhạc/HinatechMusic của máy. Android 9 chưa cho ghi thẳng vào đó nên lưu trong thư mục riêng của ứng dụng. */
final class BanThu {
    private final Context c;
    private OutputStream ra;
    private Uri uri;
    private String noi;

    BanThu(Context c) { this.c = c; }

    synchronized boolean mo(String ten) {
        bo();
        try {
            if (Build.VERSION.SDK_INT >= 29) {
                ContentValues v = new ContentValues();
                v.put(MediaStore.Audio.Media.DISPLAY_NAME, ten);
                v.put(MediaStore.Audio.Media.MIME_TYPE, "audio/x-wav");
                v.put(MediaStore.Audio.Media.RELATIVE_PATH, Environment.DIRECTORY_MUSIC + "/HinatechMusic");
                v.put(MediaStore.Audio.Media.IS_PENDING, 1);
                uri = c.getContentResolver().insert(MediaStore.Audio.Media.getContentUri(MediaStore.VOLUME_EXTERNAL_PRIMARY), v);
                ra = c.getContentResolver().openOutputStream(uri);
                noi = "thư mục Music/HinatechMusic của điện thoại";
            } else {
                File f = new File(c.getExternalFilesDir(Environment.DIRECTORY_MUSIC), new File(ten).getName());
                uri = null;
                ra = new FileOutputStream(f);
                noi = f.getPath();
            }
            return ra != null;
        } catch (Exception e) {
            Log.w("LoaXin", "không mở được file bản thu", e);
            bo();
            return false;
        }
    }

    synchronized boolean them(String b64) {
        if (ra == null) return false;
        try {
            ra.write(Base64.decode(b64, Base64.DEFAULT));
            return true;
        } catch (Exception e) {
            Log.w("LoaXin", "không ghi được bản thu", e);
            bo();
            return false;
        }
    }

    /** Trả nơi đã lưu, rỗng nếu hỏng. */
    synchronized String xong() {
        if (ra == null) return "";
        try {
            ra.close();
            ra = null;
            if (uri != null) {
                ContentValues v = new ContentValues();
                v.put(MediaStore.Audio.Media.IS_PENDING, 0);
                c.getContentResolver().update(uri, v, null, null);
            }
            return noi;
        } catch (Exception e) {
            Log.w("LoaXin", "không lưu xong bản thu", e);
            bo();
            return "";
        }
    }

    /** Bỏ bản đang ghi dở; bản đã lưu xong thì giữ nguyên. */
    private void bo() {
        if (ra == null) return;
        try { ra.close(); } catch (Exception e) { Log.w("LoaXin", "đóng bản thu dở", e); }
        ra = null;
        if (uri != null) c.getContentResolver().delete(uri, null, null);
        uri = null;
    }

    synchronized void chia(Context man) {
        if (uri == null || ra != null) {
            Toast.makeText(man, noi == null || ra != null ? "Bản thu chưa lưu xong" : "Bản thu nằm ở " + noi, Toast.LENGTH_LONG).show();
            return;
        }
        Intent i = new Intent(Intent.ACTION_SEND).setType("audio/x-wav").putExtra(Intent.EXTRA_STREAM, uri).addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION);
        man.startActivity(Intent.createChooser(i, "Gửi bản thu").addFlags(Intent.FLAG_ACTIVITY_NEW_TASK));
    }
}
