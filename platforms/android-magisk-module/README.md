# LumaPod · Android Magisk System Module

**English** | [简体中文](README.zh-CN.md)

## Usage

1. In Magisk, open **Modules → Install from storage**, select `dist/android-magisk-module/LumaPod-Magisk.zip`, and reboot. The module bundles the unified Material Design 3 client APK (`com.lumapod`), which automatically detects and connects to the background `lumapodd` system service on launch.
2. Open **LumaPod** from your app launcher. If a TV or projector launcher hides system apps, open it using the **Action** button on the LumaPod entry in Magisk.
3. Make sure your Android device and HomePod are on the same LAN. Tap a discovered speaker to connect (no recording or screen-cast consent dialogs are needed in Magisk mode). If a speaker does not appear, rescan or enter its IPv4 address / hostname, port (default `7000`), optional name, and password manually. Enter any PIN or AirPlay password when prompted.
4. Once the top card shows system audio forwarding is active, press Back to leave the UI—`lumapodd` keeps the audio route running in the background. Physical remote or device volume up/down and mute keys automatically sync with HomePod. Disconnect before switching speakers; disconnecting releases the loopback route and restores local audio output.
5. On the **Ambient Light** tab, switch between Follow Album Artwork, Follow Screen, 16 presets, custom 3-color palettes, custom images, or Light Off. Granting Notification Access syncs music player album artwork and automatically falls back to 5-second background screen color sampling when no cover is present.
6. Auto-reconnect on boot and wake from sleep is enabled by default and remembers the last speaker that successfully entered streaming state (with a 2-minute discovery window). Manually disconnecting ends only the current playback session; disable auto-reconnect in **Settings** if you prefer staying on local speakers after reboot or wake.

## Screen Color Sampling & Volume Sync

- **Follow Screen** is off by default and remembers your choice. When enabled, it samples immediately after connecting and every 5 seconds thereafter, extracting three dominant colors from the full display while ignoring black letterboxing bars. If the frame is too dark or cannot be sampled, the current palette is retained, and identical colors are not re-sent. Switching to a preset, custom color, or Light Off stops sampling; turning Follow Screen off restores the previous manual palette. Turning the light off and back on while Follow Screen is enabled resumes sampling.
- The primary sampling path asks the system compositor for a 64 × 36 thumbnail frame. Firmware lacking that interface falls back to an in-memory pipe from `screencap`. Sampling stays entirely in memory—only the generated color-block image is sent to HomePod, and neither screenshots nor live colors are written to config files. Protected surfaces, external HDMI inputs, and certain hardware video overlays may not be readable.
- Each connection initializes from the Android system media volume, mapped from the device's actual step range to 0–100% (for example, 6/50 maps to 12%, muted maps to 0%). Media volume is polled every 100 ms while connected. Changes made in the app or reported by the speaker sync back to Android (with minor rounding differences between system steps and speaker percentages). Disconnecting stops syncing while keeping the current system volume. On fixed-volume firmware or HDMI-CEC setups where volume keys control an external amplifier directly, you can still use the in-app volume controls.

## How It Works & Boundaries

- `module/service.sh` waits for Android boot completion during Magisk `late_start`, verifies the system APK (`/system/app/LumaPod/LumaPod.apk`) and primary user package UID (`com.lumapod`), acquires a lock, and launches a single `lumapodd` instance. The app communicates with the daemon over the local abstract Unix socket `@local.lumapod.control`, with mutual peer UID verification (daemon verifies `APP_UID`, app verifies `UID == 0`). No HTTP or TCP control ports are opened.
- `daemon/` directly reuses `core/api.Controller`, `capture.ExternalSource`, and LumaPod's AirPlay 2, PTP, pairing, mDNS, and ambient-light implementations. When connected, the daemon spawns `com.lumapod.magisk.Playback` (audio & volume sync, running as Android `shell`) and `com.lumapod.magisk.DisplaySample` (screen sampling, running as `root`) from the APK via `app_process`. No capture processes run while disconnected, and no audio is saved. Disconnecting, takeover by another sender, read errors, or timeouts cleanly release the route.
- Audio capture prefers an exclusive loopback-only `AudioPolicy` player mix covering apps routed through Android's playback mixer, which depends on firmware support for `r_submix`, shell audio permissions, and compatible system APIs. If the policy API is unavailable, it falls back to [REMOTE_SUBMIX](https://developer.android.com/reference/android/media/MediaRecorder.AudioSource#REMOTE_SUBMIX) and notifies the UI that some audio may remain audible locally. If both paths fail, forwarding stops—there is no microphone fallback.
- External HDMI inputs, Dolby/DTS passthrough, and protected or mixer-bypassing audio tracks cannot be guaranteed. AirPlay and HomePod introduce playback buffering latency, and the module does not alter video timelines; verify audio feel, lip-sync, and light appearance directly on your target hardware.
- Targets the primary user (`user 0`) on Android 9+ (verified on Android 13 `OBE_C3D`, 32-bit ARM, Magisk 31.1, SELinux Permissive). OEM permissions and SELinux policies vary across devices; the module does not modify SELinux mode.

## Building

Requires Windows PowerShell, Go 1.26+, JDK 17, Android SDK Platform 34, Build Tools 34.0.0, and Gradle 8.7+ (a bash script `scripts/build-android-module.sh` is also provided for macOS/Linux). Run from the repository root (paths can be omitted if `JAVA_HOME`, `ANDROID_HOME`, and `gradle` are already configured):

```powershell
.\scripts\build-android-module.ps1 -Jdk 'C:\tools\jdk-17' -Sdk 'C:\tools\android-sdk' -Gradle 'C:\tools\gradle\bin\gradle.bat'
```

- Outputs the flashable `LumaPod-Magisk.zip` and `LumaPod-Magisk.zip.sha256` under `dist/android-magisk-module/`, with the unified client APK embedded inside the archive.
- `lumapodd` is compiled as a static Linux ELF binary for `armeabi-v7a`, `arm64-v8a`, `x86`, and `x86_64`, and the installer selects the matching binary based on `ro.product.cpu.abi`. The Magisk credential backend is compiled only under the `lumapod_magisk` build tag.
- On the first build, a signing keystore (`lumapod.p12`) and random password file (`lumapod.p12.pass`) are generated in `~/.android`. Back them up and keep them private—neither is packaged into the ZIP. You can also supply your own keystore via `-KeyStore` and `LUMAPOD_STORE_PASS`, or reuse an existing APK via `-Apk`. Keep the same signing key across upgrades so installing a new module ZIP and rebooting upgrades seamlessly.
- See [LICENSE](../../LICENSE), [NOTICE](../../NOTICE), and [THIRD-PARTY-NOTICES.md](../../THIRD-PARTY-NOTICES.md) for license terms, upstream notices, and third-party attributions.

## Verification & Troubleshooting

```powershell
Push-Location platforms/android-magisk-module
go test ./...
Pop-Location
adb shell pm path com.lumapod
adb shell am start -n com.lumapod/.ui.MainActivity
```

With root ADB, you can run read-only diagnostics:

```powershell
adb shell /data/adb/modules/lumapod/lumapodd ctl
adb shell tail -n 30 /data/adb/lumapod/service.log
adb shell tail -n 30 /data/adb/lumapod/connection.log
```

- `phase=streaming` indicates an active speaker session. Check `captureRunning`, `route`, and increasing `frames` across two consecutive queries. `policy` denotes the standard dynamic mix; `submix` denotes compatibility mode. `signalFrames` counts 10 ms blocks with non-silent signal and does not measure speaker acoustic output time.
- When `lightMode=screen`, `screenSamples` increments every 5 seconds and `screenColors` shows the latest valid palette. `volumeLinked` confirms media volume reading is active, with `systemVolume` (Android percentage) and `activeVolume` (HomePod percentage). The test helpers are not packaged into the APK: `tests/SystemLinkCheck.java` inspects media volume and sampling latency, and `tests/PlaybackCheck.java` exercises usages `1`, `13`, `5`, and `4` (media, system cues, notifications, and alarms).
- Configuration, logs, AES-GCM credential ciphertexts, and separate key files live in root-only `/data/adb/lumapod/`. Processes with root access can read these files—do not share this directory. Disabling the module and rebooting preserves configuration while removing the mount; uninstalling the module and rebooting deletes both configuration and pairing data.
