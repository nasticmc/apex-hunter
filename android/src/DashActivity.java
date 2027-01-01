package com.nasticmc.apexhunter;

import android.app.Activity;
import android.app.AlertDialog;
import android.os.Bundle;
import android.text.InputType;
import android.view.View;
import android.webkit.*;
import android.widget.*;
import java.io.ByteArrayInputStream;
import java.io.IOException;

public final class DashActivity extends Activity {
    // Virtual origin for bundled assets only. No remote HTML or JavaScript is loaded.
    private static final String ROOT = "https://dash.invalid/";
    private volatile Endpoint endpoint;
    private volatile boolean paused = true;
    private WebView view;
    private AlertDialog dialog;

    @Override public void onCreate(Bundle state) {
        super.onCreate(state);
        String previous = getPreferences(0).getString("pc", "");
        if (!previous.isEmpty()) endpoint = new Endpoint(previous, "");
        view = new WebView(this);
        view.setBackgroundColor(0xff070b10);
        WebSettings settings = view.getSettings();
        settings.setAllowFileAccess(false);
        settings.setAllowContentAccess(false);
        settings.setJavaScriptEnabled(true);
        settings.setDomStorageEnabled(true);
        settings.setCacheMode(WebSettings.LOAD_NO_CACHE);
        view.setWebViewClient(new LocalClient());
        setContentView(view);
        view.loadUrl(ROOT);
        if (endpoint == null) connect();
    }

    @Override public void onWindowFocusChanged(boolean focus) {
        super.onWindowFocusChanged(focus);
        if (focus) getWindow().getDecorView().setSystemUiVisibility(
            View.SYSTEM_UI_FLAG_IMMERSIVE_STICKY | View.SYSTEM_UI_FLAG_FULLSCREEN |
            View.SYSTEM_UI_FLAG_HIDE_NAVIGATION | View.SYSTEM_UI_FLAG_LAYOUT_STABLE);
    }

    @Override protected void onResume() {
        super.onResume();
        paused = false;
        view.onResume();
    }
    @Override protected void onPause() {
        paused = true;
        view.onPause();
        super.onPause();
    }
    @Override protected void onDestroy() {
        if (dialog != null) dialog.dismiss();
        view.destroy();
        super.onDestroy();
    }

    private void connect() {
        if (isFinishing() || (dialog != null && dialog.isShowing())) return;
        LinearLayout box = new LinearLayout(this);
        box.setOrientation(LinearLayout.VERTICAL);
        int pad = (int)(20 * getResources().getDisplayMetrics().density);
        box.setPadding(pad, 0, pad, 0);
        EditText host = new EditText(this);
        host.setHint("192.168.1.20:8777");
        host.setInputType(InputType.TYPE_CLASS_TEXT | InputType.TYPE_TEXT_VARIATION_URI);
        if (endpoint != null) host.setText(endpoint.address);
        EditText password = new EditText(this);
        password.setHint("Plugin password (optional)");
        password.setInputType(InputType.TYPE_CLASS_TEXT | InputType.TYPE_TEXT_VARIATION_PASSWORD);
        password.setImportantForAutofill(View.IMPORTANT_FOR_AUTOFILL_NO);
        box.addView(host);
        box.addView(password);
        dialog = new AlertDialog.Builder(this).setTitle("Connect to Apex Hunter")
            .setMessage("Enter the PC address shown in game. Use trusted Wi-Fi only. HTTP sends data and passwords unencrypted.")
            .setView(box).setNegativeButton("Cancel", null).setPositiveButton("Connect", null).create();
        dialog.show();
        dialog.getButton(AlertDialog.BUTTON_POSITIVE).setOnClickListener(v -> {
            try {
                endpoint = new Endpoint(host.getText().toString(), password.getText().toString());
                getPreferences(0).edit().putString("pc", endpoint.address).apply();
                password.setText("");
                dialog.dismiss();
                view.reload();
            } catch (IllegalArgumentException e) {
                host.setError("Use a private IPv4 address and optional port, e.g. 192.168.1.20:8777");
            }
        });
    }

    private WebResourceResponse reply(int status, byte[] data) {
        WebResourceResponse r = new WebResourceResponse("application/json", "UTF-8", new ByteArrayInputStream(data));
        r.setStatusCodeAndReasonPhrase(status, status == 200 ? "OK" : "Unavailable");
        return r;
    }

    private final class LocalClient extends WebViewClient {
        @Override public boolean shouldOverrideUrlLoading(WebView w, WebResourceRequest req) {
            if (req.getUrl().toString().equals(ROOT+"connect")) connect();
            return true;
        }
        @Override public WebResourceResponse shouldInterceptRequest(WebView w, WebResourceRequest req) {
            String url = req.getUrl().toString();
            byte[] empty = new byte[0];
            try {
                if (url.equals(ROOT)) return new WebResourceResponse("text/html", "UTF-8", getAssets().open("index.html"));
                if (url.equals(ROOT+"192.png")) return new WebResourceResponse("image/png", null, getAssets().open("192.png"));
                if (url.equals(ROOT+"awake") || url.equals(ROOT+"sleep")) {
                    runOnUiThread(() -> view.setKeepScreenOn(url.equals(ROOT+"awake")));
                    return reply(200, empty);
                }
                Endpoint current = endpoint;
                if (url.equals(ROOT+"live") && current != null && !paused) {
                    byte[] packet = current.read();
                    if (endpoint == current && !paused) return reply(200, packet);
                }
            } catch (SecurityException denied) {
                return reply(401, empty);
            } catch (IOException unavailable) {
                return reply(503, empty);
            }
            return reply(404, empty);
        }
    }
}
