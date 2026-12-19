# LumaPod

[English](README.md) | **简体中文**

![LumaPod — AirPlay 2 音频转发与 HomePod 顶屏氛围灯](assets/banner.jpg)

LumaPod 是一个轻量级工具，用于将系统全部音频通过 AirPlay 2 发送到 HomePod，并实时控制 HomePod 顶屏氛围灯（Sound Glow）。

项目采用 **「Go 通用跨平台核心引擎 + 各平台原生轻量外壳」** 架构，已有 Windows 托盘版、[Android 统一客户端（自动适配免 Root / Magisk 模式）](platforms/android-app/README.zh-CN.md)和 [Android Magisk 系统模块](platforms/android-magisk-module/README.zh-CN.md)。

## 架构概览

```text
LumaPod/
├── core/                        # 跨平台通用核心引擎 (Go module: lumapod/core)
│   ├── api/                     # 统一控制器 LumaController（状态快照、配置持久化、16套预设、6种灯效、自动重连上次设备、手动IP管理）
│   ├── bridge/
│   │   ├── capi/                # C-ABI 静态/动态库导出
│   │   └── mobile/              # gomobile 兼容封装 + 外部 PCM 推流
│   └── engine/                  # AirPlay 2 / RAOP / HAP / SRP / ALAC / PTP / mDNS / WASAPI / CoreAudio / ExternalSource / Lamp
├── platforms/
│   ├── windows/                 # Windows 原生 Win32/WinRT 轻量托盘应用（纯 Go，零 CGO，单文件 exe）
│   │   ├── cmd/lumapod/         # 入口与单实例互斥锁
│   │   ├── tray/                # 高 DPI 托盘图标、分级菜单、音量滑块、电源唤醒监听
│   │   ├── internal/fluent/     # 菜单与音量浮窗共用的系统主题、DPI 与绘制逻辑
│   │   ├── volume/              # Windows 音量键、系统音量与 HomePod 联动
│   │   ├── osd/                 # 音量浮窗
│   │   ├── dialogs/             # 原生 Win32 弹窗（添加 IP、系统调色盘、图片选择、PIN/密码）
│   │   ├── media/               # WinRT SMTC、播放器识别与专辑封面补全
│   │   ├── autostart/           # HKCU\...\Run 开机自启
│   │   ├── assets/              # Windows 独立应用图标（lumapod.ico，含 16/32/48/64/256 px）
│   │   └── installer/           # NSIS 轻量安装与卸载脚本（可选构建）
│   ├── android-app/             # Android 统一客户端（Material Design 3，手机/平板/Android TV，自动适配 Magisk 与免 Root）
│   │   ├── app/                 # Kotlin + Jetpack Compose 应用、Magisk 底层采集助手、AudioPlaybackCapture 与封面监听
│   │   └── engine/              # 免 Root 内置 Go 核心引擎，复用 core/api 和 ExternalSource（四架构免 CGO 编译）
│   └── android-magisk-module/   # Android Magisk 系统模块（内置统一 Android APK）
│       ├── daemon/              # Go 常驻服务 lumapodd，复用 core/api 和 ExternalSource
│       ├── module/              # Magisk 安装、启动、操作及卸载脚本
│       └── tests/               # 实机音频测试源
└── scripts/
    ├── build-windows.ps1        # Windows 一键构建脚本
    ├── build-android-app.ps1    # Android 统一 APK 一键构建脚本
    └── build-android-module.ps1 # Android 四架构 Magisk 模块（内嵌统一 APK，另提供 .sh 版）
```

## Windows 版（托盘程序）

- **轻量系统托盘**：常驻任务栏托盘，点击图标即可完成所有操作，无多余主窗口；图标颜色随连接状态变化，菜单自动适配系统深浅色与强调色。
- **全系统音频转发与音量同步**：
  - 将 Windows 全系统音频转发至 HomePod，支持跟随默认输出设备或手动选择音频源，连接时可自动静音本机扬声器并在断开后恢复。
  - 支持在托盘菜单中拖动/滚轮调节音量、静音，也支持与键盘音量键、系统音量条和 HomePod 实体音量双向同步，并在外部调节时显示简洁的音量浮窗。
- **设备发现与手动添加**：自动发现局域网内的 HomePod、HomePod mini 及立体声对；支持手动添加 IP 地址与管理已保存设备，需要时自动弹出 AirPlay 密码或配对码输入框。
- **六种顶屏氛围灯模式（Sound Glow）**：
  1. **随系统专辑封面**：自动跟随正在播放的歌曲封面配色，支持主流播放器（Spotify、Apple Music、浏览器、网易云音乐、QQ 音乐、酷狗、酷我、汽水音乐、洛雪音乐、MusicFree、YesPlayMusic、椒盐音乐等），无封面时自动切换为屏幕取色。
  2. **屏幕画面取色**：实时跟随桌面画面主色调同步更新 HomePod 顶屏氛围灯（仅在本地处理，不保存或上传截图）。
  3. **16 套预设灯效**：极光、潮汐、落日、苔原、奶霜、琥珀、绯焰、樱雾、柚光、松林、薄荷、霜蓝、蓝调、莓夜、霓虹、晨雾。
  4. **自定义调色**：自由选取 3 种颜色实时组合灯效。
  5. **导入自定义图片**：支持导入 JPG、PNG、BMP、GIF、WebP 图片作为顶屏灯效。
  6. **关闭灯效**：关闭顶屏灯光的同时保持音频播放。
- **开机自启与自动重连**：支持开机自动启动，并在启动后自动重连上次使用的 HomePod。

## Android 版（Magisk 模块 / 免 Root 统一客户端）

- **Magisk 系统服务模式（Android 9+）**：在 Magisk 中安装 `dist/android-magisk-module/LumaPod-Magisk.zip` 并重启，应用会自动连接后台 `lumapodd` 服务。通过系统 AudioPolicy 接管全系统混音，支持遥控器/系统媒体音量双向联动、16 套顶屏预设、自定义三色、自定义图片、专辑封面与每 5 秒跟随画面取色（支持受保护视频层）、关灯以及开机/休眠唤醒重连。按返回键退出界面后持续播放。详见 [Magisk 模块说明](platforms/android-magisk-module/README.zh-CN.md)。
- **免 Root 模式（Android 10+）**：直接安装 `dist/android-app/LumaPod-Android.apk`，通过内置 Go 核心与官方 `AudioPlaybackCapture` 转发媒体与游戏音频。首次连接时会分别询问是否开启专辑封面读取、是否使用音量键控制HomePod音量，点「确定」后进入对应的系统设置。开启「开机自启并重连上次设备」并允许「显示在其他应用上层」后，开机重连成功时会请求采集授权。若系统拦截弹窗，可点通知直接授权。详见 [Android 客户端说明](platforms/android-app/README.zh-CN.md)。
- **功能与 Windows 版本一致**：详见 Windows 版本主要功能

## Windows 构建

需要 Go 1.26 或更高版本：

```powershell
# 构建便携单文件版（dist\windows\LumaPod-Portable.exe）
.\scripts\build-windows.ps1

# 同时构建安装程序（dist\windows\LumaPod-Setup.exe，需要 NSIS 3.x）
.\scripts\build-windows.ps1 -Installer
```

默认生成免安装的便携版 `LumaPod-Portable.exe`；附加 `-Installer` 参数可额外生成安装包 `LumaPod-Setup.exe`（支持为所有用户或当前用户安装，卸载时可选择是否清理配置与日志）。

## Android 构建

需要 Go 1.26+、JDK 17、Android SDK Platform 34（构建 Magisk 模块还需 Build Tools 34.0.0）以及 Gradle 8.7+。若已配置环境变量 `ANDROID_HOME`、`JAVA_HOME` 且 `gradle` 在 `PATH` 中，可省略路径参数：

```powershell
# 构建独立 Android 客户端 APK（dist\android-app\LumaPod-Android.apk）
.\scripts\build-android-app.ps1 -Sdk 'C:\path\to\android-sdk' -Jdk 'C:\path\to\jdk-17' -Gradle 'C:\path\to\gradle.bat'

# 构建 Android Magisk 模块 ZIP（dist\android-magisk-module\LumaPod-Magisk.zip，同时生成并内嵌统一 APK）
.\scripts\build-android-module.ps1 -Sdk 'C:\path\to\android-sdk' -Jdk 'C:\path\to\jdk-17' -Gradle 'C:\path\to\gradle.bat'
```

macOS / Linux 可使用 Bash 脚本一键构建 Magisk 模块及统一 APK：

```bash
./scripts/build-android-module.sh --sdk /path/to/android-sdk --jdk /path/to/jdk-17
```

更多参数（如自定义签名证书、指定架构等）详见 [Android 客户端说明](platforms/android-app/README.zh-CN.md) 与 [Magisk 模块说明](platforms/android-magisk-module/README.zh-CN.md)。

## 许可说明

本项目核心协议与音频引擎基于 `saundo` 演化重构，采用 **GPL-3.0-only** 许可；完整许可、修改声明与第三方开源项目归属见 [LICENSE](LICENSE)、[NOTICE](NOTICE) 与 [THIRD-PARTY-NOTICES.md](THIRD-PARTY-NOTICES.md)。
