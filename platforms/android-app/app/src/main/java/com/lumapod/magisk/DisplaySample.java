// SPDX-License-Identifier: GPL-3.0-only
package com.lumapod.magisk;

import android.graphics.Bitmap;
import android.graphics.BitmapFactory;
import android.os.IBinder;
import java.io.FileDescriptor;
import java.io.FileInputStream;
import java.io.FileOutputStream;
import java.io.IOException;
import java.io.InputStream;
import java.io.OutputStream;

// Samples the live display composition into a 64x36 RGB grid in memory for
// HomePod ambient light extraction. No screen data is written to disk.
public final class DisplaySample {
    static final int WIDTH = 64, HEIGHT = 36;
    private boolean useFallback;

    private Bitmap captureDisplay() throws Exception {
        boolean modern = android.os.Build.VERSION.SDK_INT >= 34;
        Class<?> display = Class.forName(modern ? "android.view.DisplayControl" : "android.view.SurfaceControl");
        Class<?> capture = Class.forName(modern ? "android.window.ScreenCapture" : "android.view.SurfaceControl");
        IBinder token;
        try {
            token = (IBinder) display.getMethod("getInternalDisplayToken").invoke(null);
        } catch (NoSuchMethodException missing) {
            long[] ids = (long[]) display.getMethod("getPhysicalDisplayIds").invoke(null);
            if (ids.length == 0) throw new IOException("no display");
            token = (IBinder) display.getMethod("getPhysicalDisplayToken", long.class).invoke(null, ids[0]);
        }
        Class<?> args = Class.forName(capture.getName() + "$DisplayCaptureArgs");
        Class<?> builder = Class.forName(args.getName() + "$Builder");
        Object options = builder.getConstructor(IBinder.class).newInstance(token);
        // Capture at native display size rather than setSize(64, 36): some TV/projector
        // hardware video compositors (e.g. MediaTek DIP) crop or drop video planes when
        // given tiny capture dimensions. Allow FLAG_SECURE layers when running with
        // system/root privilege so video apps like Bilibili TV still drive ambient light.
        try {
            builder.getMethod("setCaptureSecureLayers", boolean.class).invoke(options, true);
        } catch (NoSuchMethodException ignored) {
        }
        Object result = capture.getMethod("captureDisplay", args).invoke(null, builder.getMethod("build").invoke(options));
        if (result == null) throw new IOException("no display buffer");
        Bitmap hardware = (Bitmap) result.getClass().getMethod("asBitmap").invoke(result);
        if (hardware == null) throw new IOException("no display bitmap");
        try {
            return hardware.copy(Bitmap.Config.ARGB_8888, false);
        } finally {
            hardware.recycle();
        }
    }

    private Bitmap fallback() throws IOException {
        java.lang.Process p = new ProcessBuilder("/system/bin/screencap", "-p").start();
        try (InputStream in = p.getInputStream()) {
            BitmapFactory.Options options = new BitmapFactory.Options();
            options.inSampleSize = 16;
            return BitmapFactory.decodeStream(in, null, options);
        } finally {
            p.destroy();
        }
    }

    public byte[] read() throws Exception {
        Bitmap frame = null;
        if (!useFallback) {
            try {
                frame = captureDisplay();
            } catch (ReflectiveOperationException | LinkageError e) {
                useFallback = true;
                System.err.println("Display sampling using screencap: " + e.getClass().getSimpleName());
            }
        }
        if (useFallback) frame = fallback();
        if (frame == null) throw new IOException("display unavailable");
        try {
            int w = frame.getWidth();
            int h = frame.getHeight();
            if (w <= 0 || h <= 0) throw new IOException("empty display frame");
            byte[] rgb = new byte[WIDTH * HEIGHT * 3];
            int i = 0;
            for (int y = 0; y < HEIGHT; y++) {
                int sy = Math.min(h - 1, (2 * y + 1) * h / (HEIGHT * 2));
                for (int x = 0; x < WIDTH; x++) {
                    int sx = Math.min(w - 1, (2 * x + 1) * w / (WIDTH * 2));
                    int pixel = frame.getPixel(sx, sy);
                    rgb[i++] = (byte) (pixel >> 16);
                    rgb[i++] = (byte) (pixel >> 8);
                    rgb[i++] = (byte) pixel;
                }
            }
            return rgb;
        } finally {
            frame.recycle();
        }
    }

    // Standalone root app_process helper entry point launched by lumapodd only while
    // screen sampling is active. Stdin receives 1-byte trigger (102); stdout replies with
    // status byte (0=ok, 255=failed) followed by 64x36x3 RGB bytes on success.
    public static void main(String[] args) {
        DisplaySample display = new DisplaySample();
        try (FileInputStream in = new FileInputStream(FileDescriptor.in);
             OutputStream out = new FileOutputStream(FileDescriptor.out)) {
            int req;
            while ((req = in.read()) != -1) {
                if (req != SystemLink.READ_SCREEN) {
                    out.write(SystemLink.FAILED);
                    out.flush();
                    continue;
                }
                byte[] pixels = null;
                int status = SystemLink.FAILED;
                try {
                    pixels = display.read();
                    status = 0;
                } catch (Exception | LinkageError ignored) {
                }
                out.write(status);
                if (pixels != null) out.write(pixels);
                out.flush();
            }
        } catch (IOException ignored) {
        }
    }
}
