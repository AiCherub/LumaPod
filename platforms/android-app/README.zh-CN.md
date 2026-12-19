# LumaPod · Android 统一客户端（自动适配 Magisk / 免 Root）

[English](README.md) | **简体中文**

面向 **Android 手机、平板、投影仪与 Android TV** 的统一客户端（`com.lumapod`），采用 **Jetpack Compose + Material Design 3** 构建，启动时自动检测运行环境：

- **Magisk 系统服务模式（Android 9+）**：检测到 Magisk 模块的后台服务 `lumapodd`（`@local.lumapod.control`，校验对端 UID 为 0）时，自动切换为系统服务控制模式——点击即可通过底层 AudioPolicy 转发全系统音频、双向联动遥控器/系统媒体音量、支持受保护视频层每 5 秒取色与开机/休眠唤醒重连，按返回键关闭界面后继续后台播放，无需任何录音/投屏弹窗或常驻前台通知。
- **免 Root 独立模式（Android 10+）**：在未安装 Magisk 模块或无 Root 权限的设备上，自动启用内置 Go 核心引擎（`liblumapod_engine.so`）与 Android 官方 `AudioPlaybackCapture` 正常运行。

## 主要特性

- **完全免 Root 音频转发（Android 10+ / API 29+）**：
  - 使用 Android 官方 `AudioPlaybackCaptureConfiguration`（通过 `MediaProjection` 授权）捕获 48 kHz 双声道 PCM16 媒体与游戏音频，经私有抽象 Unix 套接字（`SO_PEERCRED` 同 UID 校验）低延迟推送至内置 Go 核心引擎，通过 AirPlay 2 发送至 HomePod。
  - 通过 `connectedDevice` 前台服务发现并连接 HomePod，用户授权后使用 `mediaPlayback | mediaProjection` 转发音频。按返回键退出界面后继续播放，支持通知栏一键断开与开关灯。
- **Material Design 3 自适应界面与全形态交互**：
  - **手机（竖屏）**：Material 3 `TopAppBar` + 底部 `NavigationBar`（设备 / 氛围灯 / 设置）+ 顶部实时 HomePod 顶屏氛围灯预览卡片。
  - **平板 / 横屏**：左侧 `NavigationRail` + 双栏布局（左侧常驻大型 HomePod 实时灯效预览与快捷开关，右侧滚动管理设备、灯效与设置）。
  - **Android TV / 遥控器**：支持 `LEANBACK_LAUNCHER` 桌面入口、高对比度 Material 3 焦点框与缩放动效、方向键自由切换；聚焦音量栏后按左右键每次微调 2%、确认键切换静音；自定义调色槽位支持左右键快捷切色。
  - **动态主题**：支持跟随系统 / 深色 / 浅色切换，Android 12+ 支持 Material You 壁纸动态取色（TV 模式默认极光深色主题）。
- **设备发现与配对**：
  - 同时启用 Android 原生 `NsdManager`（`_airplay._tcp` / `_raop._tcp` + `WifiManager.MulticastLock`）与 Go 核心 mDNS / 单播探测，支持手动添加 IPv4/主机名、端口与密码、移除手动设备，自动弹出安全遮罩（`FLAG_SECURE`）的 AirPlay PIN / 密码框。
  - 配对凭据与密码通过 `AndroidKeyStore`（AES-256-GCM）保护主密钥并加密存储在应用私有目录。
- **全套顶屏氛围灯（Sound Glow）**：
  1. **随系统专辑封面**：通过免 Root 的「通知使用权」（`NotificationListenerService`）读取 Spotify、网易云音乐、QQ 音乐、Apple Music 等系统媒体会话封面；无封面时自动回退为跟随画面取色。
  2. **跟随画面**：复用当前 `MediaProjection` 创建轻量 64×36 内存 `VirtualDisplay`，每 5 秒在内存中采样三主色，不保存或上传任何截图。
  3. **16 套精选预设灯效**：与 Windows / Magisk 版本完全一致（极光、潮汐、落日、苔原等）。
  4. **自定义三色调色**：提供 16 色精选色板 + HSV 滑块 + 遥控器左右键快捷切色。
  5. **导入自定义图片**：通过系统相册选择器导入 JPG / PNG / WebP / GIF，自动标准化尺寸并持久化。
  6. **关闭灯效**：关闭顶屏灯效同时保持音频播放。

## 架构说明

```text
platforms/android-app/
├── go.mod / go.sum                 # Go module: lumapod/android-app (replace lumapod/core => ../../core)
├── engine/                         # 纯 Go 静态引擎入口，编译为 4 架构 jniLibs/<abi>/liblumapod_engine.so
│   ├── main_linux.go               # stdin/stdout JSON-lines 控制通道 + 优雅断开
│   ├── pcm_linux.go                # 抽象 Unix 套接字 + SO_PEERCRED UID 鉴权 PCM16 接收
│   ├── protocol.go                 # 跨平台指令分发、64x36 画面取色、日志尾部读取
│   └── protocol_test.go            # 单元测试
└── app/                            # Gradle + Kotlin + Jetpack Compose Material 3 统一应用
    └── src/main/java/com/lumapod/
        ├── engine/                 # MagiskDaemonBridge, GoEngineBridge, VaultKeyManager, NsdDiscoveryHelper
        ├── magisk/                 # Playback, DisplaySample, SystemLink（供 Magisk lumapodd app_process 调用）
        ├── media/                  # AudioScreenCapturer, LumaNotificationListener
        ├── service/                # LumaServiceHost（双模式自动调度）+ LumaForegroundService（免 Root 模式）
        └── ui/                     # Material 3 主题、HomePod 实时预览、自适应页面与弹窗
```

## 免 Root 开机自动重连

在「设置 → 连接与音频」中使用「开机自启并重连上次设备」。此项沿用原来的「启动后自动连接上次设备」开关，默认开启，升级后保留原设置。

- 成功连接过 HomePod 后，系统开机并首次解锁时，LumaPod 会在后台等待 Wi-Fi 或有线网络就绪（最多 60 秒），随后按原有逻辑查找上次的设备（最多 60 秒）。手动 IP 设备在引擎启动时直接尝试连接。未连接过设备时不自启。
- Android 10+ 首次连接时可按提示允许「显示在其他应用上层」。也可在「设置 → 系统权限与后台 → 开机后自动弹出采集授权」中打开系统设置，选择 LumaPod 并允许。部分系统还需允许「后台弹出界面」。
- 开机重连成功、亮屏解锁后，LumaPod 会尝试直接弹出系统采集授权框。确认后恢复音频转发和按需画面取色。取消后保留连接和灯效，本次开机不再自动弹窗。
- 若系统拦截后台弹窗，点授权提醒或常驻通知的「开启采集」即可直接授权。请允许 LumaPod 发送通知以接收提醒。也可在「设备」页点「开启采集」。
- 关闭开关后，开机不再启动连接服务，手动打开应用也不再自动重连。手动断开只结束当前连接。
- 部分系统需要在系统设置中允许 LumaPod 自启动及后台运行。若曾强行停止应用，请先重新打开一次。

## 免 Root 权限与系统边界

首次点「连接」时，应用会依次询问以下两项可选权限。每项只有点「确定」才会跳转到对应的系统设置。已授权的项目会跳过。直接返回或点「跳过」都能继续连接，之后不会重复询问。

- **专辑封面**：在通知使用权设置中允许「LumaPod 专辑封面读取」，用于获取当前曲目信息和封面。也可以稍后在「设置 → 系统权限与后台」中开启。这项权限与发送通知的权限相互独立。
- **使用音量键控制HomePod音量**：在系统无障碍设置中开启「LumaPod 音量键控制」，返回应用后即可在连接 HomePod 时使用实体音量键调节音量。也可以稍后在「设置 → 连接与音频」中开启。

- **系统音频捕获限制**：Android 官方 `AudioPlaybackCapture` 仅捕获未禁用捕获的应用音频（`allowAudioPlaybackCapture="true"`），受 DRM 保护或显式禁止录制的应用会被系统静音，属于 Android 系统级安全限制。如需底层 `AudioPolicy` 全系统独占转发，请使用仓库中的 [Android 投影仪 Magisk 版](../android-magisk-module/README.zh-CN.md)。
- **采集授权**：每次开始新的系统音频或画面采集会话，都需要在 Android 的「开始录制或投射」确认框中授权。

## 构建

需要 Go 1.26+、JDK 17、Android SDK Platform 34 与 Gradle 8.7+：

```powershell
# 构建四架构（arm64-v8a / armeabi-v7a / x86_64 / x86）Release APK
.\scripts\build-android-app.ps1 -Sdk 'C:\path\to\android-sdk' -Jdk 'C:\path\to\jdk-17' -Gradle 'C:\path\to\gradle.bat'

# 仅构建 x86_64 Debug 包用于 WSA 快速测试
.\scripts\build-android-app.ps1 -Sdk '...' -Jdk '...' -Gradle '...' -BuildType Debug -Abis x86_64
```

产物输出至 `dist/android-app/LumaPod-Android.apk`（附 `.sha256` 校验文件）。
