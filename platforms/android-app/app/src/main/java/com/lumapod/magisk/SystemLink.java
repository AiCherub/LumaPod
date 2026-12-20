// SPDX-License-Identifier: GPL-3.0-only
package com.lumapod.magisk;

import android.content.Context;
import android.content.ContextWrapper;
import android.media.AudioManager;
import android.os.Handler;
import android.os.HandlerThread;
import android.os.ParcelFileDescriptor;
import android.os.PowerManager;
import android.widget.Toast;
import java.io.EOFException;
import java.io.FileDescriptor;
import java.io.FileInputStream;
import java.io.IOException;
import java.io.InputStream;
import java.io.OutputStream;
import java.lang.reflect.Method;
import java.nio.charset.StandardCharsets;
import java.util.concurrent.CountDownLatch;
import java.util.concurrent.TimeUnit;

// Private pipe to the parent. 0..100 writes the media volume, 101 reads it,
// 102 returns a 64x36 RGB thumbnail, 103 shows a system toast notification,
// 104 reports power state (0=standby, 1=awake, 2=shutdown/reboot).
// Neither operation runs on the PCM thread.
public final class SystemLink {
    public static final int READ_VOLUME = 101, READ_SCREEN = 102, SHOW_TOAST = 103, READ_POWER = 104, FAILED = 255;
    static final int POWER_STANDBY = 0, POWER_AWAKE = 1, POWER_SHUTDOWN = 2;
    private static final int MUSIC = AudioManager.STREAM_MUSIC;
    private static final int MAX_TOAST_BYTES = 1024;
    private final AudioManager audio;
    private final PowerManager power;
    private final Context toastContext;
    private final Method propGet;
    private final DisplaySample display = new DisplaySample();
    private HandlerThread toastThread;
    private Handler toastHandler;

    public SystemLink(Context context) {
        audio = context.getSystemService(AudioManager.class);
        power = context.getSystemService(PowerManager.class);
        toastContext = new ContextWrapper(context) {
            @Override public String getOpPackageName() { return "com.android.shell"; }
            @Override public String getPackageName() { return "com.android.shell"; }
        };
        Method getter = null;
        try {
            getter = Class.forName("android.os.SystemProperties").getMethod("get", String.class, String.class);
        } catch (Exception | LinkageError ignored) {
        }
        propGet = getter;
    }

    private String systemProperty(String key) {
        if (propGet == null) return "";
        try {
            Object value = propGet.invoke(null, key, "");
            return value instanceof String ? ((String) value).trim() : "";
        } catch (Exception | LinkageError ignored) {
            return "";
        }
    }

    int powerState() {
        if (!systemProperty("sys.shutdown.requested").isEmpty()
                || !systemProperty("sys.powerctl").isEmpty()) {
            return POWER_SHUTDOWN;
        }
        return power.isInteractive() ? POWER_AWAKE : POWER_STANDBY;
    }

    public int volume(int request) {
        int low = audio.getStreamMinVolume(MUSIC);
        int high = audio.getStreamMaxVolume(MUSIC);
        if (high <= low || audio.isVolumeFixed()) return FAILED;
        if (request <= 100) {
            int index = low + Math.round(request * (high - low) / 100f);
            audio.setStreamVolume(MUSIC, index, 0);
        }
        if (audio.isStreamMute(MUSIC)) return 0;
        int index = audio.getStreamVolume(MUSIC);
        return Math.min(100, Math.max(0, Math.round(100f * (index - low) / (high - low))));
    }

    int showToast(String message) {
        if (message == null || message.isEmpty()) return FAILED;
        if (toastHandler == null) {
            toastThread = new HandlerThread("LumaPod-toast");
            toastThread.setDaemon(true);
            toastThread.start();
            toastHandler = new Handler(toastThread.getLooper());
        }
        CountDownLatch done = new CountDownLatch(1);
        boolean[] ok = new boolean[1];
        toastHandler.post(() -> {
            try {
                int duration = message.length() > 24 ? Toast.LENGTH_LONG : Toast.LENGTH_SHORT;
                Toast.makeText(toastContext, message, duration).show();
                ok[0] = true;
            } catch (Exception | LinkageError e) {
                e.printStackTrace(System.err);
            } finally {
                done.countDown();
            }
        });
        try {
            if (!done.await(2, TimeUnit.SECONDS)) return FAILED;
        } catch (InterruptedException e) {
            Thread.currentThread().interrupt();
            return FAILED;
        }
        return ok[0] ? 0 : FAILED;
    }

    private static byte[] readFully(InputStream in, int length) throws IOException {
        byte[] buf = new byte[length];
        int offset = 0;
        while (offset < length) {
            int n = in.read(buf, offset, length - offset);
            if (n < 0) throw new EOFException("unexpected EOF");
            offset += n;
        }
        return buf;
    }

    private void serve() {
        try (OutputStream out = new ParcelFileDescriptor.AutoCloseOutputStream(ParcelFileDescriptor.adoptFd(3));
             FileInputStream in = new FileInputStream(FileDescriptor.in)) {
            int request;
            while ((request = in.read()) != -1) {
                int status = FAILED;
                byte[] pixels = null;
                String toastMessage = null;
                if (request == SHOW_TOAST) {
                    byte[] header = readFully(in, 2);
                    int length = ((header[0] & 0xff) << 8) | (header[1] & 0xff);
                    if (length > MAX_TOAST_BYTES) throw new IOException("toast too long: " + length);
                    toastMessage = new String(readFully(in, length), StandardCharsets.UTF_8);
                }
                try {
                    if (request <= READ_VOLUME) {
                        status = volume(request);
                    } else if (request == READ_SCREEN && power.isInteractive()) {
                        pixels = display.read();
                        status = 0;
                    } else if (request == SHOW_TOAST) {
                        status = showToast(toastMessage);
                    } else if (request == READ_POWER) {
                        status = powerState();
                    }
                } catch (Exception | LinkageError ignored) {
                    // The next poll retries. A missing display or toast must not interrupt playback.
                }
                out.write(status);
                if (pixels != null) out.write(pixels);
            }
        } catch (IOException e) {
            System.err.println("System controls pipe closed");
        } finally {
            if (toastThread != null) toastThread.quitSafely();
        }
    }

    static void start(Context context) {
        Thread thread = new Thread(() -> new SystemLink(context).serve(), "LumaPod-controls");
        thread.setDaemon(true);
        thread.start();
    }
}
