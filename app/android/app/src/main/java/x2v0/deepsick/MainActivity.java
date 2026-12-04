package x2v0.deepsick;

import android.graphics.Bitmap;
import android.os.Bundle;
import android.util.Log;
import android.view.Gravity;
import android.view.View;
import android.view.ViewGroup;
import android.webkit.CookieManager;
import android.webkit.JavascriptInterface;
import android.webkit.WebChromeClient;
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

        // 1. ПРИНУДИТЕЛЬНО ПОКАЗЫВАЕМ НАШ UI (так как BaseMainActivity его скрывает)
        if (webView != null) {
            webView.setVisibility(View.VISIBLE);
            FrameLayout.LayoutParams uiParams = new FrameLayout.LayoutParams(
                ViewGroup.LayoutParams.MATCH_PARENT, 0
            );
            uiParams.weight = 0.6f; // Наш UI - 60% экрана
            webView.setLayoutParams(uiParams);
        }

        // 2. Настраиваем фоновый WebView DeepSeek
        dsWebView = new WebView(this);
        WebSettings s = dsWebView.getSettings();
        s.setJavaScriptEnabled(true);
        s.setDomStorageEnabled(true);
        s.setAllowFileAccess(false);
        s.setAllowContentAccess(false);

        CookieManager.getInstance().setAcceptCookie(true);
        CookieManager.getInstance().setAcceptThirdPartyCookies(dsWebView, true);

        dsWebView.setWebChromeClient(new WebChromeClient() {
            @Override
            public boolean onConsoleMessage(android.webkit.ConsoleMessage msg) {
                Log.i(TAG, "[CONSOLE] " + msg.message());
                return true;
            }
        });

        dsWebView.setWebViewClient(new WebViewClient() {
            @Override
            public void onPageStarted(WebView view, String url, Bitmap favicon) {
                super.onPageStarted(view, url, favicon);
                if (url != null && url.contains("chat.deepseek.com")) {
                    injectTokenExtractor(view);
                }
            }
            @Override
            public void onPageFinished(WebView view, String url) {
                if (url != null && url.contains("chat.deepseek.com")) {
                    injectTokenExtractor(view);
                }
            }
        });

        dsWebView.addJavascriptInterface(new WebAppInterface(), "AndroidBridge");

        // 3. Делаем dsWebView 1x1 пиксель и уводим за левый край экрана
        FrameLayout.LayoutParams params = new FrameLayout.LayoutParams(1, 1);
        params.gravity = Gravity.TOP | Gravity.START;
        params.leftMargin = -100; // За пределами экрана
        dsWebView.setLayoutParams(params);
        dsWebView.setVisibility(View.VISIBLE); // Оставляем VISIBLE, чтобы Android не усыплял JS
        
        root.addView(dsWebView);

        // 4. Загружаем DeepSeek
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
        public void bringDeepSeekToFront() {
            Log.i(TAG, "1x1 WebView active (no switch needed)");
        }

        @JavascriptInterface
        public void bringUIToFront() {
            Log.i(TAG, "UI is always in front");
        }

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
                        os.write(payload.getBytes(StandardCharsets.UTF_8));
                    }
                    conn.getResponseCode();
                } catch (Exception e) {
                    Log.e(TAG, "Failed to send chunk to Go", e);
                }
            }).start();
        }
    }
}
