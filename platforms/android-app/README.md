# LumaPod · Unified Android Client (Auto-Adapting Magisk / Rootless)

**English** | [简体中文](README.zh-CN.md)

A unified client (`com.lumapod`) built with **Jetpack Compose + Material Design 3** for **Android phones, tablets, projectors, and Android TV**. On startup, it automatically detects the runtime environment:

- **Magisk System Service Mode (Android 9+)**: When the Magisk module's background daemon `lumapodd` (`@local.lumapod.control`, verified peer UID `0`) is detected, the app automatically switches to system service control mode—streaming full system audio via low-level `AudioPolicy`, syncing remote/system media volume bidirectionally, sampling screen colors every 5 seconds (including protected video layers where supported), and reconnecting on boot or wake. Pressing Back closes the UI while playback continues in the background, with no recording/casting dialogs or persistent foreground notification.
- **Rootless Standalone Mode (Android 10+)**: On devices without root or without the Magisk module installed, the app runs standalone using the embedded Go core engine (`liblumapod_engine.so`) and Android's official `AudioPlaybackCapture` API.

## Key Features

- **Completely Rootless Audio Forwarding (Android 10+ / API 29+)**:
  - Uses Android's official `AudioPlaybackCaptureConfiguration` (authorized via `MediaProjection`) to capture 48 kHz stereo PCM16 media and game audio and stream it at low latency over a private abstract Unix domain socket (verified via `SO_PEERCRED` same-UID check) to the embedded Go core engine for AirPlay 2 output to HomePod.
  - Uses a `connectedDevice` foreground service to discover and connect to HomePod, then transitions to `mediaPlayback | mediaProjection` once authorized to forward audio. Continues playing in the background after pressing Back, with one-tap disconnect and light toggle controls in the notification shade.
- **Material Design 3 Adaptive UI & Multi-Form-Factor Controls**:
  - **Phone (Portrait)**: Material 3 `TopAppBar` + bottom `NavigationBar` (Devices / Ambient Light / Settings) + live HomePod top display preview card.
  - **Tablet / Landscape**: Left `NavigationRail` + two-pane layout (persistent large live HomePod light preview and quick controls on the left; scrollable device, light, and settings management on the right).
  - **Android TV / Remote Control**: Supports `LEANBACK_LAUNCHER`, high-contrast Material 3 focus rings and scale animations, and full D-pad navigation. When the volume bar is focused, Left/Right adjusts volume in 2% steps and Center/OK toggles mute; custom color slots also support Left/Right quick cycling.
  - **Dynamic Theming**: Follow System / Dark / Light modes, plus Material You dynamic wallpaper color on Android 12+ (TV mode defaults to the Aurora dark theme).
- **Device Discovery & Pairing**:
  - Combines native Android `NsdManager` (`_airplay._tcp` / `_raop._tcp` with `WifiManager.MulticastLock`) and Go core mDNS / unicast probing. Supports manually adding IPv4/hostname, port, and password, removing manual devices, and prompting with a `FLAG_SECURE` dialog for AirPlay PINs or passwords.
  - Pairing credentials and passwords are encrypted in app-private storage using a master key protected by `AndroidKeyStore` (AES-256-GCM).
- **Complete Top Display Ambient Light (Sound Glow)**:
  1. **Follow System Album Artwork**: Uses rootless Notification Access (`NotificationListenerService`) to read active media session covers from Spotify, NetEase Cloud Music, QQ Music, Apple Music, and other players; falls back automatically to screen color sampling when no cover is available.
  2. **Follow Screen**: Reuses the active `MediaProjection` to create a lightweight 64 × 36 in-memory `VirtualDisplay`, sampling three dominant colors every 5 seconds in memory without saving or uploading screenshots.
  3. **16 Curated Presets**: Matches the Windows and Magisk editions (Aurora, Tide, Sunset, Tundra, Cream, Amber, Crimson, Sakura, Yuzu, Pine, Mint, Frost, Blues, Berry, Neon, Mist).
  4. **Custom 3-Color Palette**: Offers a 16-color quick palette, HSV sliders, and D-pad Left/Right quick switching.
  5. **Import Custom Image**: Uses the system photo picker for JPG, PNG, WebP, and GIF images, automatically normalizing dimensions and persisting the selection.
  6. **Light Off**: Turns off the top display light while keeping audio playback running.

## Architecture

```text
platforms/android-app/
├── go.mod / go.sum                 # Go module: lumapod/android-app (replace lumapod/core => ../../core)
├── engine/                         # Pure-Go static engine compiled to 4-ABI jniLibs/<abi>/liblumapod_engine.so
│   ├── main_linux.go               # stdin/stdout JSON-lines control channel + graceful disconnect
│   ├── pcm_linux.go                # Abstract Unix socket + SO_PEERCRED UID-verified PCM16 receiver
│   ├── protocol.go                 # Cross-platform command dispatch, 64x36 screen sampling, log tailing
│   └── protocol_test.go            # Unit tests
└── app/                            # Gradle + Kotlin + Jetpack Compose Material 3 unified app
    └── src/main/java/com/lumapod/
        ├── engine/                 # MagiskDaemonBridge, GoEngineBridge, VaultKeyManager, NsdDiscoveryHelper
        ├── magisk/                 # Playback, DisplaySample, SystemLink (invoked by Magisk lumapodd via app_process)
        ├── media/                  # AudioScreenCapturer, LumaNotificationListener
        ├── service/                # LumaServiceHost (dual-mode dispatcher) + LumaForegroundService (rootless mode)
        └── ui/                     # Material 3 theme, live HomePod preview, adaptive screens & dialogs
```

## Rootless Auto-Reconnect on Boot

Configure **Start on boot and reconnect last device** under **Settings → Connection & Audio**. This option replaces the earlier "Auto-connect last device on startup" toggle, is enabled by default, and preserves existing settings across upgrades.

- After at least one successful HomePod connection, on device boot and first unlock, LumaPod waits in the background for Wi-Fi or Ethernet connectivity (up to 60 seconds), then searches for the last connected device (up to 60 seconds). Manual IP devices connect directly once the engine starts. If no device has ever been connected, auto-start does not trigger.
- On Android 10+, allow **Display over other apps** when prompted on first connection (or via **Settings → System Permissions & Background → Prompt capture permission automatically after boot**). Some OEM ROMs also require enabling **Display pop-up windows while running in the background**.
- Once boot reconnection succeeds and the screen is unlocked, LumaPod attempts to present the system capture consent dialog directly. Confirming restores audio forwarding and on-demand screen color sampling; canceling keeps the connection and ambient light active without re-prompting for the rest of that boot.
- If the OS blocks background pop-ups, tap the prompt notification or **Start Capture** on the persistent notification (ensure notifications are allowed for LumaPod), or tap **Start Capture** on the Devices tab.
- When disabled, LumaPod neither starts on boot nor auto-reconnects on manual launch. Manually disconnecting only ends the current session.
- Some OEM devices require allowing auto-start and unrestricted background execution in system settings. If the app was force-stopped, open it once manually to restore boot receivers.

## Rootless Permissions & System Boundaries

On the first tap of **Connect**, the app asks sequentially for two optional permissions. Each only opens system settings if you tap **OK**; already-granted permissions are skipped. Pressing Back or **Skip** continues connecting without asking again:

- **Album Artwork**: Grant Notification Access to **LumaPod Album Artwork Reader** to read track metadata and covers (also configurable later under **Settings → System Permissions & Background**). This permission is separate from posting notifications.
- **Volume Key Control for HomePod**: Enable **LumaPod Volume Key Control** in Accessibility Settings to control HomePod volume with physical volume buttons while connected (also configurable later under **Settings → Connection & Audio**).

Additional Android platform limits:

- **Audio Capture Restrictions**: Android's official `AudioPlaybackCapture` only captures audio from apps that permit playback capture (`allowAudioPlaybackCapture="true"`). DRM-protected streams or apps that explicitly opt out are muted by the OS as a platform security policy. For exclusive full-system forwarding via low-level `AudioPolicy`, see the [Android Magisk System Module](../android-magisk-module/README.md).
- **Capture Consent**: Android requires confirming the system "Start recording or casting" dialog for each new audio or screen capture session.

## Building

Requires Go 1.26+, JDK 17, Android SDK Platform 34, and Gradle 8.7+:

```powershell
# Build 4-ABI (arm64-v8a / armeabi-v7a / x86_64 / x86) Release APK
.\scripts\build-android-app.ps1 -Sdk 'C:\path\to\android-sdk' -Jdk 'C:\path\to\jdk-17' -Gradle 'C:\path\to\gradle.bat'

# Build x86_64 Debug APK only (e.g. for fast WSA testing)
.\scripts\build-android-app.ps1 -Sdk '...' -Jdk '...' -Gradle '...' -BuildType Debug -Abis x86_64
```

Outputs are written to `dist/android-app/LumaPod-Android.apk` along with its `.sha256` checksum file.
