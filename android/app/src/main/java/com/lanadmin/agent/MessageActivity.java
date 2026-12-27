package com.lanadmin.agent;

import android.app.Activity;
import android.content.Intent;
import android.os.Bundle;
import android.widget.ScrollView;
import android.widget.TextView;

public final class MessageActivity extends Activity {
    @Override
    protected void onCreate(Bundle state) {
        super.onCreate(state);
        setTitle("Tin nhắn từ quản trị viên");
        setShowWhenLocked(true);
        setTurnScreenOn(true);
        TextView text = new TextView(this);
        text.setText(getIntent().getStringExtra(Intent.EXTRA_TEXT));
        text.setTextSize(18);
        text.setPadding(48, 32, 48, 48);
        ScrollView scroll = new ScrollView(this);
        scroll.addView(text);
        setContentView(scroll);
    }
}
