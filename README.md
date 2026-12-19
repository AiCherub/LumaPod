# LumaPod

**English** | [简体中文](README.zh-CN.md)

![LumaPod — AirPlay 2 Audio & HomePod Sound Glow](assets/banner.jpg)

LumaPod is a lightweight utility for streaming full system audio to HomePod over AirPlay 2 and controlling the HomePod top display ambient light (**Sound Glow**) in real time.

Built around a **shared cross-platform Go core engine + thin native platform shells** architecture, LumaPod currently ships with a Windows tray app, a [unified Android client (auto-adapting between Rootless and Magisk modes)](platforms/android-app/README.md), and an [Android Magisk system module](platforms/android-magisk-module/README.md).

## Architecture Overview

```text
LumaPod/
├── core/                        # Shared cross-platform core engine (Go module: lumapod/core)
│   ├── api/                     # Unified LumaController (state snapshots, persistent config, 16 presets, 6 light modes, auto-reconnect, manual IP management)
│   ├── bridge/
│   │   ├── capi/                # C-ABI static/shared library exports
│   │   └── mobile/              # gomobile-compatible wrapper + external PCM audio push
│   └── engine/                  # AirPlay 2 / RAOP / HAP / SRP / ALAC / PTP / mDNS / WASAPI / CoreAudio / ExternalSource / Lamp
├── platforms/
│   ├── windows/                 # Native Win32/WinRT lightweight tray app (pure Go, zero CGO, single-file .exe)
│   │   ├── cmd/lumapod/         # Entry point and single-instance mutex
│   │   ├── tray/                # High-DPI tray icon, structured menu, volume slider, power wake listener
│   │   ├── internal/fluent/     # Shared system theme, DPI, and rendering helpers for menu and volume OSD
│   │   ├── volume/              # Windows volume keys, system volume, and HomePod sync
│   │   ├── osd/                 # Floating volume OSD overlay
│   │   ├── dialogs/             # Native Win32 dialogs (add IP, color picker, image picker, PIN/password)
│   │   ├── media/               # WinRT SMTC, desktop player detection, and album artwork completion
│   │   ├── autostart/           # HKCU\...\Run startup registration
│   │   ├── assets/              # Standalone Windows application icon (lumapod.ico: 16/32/48/64/256 px)
│   │   └── installer/           # Lightweight NSIS installer & uninstaller script (optional build)
│   ├── android-app/             # Unified Android client (Material Design 3; phone/tablet/Android TV; auto-adapts Magisk & Rootless)
│   │   ├── app/                 # Kotlin + Jetpack Compose app, Magisk low-level capture helpers, AudioPlaybackCapture & artwork listener
│   │   └── engine/              # Embedded Go core engine for rootless mode reusing core/api and ExternalSource (4 ABIs, zero CGO)
│   └── android-magisk-module/   # Android Magisk system module (bundles the unified Android APK)
│       ├── daemon/              # Resident Go service lumapodd reusing core/api and ExternalSource
│       ├── module/              # Magisk install, boot, action, and uninstall scripts
│       └── tests/               # On-device audio verification utilities
└── scripts/
    ├── build-windows.ps1        # One-click Windows build script
    ├── build-android-app.ps1    # One-click unified Android APK build script
    └── build-android-module.ps1 # 4-ABI Android Magisk module build script (embeds unified APK; .sh variant also included)
```

## Windows (Tray App)

- **Lightweight System Tray App**: Lives quietly in the taskbar tray with no unnecessary main window; the tray icon reflects connection status and the menu adapts to the Windows light/dark theme and accent color.
- **Full-System Audio & Volume Sync**:
  - Streams full Windows system audio to HomePod, automatically following the default output device or letting you choose a specific audio source, with optional automatic muting of local speakers while connected.
  - Adjust volume or mute directly from the tray menu, or sync bidirectionally with keyboard volume keys, the Windows volume bar, and HomePod touch controls (with a brief floating volume OSD when adjusted externally).
- **Device Discovery & Manual IP**: Automatically discovers HomePod, HomePod mini, and Stereo Pairs on the local network; supports manually adding and managing devices by IP, with automatic prompts for AirPlay passwords or pairing PINs.
- **Six Top Display Ambient Light Modes (Sound Glow)**:
  1. **Follow Album Artwork**: Matches the light to the currently playing track across major players (Spotify, Apple Music, browsers, NetEase Cloud Music, QQ Music, Kugou, Kuwo, Soda Music, LX Music, MusicFree, YesPlayMusic, Salt Player, etc.), falling back to screen colors when no cover is available.
  2. **Screen Color Sampling**: Continuously adapts the HomePod top display to your desktop colors (processed locally—no screenshots are saved or uploaded).
  3. **16 Preset Themes**: Aurora, Tide, Sunset, Tundra, Cream, Amber, Crimson, Sakura, Yuzu, Pine, Mint, Frost, Blues, Berry, Neon, and Mist.
  4. **Custom Colors**: Pick any 3 colors in real time.
  5. **Custom Image**: Import JPG, PNG, BMP, GIF, or WebP images for the top display.
  6. **Light Off**: Turns off the top display light while keeping audio streaming active.
- **Launch at Startup & Auto-Reconnect**: Optionally start with Windows and automatically reconnect to the last used HomePod.

## Android (Unified Magisk Module / Rootless Client)

- **Magisk System Service Mode (Android 9+)**: Install `dist/android-magisk-module/LumaPod-Magisk.zip` in Magisk and reboot. The app automatically connects to the background `lumapodd` service, routing the full system audio mix via Android `AudioPolicy` with bidirectional remote/system media volume sync, 16 top-display presets, custom 3-color palettes, custom images, album artwork + 5-second screen color sampling (including protected video layers where supported), light off, and auto-reconnect on boot or wake. Pressing Back closes the UI while playback continues in the background. See the [Magisk Module Guide](platforms/android-magisk-module/README.md).
- **Rootless Mode (Android 10+)**: Install `dist/android-app/LumaPod-Android.apk` directly. It uses the embedded Go core and Android's official `AudioPlaybackCapture` API to forward media and game audio. On the first connection, it asks separately whether to enable album artwork access and hardware volume key control for HomePod, opening the corresponding system settings when confirmed. When **Start on boot and reconnect last device** and **Display over other apps** are enabled, it requests capture authorization once boot reconnection succeeds; if the system blocks background prompts, tap the notification to authorize directly. See the [Android Client Guide](platforms/android-app/README.md).
- **Feature Parity with Windows**: Shares the same core features as the Windows edition—see the Windows section above.

## Building for Windows

Requires Go 1.26 or later:

```powershell
# Build standalone portable executable (dist\windows\LumaPod-Portable.exe)
.\scripts\build-windows.ps1

# Also build Windows installer (dist\windows\LumaPod-Setup.exe, requires NSIS 3.x)
.\scripts\build-windows.ps1 -Installer
```

By default this produces the portable executable `LumaPod-Portable.exe`. Passing `-Installer` additionally builds `LumaPod-Setup.exe` (supporting both all-users and current-user installation, with an option to remove settings and logs on uninstall).

## Building for Android

Requires Go 1.26+, JDK 17, Android SDK Platform 34 (plus Build Tools 34.0.0 for the Magisk module), and Gradle 8.7+. Path arguments can be omitted if `ANDROID_HOME`, `JAVA_HOME`, and `gradle` are already configured:

```powershell
# Build standalone unified Android APK (dist\android-app\LumaPod-Android.apk)
.\scripts\build-android-app.ps1 -Sdk 'C:\path\to\android-sdk' -Jdk 'C:\path\to\jdk-17' -Gradle 'C:\path\to\gradle.bat'

# Build Android Magisk module ZIP (dist\android-magisk-module\LumaPod-Magisk.zip, also builds and embeds the unified APK)
.\scripts\build-android-module.ps1 -Sdk 'C:\path\to\android-sdk' -Jdk 'C:\path\to\jdk-17' -Gradle 'C:\path\to\gradle.bat'
```

On macOS / Linux, you can build both the unified APK and Magisk module using the Bash script:

```bash
./scripts/build-android-module.sh --sdk /path/to/android-sdk --jdk /path/to/jdk-17
```

For additional options (such as custom signing keystores or specific ABIs), see the [Android Client Guide](platforms/android-app/README.md) and [Magisk Module Guide](platforms/android-magisk-module/README.md).

## License

LumaPod's core protocol and audio engine evolved from `saundo` and is licensed under **GPL-3.0-only**. See [LICENSE](LICENSE), [NOTICE](NOTICE), and [THIRD-PARTY-NOTICES.md](THIRD-PARTY-NOTICES.md) for full license text, modification notices, and third-party attributions.
