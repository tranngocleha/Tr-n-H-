package vn.loaxin;

import android.media.AudioAttributes;
import android.media.AudioDeviceInfo;
import android.media.AudioManager;
import android.os.Build;

import org.json.JSONException;
import org.json.JSONObject;

import java.util.List;
import java.util.Locale;

/** Nhận biết nhạc đang ra loa máy, tai nghe hay loa ngoài. */
final class Loa {
    static JSONObject dangPhat(AudioManager am) {
        AudioDeviceInfo d = null;
        if (Build.VERSION.SDK_INT >= 33) {
            List<AudioDeviceInfo> l = am.getAudioDevicesForAttributes(new AudioAttributes.Builder().setUsage(AudioAttributes.USAGE_MEDIA).build());
            if (!l.isEmpty()) d = l.get(0);
        }
        if (d == null) for (AudioDeviceInfo x : am.getDevices(AudioManager.GET_DEVICES_OUTPUTS)) if (d == null || hang(x.getType()) > hang(d.getType())) d = x;
        return d == null ? doan(AudioDeviceInfo.TYPE_BUILTIN_SPEAKER, "") : doan(d.getType(), String.valueOf(d.getProductName()));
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
                mode = "small"; why = "loa trong điện thoại"; ten = "Loa điện thoại"; id = "loa";
        }
        try {
            return new JSONObject().put("id", id).put("name", ten).put("mode", mode).put("why", why).put("sure", sure).put("low", mode.equals("small") ? 250 : 0);
        } catch (JSONException e) {
            throw new IllegalStateException(e);
        }
    }
}
