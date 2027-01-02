package vn.loaxin;

import android.content.Context;
import android.content.pm.PackageManager;
import android.content.res.Resources;
import android.media.AudioAttributes;
import android.media.AudioDeviceInfo;
import android.media.AudioManager;
import android.os.Build;
import android.provider.Settings;

import org.json.JSONArray;
import org.json.JSONException;
import org.json.JSONObject;

import java.util.List;
import java.util.Locale;

/** Nhận biết nhạc đang ra loa máy, tai nghe hay loa ngoài. */
final class Loa {
    /** Máy tính bảng: loa to hơn, thường là hai hoặc bốn loa, nên được chỉnh riêng. 600 dp là mốc Android dùng để phân biệt với điện thoại. */
    private static final boolean BANG = Resources.getSystem().getConfiguration().smallestScreenWidthDp >= 600;
    private static final String MAY = BANG ? "máy tính bảng" : "điện thoại";

    static JSONObject dangPhat(AudioManager am) {
        AudioDeviceInfo d = ngo(am);
        return d == null ? doan(AudioDeviceInfo.TYPE_BUILTIN_SPEAKER, "") : doan(d.getType(), String.valueOf(d.getProductName()));
    }

    private static AudioDeviceInfo ngo(AudioManager am) { // ngõ nhạc đang ra
        AudioDeviceInfo d = null;
        if (Build.VERSION.SDK_INT >= 33) {
            List<AudioDeviceInfo> l = am.getAudioDevicesForAttributes(new AudioAttributes.Builder().setUsage(AudioAttributes.USAGE_MEDIA).build());
            if (!l.isEmpty()) d = l.get(0);
        }
        if (d == null) for (AudioDeviceInfo x : am.getDevices(AudioManager.GET_DEVICES_OUTPUTS)) if (d == null || hang(x.getType()) > hang(d.getType())) d = x;
        return d;
    }

    /** Loa, tai nghe, mic Bluetooth đang nối, gộp theo tên. song: 1 bật, 2 tắt, 3 máy không có Bluetooth. Không cần xin thêm quyền. */
    static JSONObject blue(Context c, AudioManager am) throws JSONException {
        JSONArray ds = new JSONArray();
        AudioDeviceInfo ra = ngo(am);
        for (AudioDeviceInfo x : am.getDevices(AudioManager.GET_DEVICES_ALL)) {
            int t = x.getType();
            boolean nhac = t == AudioDeviceInfo.TYPE_BLUETOOTH_A2DP || t == 23 || t == 26 || t == 27 || t == 30; // 23: máy trợ thính; 26, 27, 30: Bluetooth LE
            if (!nhac && t != AudioDeviceInfo.TYPE_BLUETOOTH_SCO) continue;
            String ten = String.valueOf(x.getProductName()).trim();
            if (ten.isEmpty() || ten.equals(Build.MODEL)) ten = "thiết bị Bluetooth"; // vài máy trả về tên của chính nó
            JSONObject m = null;
            for (int i = 0; i < ds.length() && m == null; i++) if (ds.getJSONObject(i).getString("ten").equalsIgnoreCase(ten)) m = ds.getJSONObject(i);
            if (m == null) ds.put(m = new JSONObject().put("ten", ten).put("loa", false).put("mic", false).put("phat", false).put("goi", false));
            if (x.isSink() && nhac) m.put("loa", true);
            if (x.isSource()) m.put("mic", true);
            if (ra != null && ra.getId() == x.getId()) m.put("phat", true).put("goi", !nhac);
        }
        int bat = Settings.Global.getInt(c.getContentResolver(), Settings.Global.BLUETOOTH_ON, -1);
        int song = !c.getPackageManager().hasSystemFeature(PackageManager.FEATURE_BLUETOOTH) ? 3 : ds.length() > 0 || bat > 0 ? 1 : bat == 0 ? 2 : 0;
        return new JSONObject().put("song", song).put("ds", ds);
    }

    private static int hang(int t) { // thứ tự Android thường ưu tiên cho nhạc
        switch (t) {
            case AudioDeviceInfo.TYPE_BLUETOOTH_A2DP: case 26: case 27: return 5; // 26, 27: tai nghe và loa Bluetooth LE
            case AudioDeviceInfo.TYPE_WIRED_HEADPHONES: case AudioDeviceInfo.TYPE_WIRED_HEADSET: return 4;
            case AudioDeviceInfo.TYPE_USB_HEADSET: case AudioDeviceInfo.TYPE_USB_DEVICE: case AudioDeviceInfo.TYPE_LINE_ANALOG: case AudioDeviceInfo.TYPE_HDMI: return 3;
            case AudioDeviceInfo.TYPE_BUILTIN_SPEAKER: return 2;
            default: return 0;
        }
    }

    static JSONObject doan(int t, String ten) {
        String mode, why, id = t + ":" + ten, thuong = ten.toLowerCase(Locale.ROOT);
        boolean sure = true;
        switch (t) {
            case AudioDeviceInfo.TYPE_WIRED_HEADPHONES: case AudioDeviceInfo.TYPE_WIRED_HEADSET:
                mode = "phone"; why = "tai nghe có dây"; ten = "Tai nghe"; id = "day"; break;
            case AudioDeviceInfo.TYPE_USB_HEADSET: case 26:
                mode = "phone"; why = "tai nghe"; break;
            case 27:
                mode = "mix"; why = "loa Bluetooth"; break;
            case AudioDeviceInfo.TYPE_BLUETOOTH_A2DP:
                if (thuong.matches(".*(loa|speaker|soundlink|boom|flip|charge|clip|xtreme|partybox|soundbar|\\bbar\\b|\\bjbl go).*")) { mode = "mix"; why = "loa Bluetooth"; }
                else { mode = "phone"; why = "thiết bị Bluetooth"; sure = thuong.matches(".*(bud|airpod|tai nghe|headphone|headset|ear|pods|wh-|wf-).*"); }
                break;
            case AudioDeviceInfo.TYPE_USB_DEVICE:
                mode = "phone"; why = "thiết bị USB"; sure = false; break;
            case AudioDeviceInfo.TYPE_LINE_ANALOG: case AudioDeviceInfo.TYPE_HDMI: case AudioDeviceInfo.TYPE_HDMI_ARC: case AudioDeviceInfo.TYPE_DOCK:
                mode = "mix"; why = "loa ngoài"; break;
            default:
                mode = "small"; why = "loa trong " + MAY; ten = "Loa " + MAY; id = "loa";
        }
        try {
            return new JSONObject().put("id", id).put("name", ten).put("mode", mode).put("why", why).put("sure", sure).put("low", !mode.equals("small") ? 0 : BANG ? 220 : 250).put("bang", BANG && id.equals("loa"));
        } catch (JSONException e) {
            throw new IllegalStateException(e);
        }
    }
}
