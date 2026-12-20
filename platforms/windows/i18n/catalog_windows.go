// SPDX-License-Identifier: GPL-3.0-only
//go:build windows

package i18n

import "lumapod/core/api"

// OpenSourceCredit holds localized metadata for an open-source attribution entry.
type OpenSourceCredit struct {
	Author string
	Usage  string
}

// Catalog holds all user-facing strings for the Windows LumaPod application.
type Catalog struct {
	// Startup & top-level messages (cmd/lumapod/main.go)
	AlreadyRunning      string
	ErrLaunchTitle      string
	ErrEngineStartTitle string
	ErrRuntimeTitle     string

	// Tray icon tooltip & status heading (tray/tray_windows.go)
	StatusDisconnected    string
	StatusConnectedFmt    string
	StatusReconnecting    string
	StatusReconnectingFmt string
	StatusConnecting      string
	StatusConnectingFmt   string
	StatusSearchingLast   string
	StatusTakenOverFmt    string

	// Tray menu details & rows (tray/rows_windows.go)
	DetailLocalMuted              string
	DetailLocalMuteErrFmt         string
	DetailLocalSyncPlay           string
	DetailCaptureErrFmt           string
	DetailHintErrFmt              string
	DetailNoDevices               string
	MenuConnectFmt                string
	MenuConnectingFmt             string
	MenuEnterPIN                  string
	MenuEnterPassword             string
	MenuCancelConnect             string
	MenuDisconnectRestore         string
	MenuRescan                    string
	MenuAddManual                 string
	MenuManageManual              string
	MenuRemoveManualFmt           string
	MenuLightAlbum                string
	MenuLightScreen               string
	MenuLightPreset               string
	MenuLightCustomColor          string
	MenuColorSlotFmt              string
	MenuImportImage               string
	MenuUseImportedImage          string
	MenuImportedImageFmt          string
	MenuLightOff                  string
	MenuAudioSettings             string
	MenuAutostart                 string
	MenuAutoConnectLast           string
	MenuAbout                     string
	MenuQuit                      string
	MenuMuteLocalOnConnect        string
	MenuStutterNotify             string
	MenuCaptureDevice             string
	MenuFollowSystemDefaultOutput string
	MenuLatency                   string
	LatencyLow                    string
	LatencyBalanced               string
	LatencyStandard               string
	LatencyStable                 string
	LatencyCustomFmt              string
	MenuLanguage                  string
	MenuLanguageSystem            string
	MenuOpenSoundSettings         string
	MenuSoundGlowGuide            string
	MenuOpenConfigDir             string
	SoundGlowGuideTitle           string
	SoundGlowGuideBody            string
	AlbumDetailWaiting            string
	AlbumDetailUsingCover         string
	AlbumDetailFallbackScreen     string
	AlbumDetailFallbackOnConnect  string
	ScreenDetailOnConnect         string
	ScreenDetailActive            string
	ScreenDetailWaiting           string
	DeviceStereoSuffix            string

	// Tray error dialog titles
	ErrConnectTitle     string
	ErrAddManualTitle   string
	ErrSetColorTitle    string
	ErrImportImageTitle string
	ErrAutostartTitle   string
	ErrSetLatencyTitle  string

	// Stutter notifications (tray/tray_windows.go)
	StutterNotifyTitle   string
	StutterNotifyBodyFmt string

	// Win32 dialogs (dialogs/dialogs_windows.go)
	ImageFilterImages    string
	ImageFilterAll       string
	ImagePickerTitle     string
	AddDeviceTitle       string
	AddDeviceHostLabel   string
	AddDeviceNameLabel   string
	AddDevicePortLabel   string
	AddDevicePassLabel   string
	AddDeviceBtnAdd      string
	BtnOK                string
	BtnCancel            string
	BtnContinue          string
	AddDeviceErrTitle    string
	AddDeviceErrHost     string
	AddDeviceErrPort     string
	PairingPINTitle      string
	PairingPINPromptFmt  string
	PairingPassTitle      string
	PairingPassPromptFmt  string
	LatencyDialogTitle    string
	LatencyDialogPrompt   string
	LatencyDialogErrRange string

	// About dialog (dialogs/about_windows.go & dialogs/projects_windows.go)
	AboutTitle          string
	AboutDevBuild       string
	AboutDescription    string
	AboutAuthorLabel    string
	AboutRepoLabel      string
	AboutBuildTimeLabel string
	AboutLicenseLabel   string
	AboutCopy           string
	AboutCopied         string
	AboutOpenSource     string
	OpenSourceCredits   map[string]OpenSourceCredit

	// Volume OSD (osd/osd_windows.go)
	OSDVolumeTitleFmt string

	// Autostart errors (autostart/autostart.go)
	ErrAutostartOpenRegFmt   string
	ErrAutostartDeleteFmt    string
	ErrAutostartExePathFmt   string
	ErrAutostartCreateRegFmt string
	ErrAutostartWriteFmt     string

	// Media fallback name (media/smtc_windows.go)
	MediaPlayerName string
}

var catalogs = map[string]*Catalog{
	api.LocaleZhHans: {
		AlreadyRunning:      "LumaPod 已在系统托盘中运行。",
		ErrLaunchTitle:      "LumaPod 启动失败",
		ErrEngineStartTitle: "LumaPod 引擎启动失败",
		ErrRuntimeTitle:     "LumaPod 运行出错",

		StatusDisconnected:    "未连接 HomePod",
		StatusConnectedFmt:    "已连接 %s",
		StatusReconnecting:    "正在重新连接…",
		StatusReconnectingFmt: "正在重新连接 %s…",
		StatusConnecting:      "正在连接 HomePod…",
		StatusConnectingFmt:   "正在连接 %s…",
		StatusSearchingLast:   "正在查找上次连接的 HomePod…",
		StatusTakenOverFmt:    "%s 正被其他播放器使用",

		DetailLocalMuted:              "本机扬声器已静音",
		DetailLocalMuteErrFmt:         "本机静音失败：%s",
		DetailLocalSyncPlay:           "本机扬声器同步播放",
		DetailCaptureErrFmt:           "音频采集异常：%s",
		DetailHintErrFmt:              "提示：%s",
		DetailNoDevices:               "暂未发现设备，可扫描或手动添加",
		MenuConnectFmt:                "连接 %s",
		MenuConnectingFmt:             "%s（连接中…）",
		MenuEnterPIN:                  "输入 AirPlay 配对码…",
		MenuEnterPassword:             "输入 AirPlay 密码…",
		MenuCancelConnect:             "取消连接",
		MenuDisconnectRestore:         "断开并恢复本机播放",
		MenuRescan:                    "重新扫描 HomePod",
		MenuAddManual:                 "手动添加 HomePod (IP)…",
		MenuManageManual:              "管理手动设备",
		MenuRemoveManualFmt:           "移除 %s (%s:%d)",
		MenuLightAlbum:                "随系统专辑封面",
		MenuLightScreen:               "屏幕画面取色",
		MenuLightPreset:               "预设灯效",
		MenuLightCustomColor:          "自定义调色",
		MenuColorSlotFmt:              "颜色 %d   %s…",
		MenuImportImage:               "导入自定义图片…",
		MenuUseImportedImage:          "使用已导入图片",
		MenuImportedImageFmt:          "已导入图片 · %s",
		MenuLightOff:                  "关闭灯效",
		MenuAudioSettings:             "音频与设置",
		MenuAutostart:                 "开机自启",
		MenuAutoConnectLast:           "启动后自动连接上次设备",
		MenuAbout:                     "关于此程序",
		MenuQuit:                      "退出 LumaPod",
		MenuMuteLocalOnConnect:        "连接时静音本机扬声器",
		MenuStutterNotify:             "检测到卡顿时弹出通知",
		MenuCaptureDevice:             "采集音频设备",
		MenuFollowSystemDefaultOutput: "跟随系统默认输出",
		MenuLatency:                   "连接延迟",
		LatencyLow:                    "低延迟 (200 ms)",
		LatencyBalanced:               "均衡 (500 ms)",
		LatencyStandard:               "标准 (1.5 s)",
		LatencyStable:                 "稳定 (2 s)",
		LatencyCustomFmt:              "自定义 (%s)…",
		MenuLanguage:                  "语言",
		MenuLanguageSystem:            "跟随系统",
		MenuOpenSoundSettings:         "打开 Windows 声音设置…",
		MenuSoundGlowGuide:            "Sound Glow 设置说明…",
		MenuOpenConfigDir:             "打开配置与日志目录…",
		SoundGlowGuideTitle:           "在「家庭」App 中开启 Sound Glow",
		SoundGlowGuideBody: "要在 HomePod 顶部显示氛围灯效，请先在 iPhone 或 iPad 的「家庭」App 中打开对应 HomePod 的设置，并开启 Sound Glow。\n\n" +
			"支持机型：HomePod mini、HomePod mini 2、HomePod（第 2 代）及支持 Sound Glow 的软件版本。\n\n" +
			"连接后，可使用键盘音量键或托盘菜单中的滑块调节 HomePod 音量。点击滑块左侧的扬声器可静音或恢复音量。",
		AlbumDetailWaiting:           "等待封面，暂用当前调色板",
		AlbumDetailUsingCover:        "正在使用专辑封面",
		AlbumDetailFallbackScreen:    "暂无专辑封面，使用屏幕画面取色",
		AlbumDetailFallbackOnConnect: "无封面时，连接后跟随屏幕",
		ScreenDetailOnConnect:        "连接后每 5 秒从屏幕取色",
		ScreenDetailActive:           "每 5 秒从屏幕取色",
		ScreenDetailWaiting:          "等待屏幕取色，暂用当前调色板",
		DeviceStereoSuffix:           " 立体声对",

		ErrConnectTitle:     "连接失败",
		ErrAddManualTitle:   "手动添加 HomePod 失败",
		ErrSetColorTitle:    "设置颜色失败",
		ErrImportImageTitle: "导入图片失败",
		ErrAutostartTitle:   "开机自启设置失败",
		ErrSetLatencyTitle:  "设置连接延迟失败",

		StutterNotifyTitle:   "检测到音频卡顿",
		StutterNotifyBodyFmt: "当前连接延迟为 %s，可在「音频与设置 → 连接延迟」中选择更高延迟以提升稳定性。",

		ImageFilterImages:    "图片文件",
		ImageFilterAll:       "所有文件",
		ImagePickerTitle:     "选择氛围灯图片",
		AddDeviceTitle:       "手动添加 HomePod (AirPlay 2)",
		AddDeviceHostLabel:   "IP 地址或主机名（必填，例如 192.168.1.50）：",
		AddDeviceNameLabel:   "名称（选填，例如 客厅 HomePod）：",
		AddDevicePortLabel:   "端口（默认 7000）：",
		AddDevicePassLabel:   "AirPlay 密码（选填）：",
		AddDeviceBtnAdd:      "添加",
		BtnOK:                "确定",
		BtnCancel:            "取消",
		BtnContinue:          "继续",
		AddDeviceErrTitle:    "添加 HomePod",
		AddDeviceErrHost:     "请填写 HomePod 的 IP 地址或主机名。",
		AddDeviceErrPort:     "端口必须是 1 到 65535 之间的数字。",
		PairingPINTitle:      "输入 AirPlay 配对码",
		PairingPINPromptFmt:  "请输入 %s 显示的配对码：",
		PairingPassTitle:      "输入 AirPlay 密码",
		PairingPassPromptFmt:  "请输入 %s 的 AirPlay 访问密码：",
		LatencyDialogTitle:    "自定义连接延迟",
		LatencyDialogPrompt:   "请输入连接缓冲延迟（20–2000 毫秒）：",
		LatencyDialogErrRange: "连接延迟必须是 20 到 2000 之间的整数（毫秒）。",

		AboutTitle:          "关于此程序",
		AboutDevBuild:       "开发构建",
		AboutDescription:    "轻量级 HomePod AirPlay 2 音频转发与顶屏氛围灯（Sound Glow）控制工具。纯原生 Windows 托盘应用，支持全系统音频转发、音量联动与实时氛围灯效。",
		AboutAuthorLabel:    "作者信息",
		AboutRepoLabel:      "项目链接",
		AboutBuildTimeLabel: "编译时间",
		AboutLicenseLabel:   "开源协议",
		AboutCopy:           "复制",
		AboutCopied:         "已复制",
		AboutOpenSource:     "开源相关",
		OpenSourceCredits: map[string]OpenSourceCredit{
			"saundo":              {Author: "daikaiyu", Usage: "AirPlay 2 协议与音频引擎的基础"},
			"airplay2-sender-cpp": {Author: "Andreas Wendorf", Usage: "移植配对加密、ALAC 音频封装和发送流程"},
			"pyatv":               {Author: "Pierre Ståhl", Usage: "参考 AirPlay 配对、时间戳换算和音量映射"},
			"AirFlash":            {Author: "Ding-Kyoma 与贡献者", Usage: "移植 WASAPI 系统音频采集和 PTP 时钟同步机制"},
			"now-playing-service": {Author: "Widdit", Usage: "参考桌面音乐播放器的识别方式"},
			"TaskbarLyrics":       {Author: "陈安阳（ANYNC）", Usage: "参考 Windows 媒体会话与曲目 ID 的处理方式"},
			"Go":                  {Author: "The Go Authors", Usage: "为托盘应用和音频引擎提供运行时和标准库"},
			"hashicorp/mdns":      {Author: "HashiCorp / IBM", Usage: "通过 mDNS 发现局域网中的 AirPlay 设备"},
			"miekg/dns":           {Author: "Miek Gieben 与 The Go Authors", Usage: "解析 DNS 消息并通过单播查询设备"},
			"golang.org/x/crypto": {Author: "The Go Authors", Usage: "用于 AirPlay 配对、密钥协商和音频加密"},
			"golang.org/x/image":  {Author: "The Go Authors", Usage: "解码和缩放自定义氛围灯图片"},
			"golang.org/x/net":    {Author: "The Go Authors", Usage: "为设备发现提供 IPv4 和 IPv6 组播支持"},
			"golang.org/x/sys":    {Author: "The Go Authors", Usage: "调用 Windows 系统接口并访问注册表"},
		},

		OSDVolumeTitleFmt: "%s 音量",

		ErrAutostartOpenRegFmt:   "打开启动项注册表失败: %w",
		ErrAutostartDeleteFmt:    "移除开机自启失败: %w",
		ErrAutostartExePathFmt:   "获取程序路径失败: %w",
		ErrAutostartCreateRegFmt: "创建启动项注册表失败: %w",
		ErrAutostartWriteFmt:     "写入开机自启失败: %w",

		MediaPlayerName: "媒体播放器",
	},

	api.LocaleZhHant: {
		AlreadyRunning:      "LumaPod 已在系統匣中執行。",
		ErrLaunchTitle:      "LumaPod 啟動失敗",
		ErrEngineStartTitle: "LumaPod 引擎啟動失敗",
		ErrRuntimeTitle:     "LumaPod 執行發生錯誤",

		StatusDisconnected:    "未連線 HomePod",
		StatusConnectedFmt:    "已連線 %s",
		StatusReconnecting:    "正在重新連線…",
		StatusReconnectingFmt: "正在重新連線 %s…",
		StatusConnecting:      "正在連線 HomePod…",
		StatusConnectingFmt:   "正在連線 %s…",
		StatusSearchingLast:   "正在尋找上次連線的 HomePod…",
		StatusTakenOverFmt:    "%s 正被其他播放器使用",

		DetailLocalMuted:              "本機揚聲器已靜音",
		DetailLocalMuteErrFmt:         "本機靜音失敗：%s",
		DetailLocalSyncPlay:           "本機揚聲器同步播放",
		DetailCaptureErrFmt:           "音訊擷取異常：%s",
		DetailHintErrFmt:              "提示：%s",
		DetailNoDevices:               "尚未發現裝置，可掃描或手動新增",
		MenuConnectFmt:                "連線 %s",
		MenuConnectingFmt:             "%s（連線中…）",
		MenuEnterPIN:                  "輸入 AirPlay 配對碼…",
		MenuEnterPassword:             "輸入 AirPlay 密碼…",
		MenuCancelConnect:             "取消連線",
		MenuDisconnectRestore:         "中斷連線並恢復本機播放",
		MenuRescan:                    "重新掃描 HomePod",
		MenuAddManual:                 "手動新增 HomePod (IP)…",
		MenuManageManual:              "管理手動裝置",
		MenuRemoveManualFmt:           "移除 %s (%s:%d)",
		MenuLightAlbum:                "隨系統專輯封面",
		MenuLightScreen:               "螢幕畫面取色",
		MenuLightPreset:               "預設燈效",
		MenuLightCustomColor:          "自訂調色",
		MenuColorSlotFmt:              "顏色 %d   %s…",
		MenuImportImage:               "匯入自訂圖片…",
		MenuUseImportedImage:          "使用已匯入圖片",
		MenuImportedImageFmt:          "已匯入圖片 · %s",
		MenuLightOff:                  "關閉燈效",
		MenuAudioSettings:             "音訊與設定",
		MenuAutostart:                 "開機自動啟動",
		MenuAutoConnectLast:           "啟動後自動連線上次裝置",
		MenuAbout:                     "關於此程式",
		MenuQuit:                      "結束 LumaPod",
		MenuMuteLocalOnConnect:        "連線時靜音本機揚聲器",
		MenuStutterNotify:             "偵測到卡頓時彈出通知",
		MenuCaptureDevice:             "擷取音訊裝置",
		MenuFollowSystemDefaultOutput: "跟隨系統預設輸出",
		MenuLatency:                   "連線延遲",
		LatencyLow:                    "低延遲 (200 ms)",
		LatencyBalanced:               "均衡 (500 ms)",
		LatencyStandard:               "標準 (1.5 s)",
		LatencyStable:                 "穩定 (2 s)",
		LatencyCustomFmt:              "自訂 (%s)…",
		MenuLanguage:                  "語言",
		MenuLanguageSystem:            "跟隨系統",
		MenuOpenSoundSettings:         "開啟 Windows 音效設定…",
		MenuSoundGlowGuide:            "Sound Glow 設定說明…",
		MenuOpenConfigDir:             "開啟設定與記錄資料夾…",
		SoundGlowGuideTitle:           "在「家庭」App 中開啟 Sound Glow",
		SoundGlowGuideBody: "要在 HomePod 頂部顯示氛圍燈效，請先在 iPhone 或 iPad 的「家庭」App 中開啟對應 HomePod 的設定，並開啟 Sound Glow。\n\n" +
			"支援機型：HomePod mini、HomePod mini 2、HomePod（第 2 代）及支援 Sound Glow 的軟體版本。\n\n" +
			"連線後，可使用鍵盤音量鍵或系統匣選單中的滑桿調整 HomePod 音量。點擊滑桿左側的揚聲器可靜音或恢復音量。",
		AlbumDetailWaiting:           "等待封面，暫用目前色盤",
		AlbumDetailUsingCover:        "正在使用專輯封面",
		AlbumDetailFallbackScreen:    "尚無專輯封面，改用螢幕畫面取色",
		AlbumDetailFallbackOnConnect: "無封面時，連線後跟隨螢幕",
		ScreenDetailOnConnect:        "連線後每 5 秒從螢幕取色",
		ScreenDetailActive:           "每 5 秒從螢幕取色",
		ScreenDetailWaiting:          "等待螢幕取色，暫用目前色盤",
		DeviceStereoSuffix:           " 立體聲配對",

		ErrConnectTitle:     "連線失敗",
		ErrAddManualTitle:   "手動新增 HomePod 失敗",
		ErrSetColorTitle:    "設定顏色失敗",
		ErrImportImageTitle: "匯入圖片失敗",
		ErrAutostartTitle:   "開機自動啟動設定失敗",
		ErrSetLatencyTitle:  "設定連線延遲失敗",

		StutterNotifyTitle:   "偵測到音訊卡頓",
		StutterNotifyBodyFmt: "目前連線延遲為 %s，可在「音訊與設定 → 連線延遲」中選擇更高延遲以提升穩定性。",

		ImageFilterImages:    "圖片檔案",
		ImageFilterAll:       "所有檔案",
		ImagePickerTitle:     "選擇氛圍燈圖片",
		AddDeviceTitle:       "手動新增 HomePod (AirPlay 2)",
		AddDeviceHostLabel:   "IP 位址或主機名稱（必填，例如 192.168.1.50）：",
		AddDeviceNameLabel:   "名稱（選填，例如 客廳 HomePod）：",
		AddDevicePortLabel:   "連接埠（預設 7000）：",
		AddDevicePassLabel:   "AirPlay 密碼（選填）：",
		AddDeviceBtnAdd:      "新增",
		BtnOK:                "確定",
		BtnCancel:            "取消",
		BtnContinue:          "繼續",
		AddDeviceErrTitle:    "新增 HomePod",
		AddDeviceErrHost:     "請填寫 HomePod 的 IP 位址或主機名稱。",
		AddDeviceErrPort:     "連接埠必須是 1 到 65535 之間的數字。",
		PairingPINTitle:      "輸入 AirPlay 配對碼",
		PairingPINPromptFmt:  "請輸入 %s 顯示的配對碼：",
		PairingPassTitle:      "輸入 AirPlay 密碼",
		PairingPassPromptFmt:  "請輸入 %s 的 AirPlay 存取密碼：",
		LatencyDialogTitle:    "自訂連線延遲",
		LatencyDialogPrompt:   "請輸入連線緩衝延遲（20–2000 毫秒）：",
		LatencyDialogErrRange: "連線延遲必須是 20 到 2000 之間的整數（毫秒）。",

		AboutTitle:          "關於此程式",
		AboutDevBuild:       "開發建置",
		AboutDescription:    "輕量級 HomePod AirPlay 2 音訊轉發與頂部氛圍燈（Sound Glow）控制工具。純原生 Windows 系統匣應用程式，支援全系統音訊轉發、音量連動與即時氛圍燈效。",
		AboutAuthorLabel:    "作者資訊",
		AboutRepoLabel:      "專案連結",
		AboutBuildTimeLabel: "編譯時間",
		AboutLicenseLabel:   "開源授權條款",
		AboutCopy:           "複製",
		AboutCopied:         "已複製",
		AboutOpenSource:     "開源相關",
		OpenSourceCredits: map[string]OpenSourceCredit{
			"saundo":              {Author: "daikaiyu", Usage: "AirPlay 2 通訊協定與音訊引擎的基礎"},
			"airplay2-sender-cpp": {Author: "Andreas Wendorf", Usage: "移植配對加密、ALAC 音訊封裝與傳送流程"},
			"pyatv":               {Author: "Pierre Ståhl", Usage: "參考 AirPlay 配對、時間戳記換算與音量對應"},
			"AirFlash":            {Author: "Ding-Kyoma 與貢獻者", Usage: "移植 WASAPI 系統音訊擷取與 PTP 時脈同步機制"},
			"now-playing-service": {Author: "Widdit", Usage: "參考桌面音樂播放器的識別方式"},
			"TaskbarLyrics":       {Author: "陳安陽（ANYNC）", Usage: "參考 Windows 媒體工作階段與曲目 ID 的處理方式"},
			"Go":                  {Author: "The Go Authors", Usage: "為系統匣應用程式與音訊引擎提供執行階段和標準函式庫"},
			"hashicorp/mdns":      {Author: "HashiCorp / IBM", Usage: "透過 mDNS 探索區域網路中的 AirPlay 裝置"},
			"miekg/dns":           {Author: "Miek Gieben 與 The Go Authors", Usage: "解析 DNS 訊息並透過單點傳播查詢裝置"},
			"golang.org/x/crypto": {Author: "The Go Authors", Usage: "用於 AirPlay 配對、金鑰協商與音訊加密"},
			"golang.org/x/image":  {Author: "The Go Authors", Usage: "解碼與縮放自訂氛圍燈圖片"},
			"golang.org/x/net":    {Author: "The Go Authors", Usage: "為裝置探索提供 IPv4 與 IPv6 群播支援"},
			"golang.org/x/sys":    {Author: "The Go Authors", Usage: "呼叫 Windows 系統介面並存取登錄檔"},
		},

		OSDVolumeTitleFmt: "%s 音量",

		ErrAutostartOpenRegFmt:   "開啟啟動項目登錄檔失敗：%w",
		ErrAutostartDeleteFmt:    "移除開機自動啟動失敗：%w",
		ErrAutostartExePathFmt:   "取得程式路徑失敗：%w",
		ErrAutostartCreateRegFmt: "建立啟動項目登錄檔失敗：%w",
		ErrAutostartWriteFmt:     "寫入開機自動啟動失敗：%w",

		MediaPlayerName: "媒體播放器",
	},

	api.LocaleJa: {
		AlreadyRunning:      "LumaPod はすでにシステムトレイで実行中です。",
		ErrLaunchTitle:      "LumaPod の起動に失敗しました",
		ErrEngineStartTitle: "LumaPod エンジンの起動に失敗しました",
		ErrRuntimeTitle:     "LumaPod 実行エラー",

		StatusDisconnected:    "HomePod 未接続",
		StatusConnectedFmt:    "%s に接続済み",
		StatusReconnecting:    "再接続中…",
		StatusReconnectingFmt: "%s に再接続中…",
		StatusConnecting:      "HomePod に接続中…",
		StatusConnectingFmt:   "%s に接続中…",
		StatusSearchingLast:   "前回の HomePod を検索中…",
		StatusTakenOverFmt:    "%s は他のプレーヤーが使用中",

		DetailLocalMuted:              "PC スピーカーをミュート中",
		DetailLocalMuteErrFmt:         "PC ミュート失敗：%s",
		DetailLocalSyncPlay:           "PC スピーカーも同時再生",
		DetailCaptureErrFmt:           "音声キャプチャエラー：%s",
		DetailHintErrFmt:              "通知：%s",
		DetailNoDevices:               "未検出・スキャンまたは手動追加",
		MenuConnectFmt:                "%s に接続",
		MenuConnectingFmt:             "%s（接続中…）",
		MenuEnterPIN:                  "AirPlay ペアリングコードを入力…",
		MenuEnterPassword:             "AirPlay パスワードを入力…",
		MenuCancelConnect:             "接続をキャンセル",
		MenuDisconnectRestore:         "切断して本体再生に戻す",
		MenuRescan:                    "HomePod を再スキャン",
		MenuAddManual:                 "HomePod を手動追加 (IP)…",
		MenuManageManual:              "手動デバイスを管理",
		MenuRemoveManualFmt:           "%s (%s:%d) を削除",
		MenuLightAlbum:                "アルバムアート連動",
		MenuLightScreen:               "画面カラー連動",
		MenuLightPreset:               "プリセット",
		MenuLightCustomColor:          "カスタム 3 色",
		MenuColorSlotFmt:              "カラー %d   %s…",
		MenuImportImage:               "カスタム画像をインポート…",
		MenuUseImportedImage:          "インポート済み画像を使用",
		MenuImportedImageFmt:          "インポート済み · %s",
		MenuLightOff:                  "ライト消灯",
		MenuAudioSettings:             "オーディオと設定",
		MenuAutostart:                 "Windows 起動時に実行",
		MenuAutoConnectLast:           "起動時に前回デバイスへ自動接続",
		MenuAbout:                     "このアプリについて",
		MenuQuit:                      "LumaPod を終了",
		MenuMuteLocalOnConnect:        "接続時に PC スピーカーをミュート",
		MenuStutterNotify:             "途切れ検出時に通知を表示",
		MenuCaptureDevice:             "キャプチャ音声デバイス",
		MenuFollowSystemDefaultOutput: "システム既定の出力に従う",
		MenuLatency:                   "接続遅延",
		LatencyLow:                    "低遅延 (200 ms)",
		LatencyBalanced:               "バランス (500 ms)",
		LatencyStandard:               "標準 (1.5 s)",
		LatencyStable:                 "安定 (2 s)",
		LatencyCustomFmt:              "カスタム (%s)…",
		MenuLanguage:                  "言語",
		MenuLanguageSystem:            "システムに従う",
		MenuOpenSoundSettings:         "Windows サウンド設定を開く…",
		MenuSoundGlowGuide:            "Sound Glow 設定ガイド…",
		MenuOpenConfigDir:             "設定とログフォルダを開く…",
		SoundGlowGuideTitle:           "「ホーム」アプリで Sound Glow を有効にする",
		SoundGlowGuideBody: "HomePod 上部にアンビエントライトを表示するには、iPhone または iPad の「ホーム」アプリで対象の HomePod 設定を開き、Sound Glow をオンにしてください。\n\n" +
			"対応モデル：HomePod mini、HomePod mini 2、HomePod（第 2 世代）および Sound Glow 対応ソフトウェアバージョン。\n\n" +
			"接続後はキーボードの音量キーまたはトレイメニューのスライダーで HomePod の音量を調整できます。スライダー左のスピーカーをクリックするとミュートを切り替えられます。",
		AlbumDetailWaiting:           "アートワーク待機中・現在の色を使用",
		AlbumDetailUsingCover:        "アルバムアートを使用中",
		AlbumDetailFallbackScreen:    "カバーなし・画面から取色中",
		AlbumDetailFallbackOnConnect: "カバーなし時は接続後に画面連動",
		ScreenDetailOnConnect:        "接続後 5 秒ごとに画面から取色",
		ScreenDetailActive:           "5 秒ごとに画面から取色",
		ScreenDetailWaiting:          "画面取色待機中・現在の色を使用",
		DeviceStereoSuffix:           " ステレオペア",

		ErrConnectTitle:     "接続エラー",
		ErrAddManualTitle:   "HomePod の手動追加に失敗",
		ErrSetColorTitle:    "カラー設定エラー",
		ErrImportImageTitle: "画像のインポートに失敗",
		ErrAutostartTitle:   "自動起動の設定に失敗",
		ErrSetLatencyTitle:  "接続遅延の設定に失敗",

		StutterNotifyTitle:   "音声の途切れを検出しました",
		StutterNotifyBodyFmt: "現在の接続遅延は %s です。「オーディオと設定 → 接続遅延」でより高い遅延を選ぶと安定性が向上します。",

		ImageFilterImages:    "画像ファイル",
		ImageFilterAll:       "すべてのファイル",
		ImagePickerTitle:     "ライト用画像を選択",
		AddDeviceTitle:       "HomePod を手動追加 (AirPlay 2)",
		AddDeviceHostLabel:   "IP アドレスまたはホスト名（必須、例: 192.168.1.50）：",
		AddDeviceNameLabel:   "名前（任意、例: リビング HomePod）：",
		AddDevicePortLabel:   "ポート（既定 7000）：",
		AddDevicePassLabel:   "AirPlay パスワード（任意）：",
		AddDeviceBtnAdd:      "追加",
		BtnOK:                "OK",
		BtnCancel:            "キャンセル",
		BtnContinue:          "続行",
		AddDeviceErrTitle:    "HomePod を追加",
		AddDeviceErrHost:     "HomePod の IP アドレスまたはホスト名を入力してください。",
		AddDeviceErrPort:     "ポート番号は 1〜65535 の数値で入力してください。",
		PairingPINTitle:      "AirPlay ペアリングコードを入力",
		PairingPINPromptFmt:  "%s に表示されたペアリングコードを入力してください：",
		PairingPassTitle:      "AirPlay パスワードを入力",
		PairingPassPromptFmt:  "%s の AirPlay アクセスパスワードを入力してください：",
		LatencyDialogTitle:    "カスタム接続遅延",
		LatencyDialogPrompt:   "接続バッファ遅延を入力してください（20〜2000 ミリ秒）：",
		LatencyDialogErrRange: "接続遅延は 20〜2000 の整数（ミリ秒）で入力してください。",

		AboutTitle:          "このアプリについて",
		AboutDevBuild:       "開発ビルド",
		AboutDescription:    "軽量な HomePod AirPlay 2 オーディオ転送＆トップライト（Sound Glow）制御ツールです。ネイティブ Windows トレイアプリとして、システム音声転送・音量連動・リアルタイムライト演出に対応します。",
		AboutAuthorLabel:    "作者",
		AboutRepoLabel:      "プロジェクトリンク",
		AboutBuildTimeLabel: "ビルド日時",
		AboutLicenseLabel:   "ライセンス",
		AboutCopy:           "コピー",
		AboutCopied:         "コピー済み",
		AboutOpenSource:     "オープンソース",
		OpenSourceCredits: map[string]OpenSourceCredit{
			"saundo":              {Author: "daikaiyu", Usage: "AirPlay 2 プロトコルおよびオーディオエンジンの基盤"},
			"airplay2-sender-cpp": {Author: "Andreas Wendorf", Usage: "ペアリング暗号化・ALAC パケット化・送信パイプラインの移植"},
			"pyatv":               {Author: "Pierre Ståhl", Usage: "AirPlay ペアリング・タイムスタンプ変換・音量マッピングの参照"},
			"AirFlash":            {Author: "Ding-Kyoma ほか貢献者", Usage: "WASAPI システム音声キャプチャおよび PTP クロック同期機構を移植"},
			"now-playing-service": {Author: "Widdit", Usage: "デスクトップ音楽プレーヤーの識別方式を参照"},
			"TaskbarLyrics":       {Author: "陈安阳 (ANYNC)", Usage: "Windows メディアセッションとトラック ID 処理を参照"},
			"Go":                  {Author: "The Go Authors", Usage: "トレイアプリとオーディオエンジンのランタイムおよび標準ライブラリ"},
			"hashicorp/mdns":      {Author: "HashiCorp / IBM", Usage: "mDNS による LAN 内 AirPlay デバイスの検出"},
			"miekg/dns":           {Author: "Miek Gieben & The Go Authors", Usage: "DNS メッセージ解析とユニキャストによるデバイス照会"},
			"golang.org/x/crypto": {Author: "The Go Authors", Usage: "AirPlay ペアリング・鍵交換・オーディオ暗号化"},
			"golang.org/x/image":  {Author: "The Go Authors", Usage: "カスタムライト画像のデコードとリサイズ"},
			"golang.org/x/net":    {Author: "The Go Authors", Usage: "デバイス検出用の IPv4/IPv6 マルチキャスト対応"},
			"golang.org/x/sys":    {Author: "The Go Authors", Usage: "Windows システム API 呼び出しとレジストリアクセス"},
		},

		OSDVolumeTitleFmt: "%s の音量",

		ErrAutostartOpenRegFmt:   "スタートアップレジストリのオープンに失敗しました: %w",
		ErrAutostartDeleteFmt:    "自動起動の解除に失敗しました: %w",
		ErrAutostartExePathFmt:   "実行ファイルパスの取得に失敗しました: %w",
		ErrAutostartCreateRegFmt: "スタートアップレジストリの作成に失敗しました: %w",
		ErrAutostartWriteFmt:     "自動起動の登録に失敗しました: %w",

		MediaPlayerName: "メディア プレーヤー",
	},

	api.LocaleKo: {
		AlreadyRunning:      "LumaPod가 이미 시스템 트레이에서 실행 중입니다.",
		ErrLaunchTitle:      "LumaPod 시작 실패",
		ErrEngineStartTitle: "LumaPod 엔진 시작 실패",
		ErrRuntimeTitle:     "LumaPod 실행 오류",

		StatusDisconnected:    "HomePod 연결 안 됨",
		StatusConnectedFmt:    "%s에 연결됨",
		StatusReconnecting:    "재연결 중…",
		StatusReconnectingFmt: "%s에 재연결 중…",
		StatusConnecting:      "HomePod 연결 중…",
		StatusConnectingFmt:   "%s에 연결 중…",
		StatusSearchingLast:   "이전 HomePod 검색 중…",
		StatusTakenOverFmt:    "%s이(가) 다른 플레이어에서 사용 중",

		DetailLocalMuted:              "PC 스피커 음소거됨",
		DetailLocalMuteErrFmt:         "PC 음소거 실패: %s",
		DetailLocalSyncPlay:           "PC 스피커 동시 재생",
		DetailCaptureErrFmt:           "오디오 캡처 오류: %s",
		DetailHintErrFmt:              "안내: %s",
		DetailNoDevices:               "기기 없음 · 검색하거나 수동 추가",
		MenuConnectFmt:                "%s 연결",
		MenuConnectingFmt:             "%s (연결 중…)",
		MenuEnterPIN:                  "AirPlay 페어링 코드 입력…",
		MenuEnterPassword:             "AirPlay 암호 입력…",
		MenuCancelConnect:             "연결 취소",
		MenuDisconnectRestore:         "연결 해제 및 PC 오디오 복원",
		MenuRescan:                    "HomePod 다시 검색",
		MenuAddManual:                 "HomePod 수동 추가 (IP)…",
		MenuManageManual:              "수동 기기 관리",
		MenuRemoveManualFmt:           "%s (%s:%d) 제거",
		MenuLightAlbum:                "앨범 커버 따라가기",
		MenuLightScreen:               "화면 색상 따라가기",
		MenuLightPreset:               "프리셋 조명",
		MenuLightCustomColor:          "사용자 지정 색상",
		MenuColorSlotFmt:              "색상 %d   %s…",
		MenuImportImage:               "사용자 지정 이미지 가져오기…",
		MenuUseImportedImage:          "가져온 이미지 사용",
		MenuImportedImageFmt:          "가져온 이미지 · %s",
		MenuLightOff:                  "조명 끄기",
		MenuAudioSettings:             "오디오 및 설정",
		MenuAutostart:                 "Windows 시작 시 자동 실행",
		MenuAutoConnectLast:           "시작 시 마지막 기기 자동 연결",
		MenuAbout:                     "프로그램 정보",
		MenuQuit:                      "LumaPod 종료",
		MenuMuteLocalOnConnect:        "연결 시 PC 스피커 음소거",
		MenuStutterNotify:             "끊김 감지 시 알림 표시",
		MenuCaptureDevice:             "오디오 캡처 기기",
		MenuFollowSystemDefaultOutput: "시스템 기본 출력 따르기",
		MenuLatency:                   "연결 지연",
		LatencyLow:                    "저지연 (200 ms)",
		LatencyBalanced:               "균형 (500 ms)",
		LatencyStandard:               "표준 (1.5 s)",
		LatencyStable:                 "안정 (2 s)",
		LatencyCustomFmt:              "사용자 지정 (%s)…",
		MenuLanguage:                  "언어",
		MenuLanguageSystem:            "시스템 설정",
		MenuOpenSoundSettings:         "Windows 소리 설정 열기…",
		MenuSoundGlowGuide:            "Sound Glow 설정 안내…",
		MenuOpenConfigDir:             "설정 및 로그 폴더 열기…",
		SoundGlowGuideTitle:           "「홈」 앱에서 Sound Glow 켜기",
		SoundGlowGuideBody: "HomePod 상단에 무드등을 표시하려면 iPhone 또는 iPad의 「홈」 앱에서 해당 HomePod 설정을 열고 Sound Glow를 활성화하세요.\n\n" +
			"지원 모델: HomePod mini, HomePod mini 2, HomePod(2세대) 및 Sound Glow를 지원하는 소프트웨어 버전.\n\n" +
			"연결 후에는 키보드 볼륨 키나 트레이 메뉴의 슬라이더로 HomePod 볼륨을 조절할 수 있습니다. 슬라이더 왼쪽의 스피커를 클릭하면 음소거하거나 복원할 수 있습니다.",
		AlbumDetailWaiting:           "커버 대기 중 · 현재 팔레트 사용",
		AlbumDetailUsingCover:        "앨범 커버 사용 중",
		AlbumDetailFallbackScreen:    "커버 없음 · 화면 색상 추출 중",
		AlbumDetailFallbackOnConnect: "커버 없을 시 연결 후 화면 연동",
		ScreenDetailOnConnect:        "연결 후 5초마다 화면 색상 추출",
		ScreenDetailActive:           "5초마다 화면 색상 추출",
		ScreenDetailWaiting:          "화면 추출 대기 중 · 현재 팔레트 사용",
		DeviceStereoSuffix:           " 스테레오 쌍",

		ErrConnectTitle:     "연결 실패",
		ErrAddManualTitle:   "HomePod 수동 추가 실패",
		ErrSetColorTitle:    "색상 설정 실패",
		ErrImportImageTitle: "이미지 가져오기 실패",
		ErrAutostartTitle:   "자동 실행 설정 실패",
		ErrSetLatencyTitle:  "연결 지연 설정 실패",

		StutterNotifyTitle:   "오디오 끊김 감지됨",
		StutterNotifyBodyFmt: "현재 연결 지연은 %s입니다. 「오디오 및 설정 → 연결 지연」에서 더 높은 지연 시간을 선택하면 안정성이 향상됩니다.",

		ImageFilterImages:    "이미지 파일",
		ImageFilterAll:       "모든 파일",
		ImagePickerTitle:     "무드등 이미지 선택",
		AddDeviceTitle:       "HomePod 수동 추가 (AirPlay 2)",
		AddDeviceHostLabel:   "IP 주소 또는 호스트 이름 (필수, 예: 192.168.1.50):",
		AddDeviceNameLabel:   "이름 (선택 사항, 예: 거실 HomePod):",
		AddDevicePortLabel:   "포트 (기본 7000):",
		AddDevicePassLabel:   "AirPlay 암호 (선택 사항):",
		AddDeviceBtnAdd:      "추가",
		BtnOK:                "확인",
		BtnCancel:            "취소",
		BtnContinue:          "계속",
		AddDeviceErrTitle:    "HomePod 추가",
		AddDeviceErrHost:     "HomePod의 IP 주소 또는 호스트 이름을 입력하세요.",
		AddDeviceErrPort:     "포트 번호는 1에서 65535 사이의 숫자여야 합니다.",
		PairingPINTitle:      "AirPlay 페어링 코드 입력",
		PairingPINPromptFmt:  "%s에 표시된 페어링 코드를 입력하세요:",
		PairingPassTitle:      "AirPlay 암호 입력",
		PairingPassPromptFmt:  "%s의 AirPlay 암호를 입력하세요:",
		LatencyDialogTitle:    "사용자 지정 연결 지연",
		LatencyDialogPrompt:   "연결 버퍼 지연 시간을 입력하세요 (20–2000 ms):",
		LatencyDialogErrRange: "연결 지연 시간은 20에서 2000 사이의 정수(ms)여야 합니다.",

		AboutTitle:          "프로그램 정보",
		AboutDevBuild:       "개발 빌드",
		AboutDescription:    "가벼운 HomePod AirPlay 2 오디오 전달 및 상단 무드등(Sound Glow) 제어 도구입니다. 순수 네이티브 Windows 트레이 앱으로, 전체 시스템 오디오 전달, 볼륨 연동 및 실시간 무드등을 지원합니다.",
		AboutAuthorLabel:    "개발자",
		AboutRepoLabel:      "프로젝트 링크",
		AboutBuildTimeLabel: "빌드 시간",
		AboutLicenseLabel:   "오픈소스 라이선스",
		AboutCopy:           "복사",
		AboutCopied:         "복사됨",
		AboutOpenSource:     "오픈소스",
		OpenSourceCredits: map[string]OpenSourceCredit{
			"saundo":              {Author: "daikaiyu", Usage: "AirPlay 2 프로토콜 및 오디오 엔진 기반"},
			"airplay2-sender-cpp": {Author: "Andreas Wendorf", Usage: "페어링 암호화, ALAC 패키징 및 전송 파이프라인 포팅"},
			"pyatv":               {Author: "Pierre Ståhl", Usage: "AirPlay 페어링, 타임스탬프 변환 및 볼륨 매핑 참고"},
			"AirFlash":            {Author: "Ding-Kyoma 및 기여자", Usage: "WASAPI 시스템 오디오 캡처 및 PTP 클럭 동기화 포팅"},
			"now-playing-service": {Author: "Widdit", Usage: "데스크톱 음악 플레이어 식별 방식 참고"},
			"TaskbarLyrics":       {Author: "陈安阳 (ANYNC)", Usage: "Windows 미디어 세션 및 트랙 ID 처리 방식 참고"},
			"Go":                  {Author: "The Go Authors", Usage: "트레이 앱과 오디오 엔진용 런타임 및 표준 라이브러리"},
			"hashicorp/mdns":      {Author: "HashiCorp / IBM", Usage: "mDNS를 통해 LAN 내 AirPlay 기기 검색"},
			"miekg/dns":           {Author: "Miek Gieben 및 The Go Authors", Usage: "DNS 메시지 구문 분석 및 유니캐스트 기기 조회"},
			"golang.org/x/crypto": {Author: "The Go Authors", Usage: "AirPlay 페어링, 키 교환 및 오디오 암호화"},
			"golang.org/x/image":  {Author: "The Go Authors", Usage: "사용자 지정 무드등 이미지 디코딩 및 크기 조정"},
			"golang.org/x/net":    {Author: "The Go Authors", Usage: "기기 검색용 IPv4/IPv6 멀티캐스트 지원"},
			"golang.org/x/sys":    {Author: "The Go Authors", Usage: "Windows 시스템 API 호출 및 레지스트리 접근"},
		},

		OSDVolumeTitleFmt: "%s 볼륨",

		ErrAutostartOpenRegFmt:   "시작 프로그램 레지스트리 열기 실패: %w",
		ErrAutostartDeleteFmt:    "자동 실행 해제 실패: %w",
		ErrAutostartExePathFmt:   "실행 파일 경로 가져오기 실패: %w",
		ErrAutostartCreateRegFmt: "시작 프로그램 레지스트리 생성 실패: %w",
		ErrAutostartWriteFmt:     "자동 실행 등록 실패: %w",

		MediaPlayerName: "미디어 플레이어",
	},

	api.LocaleEn: {
		AlreadyRunning:      "LumaPod is already running in the system tray.",
		ErrLaunchTitle:      "Failed to Start LumaPod",
		ErrEngineStartTitle: "Failed to Start LumaPod Engine",
		ErrRuntimeTitle:     "LumaPod Runtime Error",

		StatusDisconnected:    "No HomePod connected",
		StatusConnectedFmt:    "Connected to %s",
		StatusReconnecting:    "Reconnecting…",
		StatusReconnectingFmt: "Reconnecting to %s…",
		StatusConnecting:      "Connecting to HomePod…",
		StatusConnectingFmt:   "Connecting to %s…",
		StatusSearchingLast:   "Looking for last HomePod…",
		StatusTakenOverFmt:    "%s is in use by another player",

		DetailLocalMuted:              "PC speakers muted",
		DetailLocalMuteErrFmt:         "Failed to mute PC: %s",
		DetailLocalSyncPlay:           "Playing on PC speakers too",
		DetailCaptureErrFmt:           "Audio capture error: %s",
		DetailHintErrFmt:              "Notice: %s",
		DetailNoDevices:               "No devices found; scan or add by IP",
		MenuConnectFmt:                "Connect to %s",
		MenuConnectingFmt:             "%s (Connecting…)",
		MenuEnterPIN:                  "Enter AirPlay Pairing Code…",
		MenuEnterPassword:             "Enter AirPlay Password…",
		MenuCancelConnect:             "Cancel Connection",
		MenuDisconnectRestore:         "Disconnect & Restore PC Audio",
		MenuRescan:                    "Rescan HomePods",
		MenuAddManual:                 "Add HomePod by IP…",
		MenuManageManual:              "Manage Manual Devices",
		MenuRemoveManualFmt:           "Remove %s (%s:%d)",
		MenuLightAlbum:                "Follow Album Cover",
		MenuLightScreen:               "Follow Screen Colors",
		MenuLightPreset:               "Preset Glow",
		MenuLightCustomColor:          "Custom Colors",
		MenuColorSlotFmt:              "Color %d   %s…",
		MenuImportImage:               "Import Custom Image…",
		MenuUseImportedImage:          "Use Imported Image",
		MenuImportedImageFmt:          "Imported · %s",
		MenuLightOff:                  "Turn Off Glow",
		MenuAudioSettings:             "Audio & Settings",
		MenuAutostart:                 "Launch at Startup",
		MenuAutoConnectLast:           "Auto-Connect Last Device",
		MenuAbout:                     "About LumaPod",
		MenuQuit:                      "Quit LumaPod",
		MenuMuteLocalOnConnect:        "Mute PC Speakers on Connect",
		MenuStutterNotify:             "Notify When Stutter Detected",
		MenuCaptureDevice:             "Audio Capture Device",
		MenuFollowSystemDefaultOutput: "Follow System Default Output",
		MenuLatency:                   "Connection Latency",
		LatencyLow:                    "Low Latency (200 ms)",
		LatencyBalanced:               "Balanced (500 ms)",
		LatencyStandard:               "Standard (1.5 s)",
		LatencyStable:                 "Stable (2 s)",
		LatencyCustomFmt:              "Custom (%s)…",
		MenuLanguage:                  "Language",
		MenuLanguageSystem:            "Follow System",
		MenuOpenSoundSettings:         "Open Windows Sound Settings…",
		MenuSoundGlowGuide:            "Sound Glow Setup Guide…",
		MenuOpenConfigDir:             "Open Config & Logs Folder…",
		SoundGlowGuideTitle:           "Enable Sound Glow in the Home App",
		SoundGlowGuideBody: "To show ambient light on top of your HomePod, open the Home app on an iPhone or iPad, open the HomePod's settings, and enable Sound Glow.\n\n" +
			"Supported models: HomePod mini, HomePod mini 2, HomePod (2nd generation), and software versions supporting Sound Glow.\n\n" +
			"Once connected, use your keyboard volume keys or the slider in the tray menu to adjust HomePod volume. Click the speaker icon next to the slider to mute or unmute.",
		AlbumDetailWaiting:           "Waiting for cover; using current palette",
		AlbumDetailUsingCover:        "Using album cover",
		AlbumDetailFallbackScreen:    "No cover art; sampling screen",
		AlbumDetailFallbackOnConnect: "Falls back to screen when connected",
		ScreenDetailOnConnect:        "Samples screen every 5s when connected",
		ScreenDetailActive:           "Sampling screen every 5s",
		ScreenDetailWaiting:          "Waiting for screen; using current palette",
		DeviceStereoSuffix:           " Stereo Pair",

		ErrConnectTitle:     "Connection Failed",
		ErrAddManualTitle:   "Failed to Add HomePod",
		ErrSetColorTitle:    "Failed to Set Color",
		ErrImportImageTitle: "Failed to Import Image",
		ErrAutostartTitle:   "Startup Setting Failed",
		ErrSetLatencyTitle:  "Failed to Set Connection Latency",

		StutterNotifyTitle:   "Audio Stutter Detected",
		StutterNotifyBodyFmt: "Current latency is %s. You can choose a higher latency under Audio & Settings → Connection Latency for smoother playback.",

		ImageFilterImages:    "Image Files",
		ImageFilterAll:       "All Files",
		ImagePickerTitle:     "Select Ambient Light Image",
		AddDeviceTitle:       "Add HomePod Manually (AirPlay 2)",
		AddDeviceHostLabel:   "IP address or hostname (required, e.g. 192.168.1.50):",
		AddDeviceNameLabel:   "Name (optional, e.g. Living Room HomePod):",
		AddDevicePortLabel:   "Port (default 7000):",
		AddDevicePassLabel:   "AirPlay password (optional):",
		AddDeviceBtnAdd:      "Add",
		BtnOK:                "OK",
		BtnCancel:            "Cancel",
		BtnContinue:          "Continue",
		AddDeviceErrTitle:    "Add HomePod",
		AddDeviceErrHost:     "Please enter the HomePod's IP address or hostname.",
		AddDeviceErrPort:     "Port must be a number between 1 and 65535.",
		PairingPINTitle:      "Enter AirPlay Pairing Code",
		PairingPINPromptFmt:  "Enter the pairing code shown on %s:",
		PairingPassTitle:      "Enter AirPlay Password",
		PairingPassPromptFmt:  "Enter the AirPlay password for %s:",
		LatencyDialogTitle:    "Custom Connection Latency",
		LatencyDialogPrompt:   "Enter connection buffer latency (20–2000 ms):",
		LatencyDialogErrRange: "Latency must be an integer between 20 and 2000 ms.",

		AboutTitle:          "About LumaPod",
		AboutDevBuild:       "Dev Build",
		AboutDescription:    "Lightweight HomePod AirPlay 2 audio forwarder and top-display ambient light (Sound Glow) controller. Native Windows tray app with full-system audio streaming, volume sync, and real-time ambient glow.",
		AboutAuthorLabel:    "Author",
		AboutRepoLabel:      "Project Link",
		AboutBuildTimeLabel: "Build Time",
		AboutLicenseLabel:   "License",
		AboutCopy:           "Copy",
		AboutCopied:         "Copied",
		AboutOpenSource:     "Open Source",
		OpenSourceCredits: map[string]OpenSourceCredit{
			"saundo":              {Author: "daikaiyu", Usage: "Foundation for the AirPlay 2 protocol and audio engine"},
			"airplay2-sender-cpp": {Author: "Andreas Wendorf", Usage: "Ported pairing crypto, ALAC framing, and audio streaming"},
			"pyatv":               {Author: "Pierre Ståhl", Usage: "Reference for AirPlay pairing, timestamps, and volume mapping"},
			"AirFlash":            {Author: "Ding-Kyoma & Contributors", Usage: "Ported WASAPI loopback capture and PTP clock sync"},
			"now-playing-service": {Author: "Widdit", Usage: "Reference for desktop music player identification"},
			"TaskbarLyrics":       {Author: "Chen Anyang (ANYNC)", Usage: "Reference for Windows media session and track ID handling"},
			"Go":                  {Author: "The Go Authors", Usage: "Runtime and standard library for the tray app and audio engine"},
			"hashicorp/mdns":      {Author: "HashiCorp / IBM", Usage: "Discovers AirPlay devices on the LAN via mDNS"},
			"miekg/dns":           {Author: "Miek Gieben & The Go Authors", Usage: "Parses DNS messages and performs unicast device queries"},
			"golang.org/x/crypto": {Author: "The Go Authors", Usage: "AirPlay pairing, key exchange, and audio encryption"},
			"golang.org/x/image":  {Author: "The Go Authors", Usage: "Decodes and resizes custom ambient light images"},
			"golang.org/x/net":    {Author: "The Go Authors", Usage: "IPv4 and IPv6 multicast support for device discovery"},
			"golang.org/x/sys":    {Author: "The Go Authors", Usage: "Windows system API calls and registry access"},
		},

		OSDVolumeTitleFmt: "%s Volume",

		ErrAutostartOpenRegFmt:   "failed to open startup registry key: %w",
		ErrAutostartDeleteFmt:    "failed to remove startup entry: %w",
		ErrAutostartExePathFmt:   "failed to resolve executable path: %w",
		ErrAutostartCreateRegFmt: "failed to create startup registry key: %w",
		ErrAutostartWriteFmt:     "failed to write startup entry: %w",

		MediaPlayerName: "Media Player",
	},
}
