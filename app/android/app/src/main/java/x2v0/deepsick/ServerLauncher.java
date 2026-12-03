package x2v0.deepsick;

import android.content.Context;
import android.content.Intent;
import android.os.Build;
import android.webkit.WebView;

import java.net.InetSocketAddress;
import java.net.Socket;

// ServerLauncher is a small helper around ServerService lifecycle.
// Apps call ServerLauncher.start(ctx) to boot the Go server as a
// foreground service, ServerLauncher.waitForServer(webView, url, timeoutMs)
// to poll 127.0.0.1:PORT until ready and then navigate WebView.
public final class ServerLauncher {

    private ServerLauncher() {}

    public static void start(Context ctx) {
        Intent svc = new Intent(ctx, ServerService.class);
        if (Build.VERSION.SDK_INT >= 26) {
            ctx.startForegroundService(svc);
        } else {
            ctx.startService(svc);
        }
    }

    public static void stop(Context ctx) {
        ctx.stopService(new Intent(ctx, ServerService.class));
    }

    public static void waitForServer(WebView webView, String url, long timeoutMs) {
        new Thread(() -> {
            long deadline = System.currentTimeMillis() + timeoutMs;
            boolean ready = false;
            while (System.currentTimeMillis() < deadline) {
                try (Socket sock = new Socket()) {
                    sock.connect(new InetSocketAddress("127.0.0.1", ServerService.PORT), 500);
                    ready = true;
                    break;
                } catch (Exception ignored) {
                }
                try {
                    Thread.sleep(300);
                } catch (InterruptedException e) {
                    break;
                }
            }
            final boolean ok = ready;
            webView.post(() -> {
                if (ok) {
                    webView.loadUrl(url);
                } else {
                    String dbg = ServerService.lastLog;
                    if (dbg == null || dbg.isEmpty()) {
                        dbg = "(no output from server process)";
                    }
                    String html = "<h1>server did not start</h1>"
                            + "<pre style=\"white-space:pre-wrap;font-size:11px;color:#ccc;background:#111;padding:8px\">"
                            + escape(dbg) + "</pre>";
                    webView.loadData(html, "text/html", "utf-8");
                }
            });
        }).start();
    }

    public static void restart(Context ctx, WebView webView, String url, long timeoutMs) {
        stop(ctx);
        start(ctx);
        waitForServer(webView, url, timeoutMs);
    }

    private static String escape(String s) {
        if (s == null) return "";
        return s.replace("&", "&amp;").replace("<", "&lt;")
                .replace(">", "&gt;").replace("\"", "&quot;");
    }
}
