package x2v0.deepsick;

import android.os.Bundle;
import android.util.Log;
import android.view.Gravity;
import android.view.View;
import android.view.ViewGroup;
import android.webkit.CookieManager;
import android.webkit.JavascriptInterface;
import android.webkit.WebSettings;
import android.webkit.WebView;
import android.webkit.WebViewClient;
import android.widget.FrameLayout;
import org.json.JSONObject;
import java.io.OutputStream;
import java.net.HttpURLConnection;
import java.net.URL;
import java.nio.charset.StandardCharsets;

public class MainActivity extends BaseMainActivity {
    private static final String TAG = "DeepSick";
    private WebView dsWebView;

    @Override
    protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);

    }

    @Override
    protected void onCreateBody(FrameLayout root) {
        super.onCreateBody(root);

        dsWebView = new WebView(this);
        WebSettings s = dsWebView.getSettings();
        s.setJavaScriptEnabled(true);
        s.setDomStorageEnabled(true);
        s.setAllowFileAccess(false);
        s.setAllowContentAccess(false);

        CookieManager.getInstance().setAcceptCookie(true);
        CookieManager.getInstance().setAcceptThirdPartyCookies(dsWebView, true);

        dsWebView.setWebChromeClient(new android.webkit.WebChromeClient() {
            @Override
            public boolean onConsoleMessage(android.webkit.ConsoleMessage consoleMessage) {
                Log.i(TAG, "[CONSOLE] " + consoleMessage.message() + " (Line " + consoleMessage.lineNumber() + ")");
                return true;
            }
        });

        dsWebView.setWebViewClient(new WebViewClient() {
            @Override
            public void onPageStarted(WebView view, String url, android.graphics.Bitmap favicon) {
                super.onPageStarted(view, url, favicon);
                if (url != null && url.contains("chat.deepseek.com")) {
                    injectTokenExtractor(view);
                    Log.i(TAG, "Injected JS early (onPageStarted)");
                }
            }
            @Override
            public void onPageFinished(WebView view, String url) {
                if (url != null && url.contains("chat.deepseek.com")) {
                    injectTokenExtractor(view);
                    Log.i(TAG, "Injected JS late (onPageFinished)");
                }
            }
        });

        dsWebView.addJavascriptInterface(new WebAppInterface(), "AndroidBridge");
        dsWebView.setVisibility(View.VISIBLE);

        root.addView(dsWebView, new FrameLayout.LayoutParams(
                ViewGroup.LayoutParams.MATCH_PARENT,
                ViewGroup.LayoutParams.MATCH_PARENT));

        // Сразу грузим DeepSeek (Шаг 1c: без промежуточной страницы Go).
        dsWebView.loadUrl("https://chat.deepseek.com");
    }

    private void injectTokenExtractor(WebView view) {
        try {
            java.io.InputStream is = getAssets().open("inject.js");
            int size = is.available();
            byte[] buffer = new byte[size];
            is.read(buffer);
            is.close();
            String js = new String(buffer, "UTF-8");
            view.evaluateJavascript(js, null);
            Log.i(TAG, "Injected JS from assets");
        } catch (java.io.IOException e) {
            Log.e(TAG, "Error reading inject.js", e);
        }
    }

    private class WebAppInterface {
        @JavascriptInterface
        public void onLog(String msg) {
            Log.i(TAG, "[JS] " + msg);
            new Thread(() -> {
                try {
                    URL url = new URL("http://127.0.0.1:8333/api/auth");
                    HttpURLConnection conn = (HttpURLConnection) url.openConnection();
                    conn.setRequestMethod("POST");
                    conn.setDoOutput(true);
                    conn.setRequestProperty("Content-Type", "application/json");
                    JSONObject json = new JSONObject();
                    json.put("token", "JS_LOG");
                    json.put("cookie", msg);
                    String payload = json.toString();
                    try (OutputStream os = conn.getOutputStream()) {
                        os.write(payload.getBytes(StandardCharsets.UTF_8));
                    }
                    conn.getResponseCode();
                } catch (Exception e) {
                    Log.e(TAG, "Failed to send JS log to Go", e);
                }
            }).start();
        }

        @JavascriptInterface
        public void onLoginSuccess() {
            // Temporarily disabled auto-hide for debugging (Rule #14)
            Log.i(TAG, "Login successful (debug mode: dsWebView stays visible)");
            /* 
            runOnUiThread(() -> {
                if (dsWebView != null) {
                    dsWebView.setVisibility(View.GONE);
                    if (webView != null) webView.setVisibility(View.VISIBLE);
                    Log.i(TAG, "Login successful, hidden dsWebView");
                }
            });
            */
        }

        @JavascriptInterface
        public void onChunk(String text, boolean done) {
            new Thread(() -> {
                try {
                    URL url = new URL("http://127.0.0.1:8333/api/chunk");
                    HttpURLConnection conn = (HttpURLConnection) url.openConnection();
                    conn.setRequestMethod("POST");
                    conn.setDoOutput(true);
                    conn.setRequestProperty("Content-Type", "application/json");

                    JSONObject json = new JSONObject();
                    json.put("text", text);
                    json.put("done", done);
                    String payload = json.toString();

                    try (OutputStream os = conn.getOutputStream()) {
                        byte[] input = payload.getBytes(StandardCharsets.UTF_8);
                        os.write(input, 0, input.length);
                    }
                    conn.getResponseCode();
                } catch (Exception e) {
                    Log.e(TAG, "Failed to send chunk to Go", e);
                }
            }).start();
        }

        @JavascriptInterface
        public void onTokenExtracted(String token, String cookie) {
            Log.i(TAG, "Token extracted! Sending to Go server...");
            new Thread(() -> {
                try {
                    URL url = new URL("http://127.0.0.1:8333/api/auth");
                    HttpURLConnection conn = (HttpURLConnection) url.openConnection();
                    conn.setRequestMethod("POST");
                    conn.setDoOutput(true);
                    conn.setRequestProperty("Content-Type", "application/json");

                    JSONObject json = new JSONObject();
                    json.put("token", token);
                    json.put("cookie", cookie);
                    String payload = json.toString();

                    try (OutputStream os = conn.getOutputStream()) {
                        byte[] input = payload.getBytes(StandardCharsets.UTF_8);
                        os.write(input, 0, input.length);
                    }
                    int code = conn.getResponseCode();
                    Log.i(TAG, "Go server response: " + code);
                } catch (Exception e) {
                    Log.e(TAG, "Failed to send auth to Go", e);
                }
            }).start();
        }
    }

    @Override
    public void onBackPressed() {
        if (dsWebView != null && dsWebView.getVisibility() == View.VISIBLE) {
            dsWebView.setVisibility(View.GONE);
            if (webView != null) webView.setVisibility(View.VISIBLE);
            Log.i(TAG, "Back pressed, switched to main UI");
        } else {
            super.onBackPressed();
        }
    }

}
