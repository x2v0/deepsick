package x2v0.deepsick;

import android.app.Activity;
import android.content.Intent;
import android.graphics.Color;
import android.os.Bundle;
import android.view.Gravity;
import android.view.View;
import android.view.ViewGroup;
import android.webkit.WebSettings;
import android.webkit.WebView;
import android.webkit.WebViewClient;
import android.widget.FrameLayout;
import android.widget.TextView;
import android.widget.Toast;

// BaseMainActivity is the WebView shell. Apps subclass it and override
// onCreateBody() to add custom overlay buttons; default overlay has
// Logs + Import.
public class BaseMainActivity extends Activity {

    public static final String URL = "http://127.0.0.1:" + ServerService.PORT + "/";
    public static final long SERVER_TIMEOUT_MS = 15000;

    protected WebView webView;
    protected FrameLayout root;

    @Override
    protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);

        webView = new WebView(this);
        WebSettings s = webView.getSettings();
        s.setJavaScriptEnabled(true);
        s.setDomStorageEnabled(true);
        s.setAllowFileAccess(false);
        s.setAllowContentAccess(false);
        webView.setWebViewClient(new WebViewClient());

        root = new FrameLayout(this);
        root.addView(webView, new FrameLayout.LayoutParams(
                ViewGroup.LayoutParams.MATCH_PARENT,
                ViewGroup.LayoutParams.MATCH_PARENT));
        addOverlayButton("\uD83E\uDEB5 Logs", Gravity.TOP | Gravity.END,
                v -> showLogs());
        addOverlayButton("\u2B07 Import", Gravity.BOTTOM | Gravity.END,
                v -> ImportHelper.pick(this));
        onCreateBody(root);
        setContentView(root);

        ImportHelper.handleSendIntent(this, getIntent());
        ServerLauncher.start(this);
        ServerLauncher.waitForServer(webView, URL, SERVER_TIMEOUT_MS);
    }

    protected void onCreateBody(FrameLayout root) {}

    protected TextView addOverlayButton(String text, int gravity, View.OnClickListener l) {
        TextView tv = new TextView(this);
        tv.setText(text);
        tv.setTextColor(Color.WHITE);
        tv.setTextSize(14f);
        tv.setPadding(28, 18, 28, 18);
        tv.setBackgroundColor(Color.parseColor("#88000000"));
        tv.setOnClickListener(l);
        FrameLayout.LayoutParams lp = new FrameLayout.LayoutParams(
                ViewGroup.LayoutParams.WRAP_CONTENT,
                ViewGroup.LayoutParams.WRAP_CONTENT,
                gravity);
        lp.setMargins(24, 100, 24, 24);
        root.addView(tv, lp);
        return tv;
    }

    @Override
    protected void onActivityResult(int requestCode, int resultCode, Intent data) {
        super.onActivityResult(requestCode, resultCode, data);
        int n = ImportHelper.handleActivityResult(this, requestCode, resultCode, data);
        if (n > 0) {
            Toast.makeText(this, "Imported " + n + " file(s)", Toast.LENGTH_SHORT).show();
            if (webView != null) webView.post(() -> webView.reload());
        }
    }

    @Override
    protected void onNewIntent(Intent intent) {
        super.onNewIntent(intent);
        setIntent(intent);
        int n = ImportHelper.handleSendIntent(this, intent);
        if (n > 0) {
            if (webView != null) webView.post(() -> webView.reload());
        }
    }

    protected void showLogs() {
        LogsActivity.show(this);
    }
}
