package x2v0.deepsick;

import android.graphics.Bitmap;
import android.os.Bundle;
import android.util.Log;
import android.view.View;
import android.view.MotionEvent;
import android.view.ViewGroup;
import android.webkit.CookieManager;
import android.webkit.JavascriptInterface;
import android.webkit.WebChromeClient;
import android.webkit.WebSettings;
import android.webkit.WebView;
import android.webkit.WebViewClient;
import android.widget.FrameLayout;
import android.widget.LinearLayout;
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

        // 1. Убираем webView из root, чтобы перестроить layout
        if (webView != null && webView.getParent() == root) {
            root.removeView(webView);
        }

        // 2. Создаем вертикальный LinearLayout (строго друг под другом)
        LinearLayout splitLayout = new LinearLayout(this);
        splitLayout.setOrientation(LinearLayout.VERTICAL);
        splitLayout.setLayoutParams(new FrameLayout.LayoutParams(
                ViewGroup.LayoutParams.MATCH_PARENT,
                ViewGroup.LayoutParams.MATCH_PARENT
        ));

        // 3. Верхний UI (60%)
        if (webView != null) {
            webView.setVisibility(View.VISIBLE);
            LinearLayout.LayoutParams uiParams = new LinearLayout.LayoutParams(
                    ViewGroup.LayoutParams.MATCH_PARENT, 0, 0.6f
            );
            splitLayout.addView(webView, uiParams);
        }

        // 4. Нижний DeepSeek (40%)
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
            public void onReceivedError(WebView view, android.webkit.WebResourceRequest req, android.webkit.WebResourceError err) {
                Log.e(TAG, "dsWebView error: " + err.getDescription());
            }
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
        
        LinearLayout.LayoutParams dsParams = new LinearLayout.LayoutParams(1, 1);

        splitLayout.addView(dsWebView, dsParams);

        // Добавляем splitLayout в корневой FrameLayout
        root.addView(splitLayout);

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
        public void tap(final float x, final float y) {
            runOnUiThread(() -> {
                try {
                    long downTime = android.os.SystemClock.uptimeMillis();
                    long eventTime = android.os.SystemClock.uptimeMillis() + 50;
                    
                    MotionEvent downEvent = MotionEvent.obtain(downTime, eventTime, MotionEvent.ACTION_DOWN, x, y, 0);
                    MotionEvent upEvent = MotionEvent.obtain(downTime, eventTime + 20, MotionEvent.ACTION_UP, x, y, 0);
                    
                    dsWebView.dispatchTouchEvent(downEvent);
                    dsWebView.dispatchTouchEvent(upEvent);
                    
                    downEvent.recycle();
                    upEvent.recycle();
                    
                    Log.i(TAG, "Native TAP dispatched at: " + x + ", " + y);
                } catch (Exception e) {
                    Log.e(TAG, "Tap failed", e);
                }
            });
        }

        @JavascriptInterface
        public void bringDeepSeekToFront() {} // Заглушка

        @JavascriptInterface
        public void bringUIToFront() {} // Заглушка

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
                    try (OutputStream os = conn.getOutputStream()) {
                        os.write(json.toString().getBytes(StandardCharsets.UTF_8));
                    }
                    conn.getResponseCode();
                } catch (Exception e) {}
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
                    try (OutputStream os = conn.getOutputStream()) {
                        os.write(json.toString().getBytes(StandardCharsets.UTF_8));
                    }
                    conn.getResponseCode();
                } catch (Exception e) {}
            }).start();
        }
    }
}
