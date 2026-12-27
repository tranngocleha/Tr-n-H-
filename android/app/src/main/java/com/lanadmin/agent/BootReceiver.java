package com.lanadmin.agent;

import android.content.BroadcastReceiver;
import android.content.Context;
import android.content.Intent;

public final class BootReceiver extends BroadcastReceiver {
    @Override
    public void onReceive(Context context, Intent intent) {
        if (Store.credential(context) != null) context.startForegroundService(new Intent(context, AgentService.class));
    }
}
