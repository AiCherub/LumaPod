// SPDX-License-Identifier: GPL-3.0-only
package com.lumapod.magisk;

import android.annotation.SuppressLint;
import android.annotation.TargetApi;
import android.app.Application;
import android.content.AttributionSource;
import android.content.Context;
import android.content.ContextWrapper;
import android.media.AudioAttributes;
import android.media.AudioFormat;
import android.media.AudioManager;
import android.media.AudioRecord;
import android.media.MediaRecorder;
import android.os.Build;
import android.os.Looper;
import android.os.Process;
import java.io.FileDescriptor;
import java.io.FileOutputStream;
import java.io.IOException;
import java.lang.reflect.Constructor;
import java.lang.reflect.Field;
import java.lang.reflect.Method;

// app_process entry point. Only launched by the Magisk module, never from the Activity.
// stdout is a one-byte route identifier followed by 48 kHz stereo PCM16LE.
public final class Playback {
    private static final int RATE = 48000;
    private static final String POLICY = "android.media.audiopolicy.";
    private static final String SHELL_PACKAGE = "com.android.shell";
    private AudioManager manager;
    private Object policy;
    private AudioRecord recorder;

    private static final class ShellContext extends ContextWrapper {
        ShellContext(Context base) {
            super(base);
        }

        @Override
        public String getPackageName() {
            return SHELL_PACKAGE;
        }

        @Override
        @SuppressLint("NewApi")
        public String getOpPackageName() {
            return SHELL_PACKAGE;
        }

        @Override
        public Context getApplicationContext() {
            return this;
        }

        @Override
        @SuppressLint("NewApi")
        public Context createAttributionContext(String attributionTag) {
            return this;
        }
    }

    @TargetApi(31)
    private static final class ShellContextApi31 extends ContextWrapper {
        private final AttributionSource attributionSource;

        ShellContextApi31(Context base, AttributionSource attributionSource) {
            super(base);
            this.attributionSource = attributionSource;
        }

        @Override
        public String getPackageName() {
            return SHELL_PACKAGE;
        }

        @Override
        public String getOpPackageName() {
            return SHELL_PACKAGE;
        }

        @Override
        public AttributionSource getAttributionSource() {
            return attributionSource != null ? attributionSource : super.getAttributionSource();
        }

        @Override
        public Context getApplicationContext() {
            return this;
        }

        @Override
        public Context createAttributionContext(String attributionTag) {
            return this;
        }

        @Override
        @SuppressLint("NewApi")
        public Context createDeviceContext(int deviceId) {
            return this;
        }
    }

    private static Field findField(Class<?> cls, String name) {
        for (Class<?> c = cls; c != null; c = c.getSuperclass()) {
            try {
                Field f = c.getDeclaredField(name);
                f.setAccessible(true);
                return f;
            } catch (NoSuchFieldException ignored) {
            }
        }
        return null;
    }

    private static void setFieldIfPresent(Object target, String name, Object value) {
        if (target == null || value == null) return;
        try {
            Field f = findField(target.getClass(), name);
            if (f != null) f.set(target, value);
        } catch (Exception | LinkageError ignored) {
        }
    }

    private static Object buildShellAttributionSource(int uid) {
        if (Build.VERSION.SDK_INT < 31) return null;
        try {
            Class<?> builderClass = Class.forName("android.content.AttributionSource$Builder");
            Constructor<?> ctor = builderClass.getDeclaredConstructor(int.class);
            ctor.setAccessible(true);
            Object builder = ctor.newInstance(uid);
            Method setPkg = builderClass.getMethod("setPackageName", String.class);
            setPkg.invoke(builder, SHELL_PACKAGE);
            try {
                builderClass.getMethod("setPid", int.class).invoke(builder, Process.myPid());
            } catch (NoSuchMethodException ignored) {
            }
            return builderClass.getMethod("build").invoke(builder);
        } catch (Exception | LinkageError ignored) {
        }
        try {
            Class<?> cls = Class.forName("android.content.AttributionSource");
            try {
                Constructor<?> ctor = cls.getDeclaredConstructor(int.class, int.class, String.class, String.class);
                ctor.setAccessible(true);
                return ctor.newInstance(uid, Process.myPid(), SHELL_PACKAGE, null);
            } catch (NoSuchMethodException ignored) {
                Constructor<?> ctor = cls.getDeclaredConstructor(int.class, String.class, String.class);
                ctor.setAccessible(true);
                return ctor.newInstance(uid, SHELL_PACKAGE, null);
            }
        } catch (Exception | LinkageError ignored) {
            return null;
        }
    }

    private static void patchContextImpl(Context ctx, Object attributionSource) {
        Context cur = ctx;
        while (cur instanceof ContextWrapper) {
            Context base = ((ContextWrapper) cur).getBaseContext();
            if (base == null || base == cur) break;
            cur = base;
        }
        if (cur == null) return;
        setFieldIfPresent(cur, "mBasePackageName", SHELL_PACKAGE);
        setFieldIfPresent(cur, "mOpPackageName", SHELL_PACKAGE);
        if (attributionSource != null) {
            setFieldIfPresent(cur, "mAttributionSource", attributionSource);
        }
    }

    public static Context shellContext() throws Exception {
        if (Looper.getMainLooper() == null) {
            Looper.prepareMainLooper();
        }
        Class<?> thread = Class.forName("android.app.ActivityThread");
        Object instance = thread.getMethod("systemMain").invoke(null);
        Context system = (Context) thread.getMethod("getSystemContext").invoke(instance);
        Context pkg;
        try {
            pkg = system.createPackageContext(SHELL_PACKAGE, 0);
        } catch (Exception ignored) {
            pkg = system;
        }

        int uid = Process.myUid();
        if (uid != Process.SHELL_UID) {
            return pkg;
        }

        // Android 12+ validates that AttributionSource.packageName matches the caller's UID.
        // ActivityThread.systemMain() leaves mOpPackageName="android" (UID 1000) on both
        // mSystemContext and createPackageContext(), causing AppOps/AudioPolicy to reject
        // recording from UID 2000 (com.android.shell) with "recording denied".
        Object attrSource = buildShellAttributionSource(uid);
        patchContextImpl(pkg, attrSource);
        patchContextImpl(system, attrSource);

        Context wrapped;
        if (Build.VERSION.SDK_INT >= 31 && attrSource instanceof AttributionSource) {
            wrapped = new ShellContextApi31(pkg, (AttributionSource) attrSource);
        } else {
            wrapped = new ShellContext(pkg);
        }

        // Also align ActivityThread.mInitialApplication so framework paths that call
        // AttributionSource.myAttributionSource() or ActivityThread.currentOpPackageName()
        // (such as AudioPolicy.createAudioRecordSink) resolve to com.android.shell.
        try {
            Field appField = findField(thread, "mInitialApplication");
            if (appField != null) {
                Object existing = appField.get(instance);
                if (existing instanceof Context) {
                    patchContextImpl((Context) existing, attrSource);
                } else {
                    Application app = new Application();
                    Method attach = ContextWrapper.class.getDeclaredMethod("attachBaseContext", Context.class);
                    attach.setAccessible(true);
                    attach.invoke(app, wrapped);
                    appField.set(instance, app);
                }
            }
        } catch (Exception | LinkageError ignored) {
        }
        return wrapped;
    }

    private static Object build(Object builder) throws Exception {
        return builder.getClass().getMethod("build").invoke(builder);
    }

    private AudioRecord registerPolicyMix(Context context, Object mixingRule) throws Exception {
        manager = context.getSystemService(AudioManager.class);
        Class<?> rule = Class.forName(POLICY + "AudioMixingRule");
        Class<?> mix = Class.forName(POLICY + "AudioMix");
        Class<?> policyType = Class.forName(POLICY + "AudioPolicy");
        Class<?> mixes = Class.forName(mix.getName() + "$Builder");
        Object builder = mixes.getConstructor(rule).newInstance(mixingRule);
        mixes.getMethod("setFormat", AudioFormat.class).invoke(builder,
                new AudioFormat.Builder().setSampleRate(RATE).setEncoding(AudioFormat.ENCODING_PCM_16BIT)
                        .setChannelMask(AudioFormat.CHANNEL_OUT_STEREO).build());
        mixes.getMethod("setRouteFlags", int.class).invoke(builder, mix.getField("ROUTE_FLAG_LOOP_BACK").getInt(null));
        Object loopback = build(builder);
        Class<?> policies = Class.forName(policyType.getName() + "$Builder");
        Object config = policies.getConstructor(Context.class).newInstance(context);
        policies.getMethod("addMix", mix).invoke(config, loopback);
        Object instance = build(config);
        int result = (Integer) AudioManager.class.getMethod("registerAudioPolicy", policyType)
                .invoke(manager, instance);
        if (result != 0) throw new IOException("registerAudioPolicy=" + result);
        policy = instance;
        return (AudioRecord) policyType.getMethod("createAudioRecordSink", mix).invoke(policy, loopback);
    }

    // Tier 1: A loopback-only player mix redirects tracks regardless of media usage.
    // An exclusion for a nonexistent UID matches all real playback UIDs.
    private AudioRecord allPlayers(Context context) throws Exception {
        Class<?> rule = Class.forName(POLICY + "AudioMixingRule");
        Class<?> rules = Class.forName(rule.getName() + "$Builder");
        Object criteria = rules.getConstructor().newInstance();
        rules.getMethod("excludeMixRule", int.class, Object.class)
                .invoke(criteria, rule.getField("RULE_MATCH_UID").getInt(null), Integer.valueOf(-1));
        return registerPolicyMix(context, build(criteria));
    }

    // Tier 2: Usage-based AudioPolicy mix fallback for ROMs that reject RULE_MATCH_UID(-1).
    private AudioRecord mediaPlayers(Context context) throws Exception {
        Class<?> rule = Class.forName(POLICY + "AudioMixingRule");
        Class<?> rules = Class.forName(rule.getName() + "$Builder");
        Object criteria = rules.getConstructor().newInstance();
        int matchUsage = rule.getField("RULE_MATCH_ATTRIBUTE_USAGE").getInt(null);
        Method addRule = rules.getMethod("addRule", AudioAttributes.class, int.class);
        int[] usages = {
                AudioAttributes.USAGE_MEDIA,
                AudioAttributes.USAGE_GAME,
                AudioAttributes.USAGE_UNKNOWN,
                AudioAttributes.USAGE_ASSISTANT,
        };
        for (int usage : usages) {
            AudioAttributes attr = new AudioAttributes.Builder().setUsage(usage).build();
            addRule.invoke(criteria, attr, matchUsage);
        }
        return registerPolicyMix(context, build(criteria));
    }

    // Tier 3: Direct REMOTE_SUBMIX fallback when AudioPolicy registration is restricted.
    private AudioRecord submix(Context context) {
        AudioRecord.Builder builder = new AudioRecord.Builder()
                .setAudioSource(MediaRecorder.AudioSource.REMOTE_SUBMIX)
                .setAudioFormat(new AudioFormat.Builder().setSampleRate(RATE)
                        .setEncoding(AudioFormat.ENCODING_PCM_16BIT)
                        .setChannelMask(AudioFormat.CHANNEL_IN_STEREO).build())
                .setBufferSizeInBytes(Math.max(19200, AudioRecord.getMinBufferSize(RATE,
                        AudioFormat.CHANNEL_IN_STEREO, AudioFormat.ENCODING_PCM_16BIT) * 2));
        if (Build.VERSION.SDK_INT >= 31) builder.setContext(context);
        return builder.build();
    }

    private void release() {
        try {
            if (recorder != null) {
                recorder.release();
                recorder = null;
            }
        } catch (Exception | LinkageError ignored) {
            recorder = null;
        }
        try {
            if (policy != null && manager != null) {
                Method unregister = AudioManager.class.getMethod("unregisterAudioPolicy", policy.getClass());
                unregister.invoke(manager, policy);
                policy = null;
            }
        } catch (Exception | LinkageError ignored) {
            policy = null;
        }
    }

    private void start(AudioRecord input) throws Exception {
        recorder = input;
        if (input == null || input.getState() != AudioRecord.STATE_INITIALIZED
                || input.getSampleRate() != RATE || input.getChannelCount() != 2
                || input.getAudioSource() != MediaRecorder.AudioSource.REMOTE_SUBMIX) {
            String details = input == null ? "null" : ("state=" + input.getState()
                    + " rate=" + input.getSampleRate()
                    + " ch=" + input.getChannelCount()
                    + " src=" + input.getAudioSource());
            throw new IOException("invalid remote submix (" + details + ")");
        }
        input.startRecording();
        if (input.getRecordingState() != AudioRecord.RECORDSTATE_RECORDING)
            throw new IOException("recording denied (uid=" + Process.myUid() + ")");
    }

    private void run(Context context) throws Exception {
        FileOutputStream output = new FileOutputStream(FileDescriptor.out);
        try {
            int route = 1;
            try {
                start(allPlayers(context));
            } catch (Exception | LinkageError tier1) {
                System.err.println("AudioPolicy allPlayers failed: " + tier1);
                tier1.printStackTrace(System.err);
                release();
                try {
                    start(mediaPlayers(context));
                } catch (Exception | LinkageError tier2) {
                    System.err.println("AudioPolicy mediaPlayers failed: " + tier2);
                    tier2.printStackTrace(System.err);
                    release();
                    start(submix(context));
                    route = 2;
                }
            }
            SystemLink.start(context);
            Process.setThreadPriority(Process.THREAD_PRIORITY_AUDIO);
            output.write(route);
            byte[] frame = new byte[1920];
            for (;;) {
                int n = recorder.read(frame, 0, frame.length, AudioRecord.READ_BLOCKING);
                if (n <= 0 || n % 4 != 0) throw new IOException("AudioRecord.read=" + n);
                output.write(frame, 0, n);
            }
        } finally {
            release();
        }
    }

    public static void main(String[] args) throws Exception {
        new Playback().run(shellContext());
    }
}
