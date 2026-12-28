package com.lanadmin.agent;

import android.content.Context;
import android.content.SharedPreferences;
import android.util.Base64;
import com.lanadmin.protocol.BlockList;
import com.lanadmin.protocol.Credential;

/** Lưu trong vùng riêng của app: người dùng và app khác không đọc được. */
final class Store {
    private static SharedPreferences prefs(Context context) {
        return context.getSharedPreferences("agent", Context.MODE_PRIVATE);
    }

    static Credential credential(Context context) {
        String salt = prefs(context).getString("salt", null);
        String key = prefs(context).getString("key", null);
        return salt == null || key == null ? null
                : new Credential(Base64.decode(salt, Base64.NO_WRAP), Base64.decode(key, Base64.NO_WRAP));
    }

    static void save(Context context, Credential credential) {
        prefs(context).edit()
                .putString("salt", Base64.encodeToString(credential.salt, Base64.NO_WRAP))
                .putString("key", Base64.encodeToString(credential.key, Base64.NO_WRAP))
                .apply();
    }

    static BlockList blocks(Context context) {
        String json = prefs(context).getString("blocks", null);
        return json == null ? BlockList.empty() : BlockList.parse(json);
    }

    static void save(Context context, BlockList blocks) {
        prefs(context).edit().putString("blocks", blocks.toJson()).apply();
    }

    static void clear(Context context) {
        prefs(context).edit().clear().apply();
    }

    static String installs(Context context) {
        return context.getSharedPreferences("installs", Context.MODE_PRIVATE).getString("state", "");
    }

    static void saveInstalls(Context context, String state) {
        context.getSharedPreferences("installs", Context.MODE_PRIVATE).edit().putString("state", state).apply();
    }
}
