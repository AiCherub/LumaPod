# LumaPod · Android Magisk 系统模块

[English](README.md) | **简体中文**

## 使用

1. 在 Magisk 的「模块 → 从本地安装」中选择 `dist/android-magisk-module/LumaPod-Magisk.zip`，安装后重启。模块已内置统一的 Material Design 3 客户端 APK（`com.lumapod`），启动后会自动检测并连接后台 `lumapodd` 系统服务。
2. 在应用列表打开 **LumaPod**。若 TV / 投影仪桌面过滤系统应用，可以用 Magisk 模块的「操作」按钮打开。
3. 让设备与 HomePod 接入同一局域网。发现设备后点击连接即可（Magisk 模式下无需授予录音或投屏弹窗）。设备未出现时可重新扫描或手动输入 IPv4/主机名、端口（默认 7000）、名称与密码。若音箱要求 PIN 或 AirPlay 密码，请在弹窗输入。
4. 顶部卡片显示「系统音频转发中」后，用返回键关闭界面，后台 `lumapodd` 继续保持音频路由。遥控器或设备原有的音量加减和静音键会自动联动 HomePod。切换音箱前请先断开，断开后系统释放回环，本机恢复播放。
5. 在「氛围灯」页可切换随专辑封面、跟随画面、16 套预设、自定义三色、自定义图片或关灯。授予「通知使用权」后可同步音乐播放器专辑封面，无封面时自动回退为每 5 秒后台画面取色。
6. 默认启用开机与休眠唤醒重连，记住上次成功进入推流状态的设备（发现等待窗口为两分钟）。手动断开只结束本次播放，若希望下次也保持本机播放，请在「设置」中关闭自动重连。

## 跟随画面与音量联动

- 「跟随画面」默认关闭，开启后会记住选择。连接成功后立即取色，随后每 5 秒采样一次。后台从整个画面提取三种主色，忽略黑边。画面过暗或无法取样时保持当前配色，相同颜色不会反复发送。切换到预设、自定义或关灯会停止取样。关闭「跟随画面」恢复先前的手动配色。跟随模式下关灯后再开灯会继续跟随。
- 常规路径由系统合成器生成 64×36 的缩略画面。缺少相应接口的固件会尝试用系统 `screencap` 的内存管道。取样只在投影仪内存中处理，HomePod 收到的是根据主色生成的色块图。截图和实时颜色不会写入配置文件。受保护画面、独立 HDMI 输入和部分硬件视频层可能无法取色。
- 每次连接以系统媒体音量为准，按实际档位范围换算为 0–100%。例如 6/50 档对应 12%，静音对应 0%。连接期间每 100 毫秒读取一次媒体音量。应用内调节或音箱回报的音量变化也会同步回系统，系统档位和音箱百分比之间有取整差异。断开后停止联动，保留系统当前音量。固定音量固件或将按键直接转交外接功放的 HDMI-CEC 模式下，仍可用应用内的音量按钮调节。

## 运行方式与边界

- `module/service.sh` 在 Magisk late_start 阶段等待系统启动并核对系统 APK（`/system/app/LumaPod/LumaPod.apk`）和主用户的包 UID（`com.lumapod`），加锁后启动单个守护进程。客户端通过本机抽象 Unix 套接字 `@local.lumapod.control` 通信，双方核验对端 UID（服务端校验 `APP_UID`，客户端校验 `UID == 0`）。没有开启 HTTP 或 TCP 控制接口。
- `daemon/` 直接复用 `core/api.Controller`、`capture.ExternalSource` 和 LumaPod 的 AirPlay 2、PTP、配对、mDNS 及灯效实现。常驻进程运行在 Magisk 下，连接成功后用 Android Shell 身份通过 `app_process` 启动 APK 内的 `com.lumapod.magisk.Playback`（音频与音量联动）与 root 身份的 `com.lumapod.magisk.DisplaySample`（画面取色）。无音箱连接时不启动采集进程，不保存音频。断开、被其他设备接管、读取失败或超时会释放路由。
- 首选系统 AudioPolicy 的仅回环播放器混音，覆盖进入 Android 播放混音器的应用。依赖固件提供 `r_submix`、Shell 音频权限和兼容的系统接口。策略接口不可用时尝试 [REMOTE_SUBMIX](https://developer.android.com/reference/android/media/MediaRecorder.AudioSource#REMOTE_SUBMIX)，界面会提示部分声音仍在本机播放。两条路径都失败时停止转发。没有麦克风回退。
- HDMI 硬件输入、杜比/DTS 直通、受保护或绕过系统混音的音轨无法保证转发。AirPlay 与音箱有缓冲延迟，模块不修改视频时间轴。设备的实体听感、口型同步和灯效外观需要现场确认。
- 适用于主用户（user 0）。最低 Android 9，实际验证机型为 Android 13 的 OBE_C3D（32 位 ARM、Magisk 31.1、SELinux Permissive）。不同厂商的权限与 SELinux 策略可能影响兼容性，模块不更改 SELinux 模式。

## 构建

使用 Windows PowerShell、Go 1.26+、JDK 17、Android SDK Platform 34、Build Tools 34.0.0 与 Gradle 8.7+。在仓库根目录运行以下命令。已配置 `JAVA_HOME`、`ANDROID_HOME` 和 `gradle` 时可以省略路径。

```powershell
.\scripts\build-android-module.ps1 -Jdk 'C:\tools\jdk-17' -Sdk 'C:\tools\android-sdk' -Gradle 'C:\tools\gradle\bin\gradle.bat'
```

- `dist/android-magisk-module/` 下生成可安装的 `LumaPod-Magisk.zip` 和校验文件 `LumaPod-Magisk.zip.sha256`。统一客户端 APK 已内嵌在 ZIP 中。守护程序由纯 Go 编译成静态 Linux ELF，安装时根据 Android 的 `ro.product.cpu.abi` 从 armeabi-v7a、arm64-v8a、x86 和 x86_64 中选择一个。仅在 `lumapod_magisk` 构建标记下启用 Magisk 凭据后端。统一 APK 同时内置 `com.lumapod.magisk.*` 底层采集入口与免 Root 核心。
- 首次构建会在用户目录 `.android` 中生成 `lumapod.p12` 及随机口令文件 `lumapod.p12.pass`。请妥善保护和备份，两者均不打包。也可用 `-KeyStore` 和 `LUMAPOD_STORE_PASS` 指定自己的签名，或通过 `-Apk` 复用已构建好的统一 APK。升级时沿用原签名，直接安装新模块 ZIP 并重启。
- 许可、上游声明与第三方依赖归属见 [LICENSE](../../LICENSE)、[NOTICE](../../NOTICE) 和 [THIRD-PARTY-NOTICES.md](../../THIRD-PARTY-NOTICES.md)。

## 验证与排错

```powershell
Push-Location platforms/android-magisk-module
go test ./...
Pop-Location
adb shell pm path com.lumapod
adb shell am start -n com.lumapod/.ui.MainActivity
```

已取得 root 的 ADB 可运行以下只读诊断。

```powershell
adb shell /data/adb/modules/lumapod/lumapodd ctl
adb shell tail -n 30 /data/adb/lumapod/service.log
adb shell tail -n 30 /data/adb/lumapod/connection.log
```

`phase=streaming` 表示音箱会话已建立。核对 `captureRunning`、`route` 和连续两次查询的 `frames`。正常动态混音为 `policy`，兼容模式为 `submix`。`signalFrames` 按 10 毫秒块统计有信号的采集帧数，不能用来测量音箱实际出声时间。

当 `lightMode=screen` 时，`screenSamples` 每 5 秒递增，`screenColors` 给出最近的有效结果。`volumeLinked` 表示媒体音量读取成功，`systemVolume` 是系统音量百分比，`activeVolume` 是 HomePod 音量。测试工具不进 APK。`tests/SystemLinkCheck.java` 可读取媒体音量及取样耗时，`tests/PlaybackCheck.java` 使用 1、13、5、4 分别测试媒体、系统提示、通知及闹钟。

配置、诊断、AES-GCM 凭据密文和独立密钥文件存放在仅 root 可访问的 `/data/adb/lumapod/`。具有 root 权限的进程可以读取这些文件。请勿分享该目录。停用模块后重启可保留配置并撤销挂载。卸载模块并重启会同时删除配置及配对信息。
