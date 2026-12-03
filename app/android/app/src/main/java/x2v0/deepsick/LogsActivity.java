package x2v0.deepsick;

import android.app.Activity;
import android.app.AlertDialog;
import android.content.ClipData;
import android.content.ClipboardManager;
import android.graphics.Color;
import android.graphics.Typeface;
import android.os.Handler;
import android.view.View;
import android.widget.ScrollView;
import android.widget.TextView;
import android.widget.Toast;

// LogsActivity shows a live view of ServerService.lastLog (the Go
// server's stdout/stderr). Copy button puts the current buffer on the
// clipboard.
public final class LogsActivity {

    private LogsActivity() {}

    public static void show(Activity act) {
        ScrollView scroll = new ScrollView(act);
        TextView tv = new TextView(act);
        tv.setTextSize(10f);
        tv.setTypeface(Typeface.MONOSPACE);
        tv.setTextColor(Color.WHITE);
        tv.setBackgroundColor(Color.parseColor("#CC000000"));
        tv.setPadding(16, 16, 16, 16);
        scroll.addView(tv);

        final AlertDialog dlg = new AlertDialog.Builder(act)
                .setTitle("server log")
                .setView(scroll)
                .setNeutralButton("Copy", (d, w) -> {
                    ClipboardManager cm = (ClipboardManager) act.getSystemService(Activity.CLIPBOARD_SERVICE);
                    String s = ServerService.lastLog;
                    if (s == null) s = "";
                    cm.setPrimaryClip(ClipData.newPlainText("log", s));
                    Toast.makeText(act, "Copied " + s.length() + " chars", Toast.LENGTH_SHORT).show();
                })
                .setNegativeButton("Close", (d, w) -> d.dismiss())
                .create();

        final Handler h = new Handler();
        final Runnable tick = new Runnable() {
            @Override public void run() {
                String s = ServerService.lastLog;
                if (s == null || s.isEmpty()) s = "(waiting for output...)";
                tv.setText(s);
                scroll.post(() -> scroll.fullScroll(View.FOCUS_DOWN));
                h.postDelayed(this, 500);
            }
        };
        dlg.setOnDismissListener(d -> h.removeCallbacksAndMessages(null));
        dlg.show();
        h.post(tick);
    }
}
