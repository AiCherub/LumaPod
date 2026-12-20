// SPDX-License-Identifier: GPL-3.0-only
package api

import (
	"fmt"
	"strings"
)

const (
	LocaleEn     = "en"
	LocaleZhHans = "zh-Hans"
	LocaleZhHant = "zh-Hant"
	LocaleJa     = "ja"
	LocaleKo     = "ko"
)

// NormalizeLocale maps an arbitrary BCP-47 or POSIX locale tag to one of the
// five supported locales (zh-Hans, zh-Hant, ja, ko, en). Empty tags return
// fallback.
func NormalizeLocale(tag, fallback string) string {
	raw := strings.TrimSpace(tag)
	if raw == "" {
		return fallback
	}
	if i := strings.IndexAny(raw, ".@"); i >= 0 {
		raw = raw[:i]
	}
	norm := strings.ToLower(strings.ReplaceAll(raw, "_", "-"))
	parts := strings.Split(norm, "-")
	if len(parts) == 0 || parts[0] == "" {
		return fallback
	}
	switch parts[0] {
	case "zh":
		for _, p := range parts[1:] {
			switch p {
			case "hant", "tw", "hk", "mo":
				return LocaleZhHant
			case "hans", "cn", "sg":
				return LocaleZhHans
			}
		}
		return LocaleZhHans
	case "ja", "jp":
		return LocaleJa
	case "ko", "kr":
		return LocaleKo
	case "en":
		return LocaleEn
	default:
		return LocaleEn
	}
}

type apiCatalog struct {
	noDeviceSelected   string
	engineNotStarted   string
	invalidDeviceID    string
	unknownLightMode   string
	noCustomImage      string
	unknownPreset      string
	colorIndexOutRange string
	readImageFailed    string
	decodeImageFailed  string
	saveImageFailed    string
	defaultImageName   string
	unknownAction      string
	invalidColor       string
	invalidLatency     string
	manualModel        string
	invalidHost        string
	invalidPort        string
	errDeviceMissing   string
	errDeviceOfflineN  string
	errDeviceOffline   string
	errStereoOffline   string
	errPwdRejectedN    string
	errPwdRejected     string
	errSavePassword    string
	errSaveReceiver    string
	errLocalReceiver   string
	errFairPlay        string
	errEndpointMoved   string
	errSessionOpenN    string
	errSessionOpen     string
	errReconnectStop   string
	errReceiverMissing string
	errDeletePassword  string
	presets            map[string]string
}

var catalogs = map[string]apiCatalog{
	LocaleZhHans: {
		noDeviceSelected:   "未选择设备",
		engineNotStarted:   "引擎未启动",
		invalidDeviceID:    "无效的设备标识",
		unknownLightMode:   "未知的灯效模式 %q",
		noCustomImage:      "尚未导入自定义图片",
		unknownPreset:      "未知的预设灯效 %q",
		colorIndexOutRange: "颜色索引超出范围: %d",
		readImageFailed:    "读取图片失败: %v",
		decodeImageFailed:  "无法解析图片: %v",
		saveImageFailed:    "保存图片失败: %v",
		defaultImageName:   "自定义图片",
		unknownAction:      "未知的操作 %q",
		invalidColor:       "无效的颜色 %q",
		invalidLatency:     "连接延迟必须在 20–2000 ms 之间",
		manualModel:        "HomePod (手动)",
		invalidHost:        "请输入有效的 IP 地址或主机名（不含 http:// 或端口）",
		invalidPort:        "请输入有效的端口号（1-65535）",
		errDeviceMissing:   "所选 HomePod 不存在或已被移除",
		errDeviceOfflineN:  "%s 当前离线",
		errDeviceOffline:   "所选 HomePod 当前离线",
		errStereoOffline:   "立体声对中有 HomePod 离线，暂时无法连接",
		errPwdRejectedN:    "%s 拒绝了已保存的 AirPlay 密码",
		errPwdRejected:     "AirPlay 密码不正确",
		errSavePassword:    "保存 AirPlay 密码失败",
		errSaveReceiver:    "保存手动设备列表失败",
		errLocalReceiver:   "不能将本机作为输出目标",
		errFairPlay:        "该设备需要 FairPlay 授权，当前不支持",
		errEndpointMoved:   "设备网络地址已变更，请重新扫描后连接",
		errSessionOpenN:    "建立会话失败：%s",
		errSessionOpen:     "无法连接到 HomePod，请确认设备在线且 IP/端口正确",
		errReconnectStop:   "自动重连已停止，请手动重新连接",
		errReceiverMissing: "未找到该设备记录",
		errDeletePassword:  "删除已保存密码失败",
		presets: map[string]string{
			"aurora": "极光", "tide": "潮汐", "sunset": "落日", "tundra": "苔原",
			"cream": "奶霜", "amber": "琥珀", "crimson": "绯焰", "sakura": "樱雾",
			"yuzu": "柚光", "pine": "松林", "mint": "薄荷", "frost": "霜蓝",
			"blues": "蓝调", "berry": "莓夜", "neon": "霓虹", "mist": "晨雾",
		},
	},
	LocaleZhHant: {
		noDeviceSelected:   "未選擇裝置",
		engineNotStarted:   "引擎尚未啟動",
		invalidDeviceID:    "無效的裝置識別碼",
		unknownLightMode:   "未知的燈效模式 %q",
		noCustomImage:      "尚未匯入自訂圖片",
		unknownPreset:      "未知的預設燈效 %q",
		colorIndexOutRange: "顏色索引超出範圍：%d",
		readImageFailed:    "讀取圖片失敗：%v",
		decodeImageFailed:  "無法解析圖片：%v",
		saveImageFailed:    "儲存圖片失敗：%v",
		defaultImageName:   "自訂圖片",
		unknownAction:      "未知的操作 %q",
		invalidColor:       "無效的顏色 %q",
		invalidLatency:     "連線延遲必須在 20–2000 ms 之間",
		manualModel:        "HomePod (手動)",
		invalidHost:        "請輸入有效的 IP 位址或主機名稱（不含 http:// 或連接埠）",
		invalidPort:        "請輸入有效的連接埠號碼（1-65535）",
		errDeviceMissing:   "所選 HomePod 不存在或已被移除",
		errDeviceOfflineN:  "%s 目前離線",
		errDeviceOffline:   "所選 HomePod 目前離線",
		errStereoOffline:   "立體聲配對中有 HomePod 離線，暫時無法連線",
		errPwdRejectedN:    "%s 拒絕了已儲存的 AirPlay 密碼",
		errPwdRejected:     "AirPlay 密碼不正確",
		errSavePassword:    "儲存 AirPlay 密碼失敗",
		errSaveReceiver:    "儲存手動裝置清單失敗",
		errLocalReceiver:   "不能將本機作為輸出目標",
		errFairPlay:        "此裝置需要 FairPlay 授權，目前不支援",
		errEndpointMoved:   "裝置網路位址已變更，請重新掃描後連線",
		errSessionOpenN:    "建立工作階段失敗：%s",
		errSessionOpen:     "無法連線至 HomePod，請確認裝置在線且 IP/連接埠正確",
		errReconnectStop:   "自動重新連線已停止，請手動重新連線",
		errReceiverMissing: "找不到此裝置記錄",
		errDeletePassword:  "刪除已儲存密碼失敗",
		presets: map[string]string{
			"aurora": "極光", "tide": "潮汐", "sunset": "落日", "tundra": "苔原",
			"cream": "奶霜", "amber": "琥珀", "crimson": "緋焰", "sakura": "櫻霧",
			"yuzu": "柚光", "pine": "松林", "mint": "薄荷", "frost": "霜藍",
			"blues": "藍調", "berry": "莓夜", "neon": "霓虹", "mist": "晨霧",
		},
	},
	LocaleJa: {
		noDeviceSelected:   "デバイスが選択されていません",
		engineNotStarted:   "エンジンが起動していません",
		invalidDeviceID:    "無効なデバイス ID です",
		unknownLightMode:   "不明なライトモードです: %q",
		noCustomImage:      "カスタム画像がまだインポートされていません",
		unknownPreset:      "不明なプリセットです: %q",
		colorIndexOutRange: "カラーインデックスが範囲外です: %d",
		readImageFailed:    "画像の読み込みに失敗しました: %v",
		decodeImageFailed:  "画像を解析できませんでした: %v",
		saveImageFailed:    "画像の保存に失敗しました: %v",
		defaultImageName:   "カスタム画像",
		unknownAction:      "不明な操作です: %q",
		invalidColor:       "無効なカラー値です: %q",
		invalidLatency:     "接続遅延は 20〜2000 ms の範囲で指定してください",
		manualModel:        "HomePod (手動)",
		invalidHost:        "有効な IP アドレスまたはホスト名を入力してください（http:// やポート番号は不要）",
		invalidPort:        "有効なポート番号を入力してください（1〜65535）",
		errDeviceMissing:   "選択した HomePod が見つからないか削除されました",
		errDeviceOfflineN:  "%s は現在オフラインです",
		errDeviceOffline:   "選択した HomePod は現在オフラインです",
		errStereoOffline:   "ステレオペアの HomePod がオフラインのため接続できません",
		errPwdRejectedN:    "%s により保存済みの AirPlay パスワードが拒否されました",
		errPwdRejected:     "AirPlay パスワードが正しくありません",
		errSavePassword:    "AirPlay パスワードの保存に失敗しました",
		errSaveReceiver:    "手動デバイス一覧の保存に失敗しました",
		errLocalReceiver:   "このデバイス自身を出力先にはできません",
		errFairPlay:        "このデバイスには FairPlay 認証が必要ですが現在未対応です",
		errEndpointMoved:   "デバイスの IP アドレスが変更されました。再スキャンしてから接続してください",
		errSessionOpenN:    "セッションの開始に失敗しました: %s",
		errSessionOpen:     "HomePod に接続できません。オンライン状態と IP/ポートを確認してください",
		errReconnectStop:   "自動再接続を停止しました。手動で再接続してください",
		errReceiverMissing: "デバイス記録が見つかりません",
		errDeletePassword:  "保存済みパスワードの削除に失敗しました",
		presets: map[string]string{
			"aurora": "オーロラ", "tide": "タイド", "sunset": "サンセット", "tundra": "ツンドラ",
			"cream": "クリーム", "amber": "アンバー", "crimson": "クリムゾン", "sakura": "サクラ",
			"yuzu": "ユズ", "pine": "パイン", "mint": "ミント", "frost": "フロスト",
			"blues": "ブルース", "berry": "ベリー", "neon": "ネオン", "mist": "ミスト",
		},
	},
	LocaleKo: {
		noDeviceSelected:   "기기가 선택되지 않았습니다",
		engineNotStarted:   "엔진이 시작되지 않았습니다",
		invalidDeviceID:    "잘못된 기기 ID입니다",
		unknownLightMode:   "알 수 없는 조명 모드입니다: %q",
		noCustomImage:      "사용자 지정 이미지를 아직 가져오지 않았습니다",
		unknownPreset:      "알 수 없는 프리셋입니다: %q",
		colorIndexOutRange: "색상 인덱스가 범위를 벗어났습니다: %d",
		readImageFailed:    "이미지 읽기 실패: %v",
		decodeImageFailed:  "이미지를 해석할 수 없습니다: %v",
		saveImageFailed:    "이미지 저장 실패: %v",
		defaultImageName:   "사용자 지정 이미지",
		unknownAction:      "알 수 없는 작업입니다: %q",
		invalidColor:       "잘못된 색상 값입니다: %q",
		invalidLatency:     "연결 지연 시간은 20–2000 ms 사이여야 합니다",
		manualModel:        "HomePod (수동)",
		invalidHost:        "유효한 IP 주소 또는 호스트 이름을 입력하세요 (http:// 및 포트 제외)",
		invalidPort:        "유효한 포트 번호를 입력하세요 (1-65535)",
		errDeviceMissing:   "선택한 HomePod가 없거나 제거되었습니다",
		errDeviceOfflineN:  "%s이(가) 현재 오프라인입니다",
		errDeviceOffline:   "선택한 HomePod가 현재 오프라인입니다",
		errStereoOffline:   "스테레오 쌍의 HomePod가 오프라인이어서 연결할 수 없습니다",
		errPwdRejectedN:    "%s에서 저장된 AirPlay 암호를 거부했습니다",
		errPwdRejected:     "AirPlay 암호가 올바르지 않습니다",
		errSavePassword:    "AirPlay 암호 저장에 실패했습니다",
		errSaveReceiver:    "수동 기기 목록 저장에 실패했습니다",
		errLocalReceiver:   "이 기기 자체는 출력 대상으로 지정할 수 없습니다",
		errFairPlay:        "이 기기는 FairPlay 인증이 필요하며 현재 지원되지 않습니다",
		errEndpointMoved:   "기기 네트워크 주소가 변경되었습니다. 다시 검색 후 연결하세요",
		errSessionOpenN:    "세션 연결 실패: %s",
		errSessionOpen:     "HomePod에 연결할 수 없습니다. 온라인 상태와 IP/포트를 확인하세요",
		errReconnectStop:   "자동 재연결이 중지되었습니다. 수동으로 다시 연결하세요",
		errReceiverMissing: "기기 기록을 찾을 수 없습니다",
		errDeletePassword:  "저장된 암호 삭제에 실패했습니다",
		presets: map[string]string{
			"aurora": "오로라", "tide": "타이드", "sunset": "선셋", "tundra": "툰드라",
			"cream": "크림", "amber": "앰버", "crimson": "크림슨", "sakura": "사쿠라",
			"yuzu": "유자", "pine": "파인", "mint": "민트", "frost": "프로스트",
			"blues": "블루스", "berry": "베리", "neon": "네온", "mist": "미스트",
		},
	},
	LocaleEn: {
		noDeviceSelected:   "No device selected",
		engineNotStarted:   "Engine has not started",
		invalidDeviceID:    "Invalid device ID",
		unknownLightMode:   "Unknown light mode %q",
		noCustomImage:      "No custom image imported yet",
		unknownPreset:      "Unknown preset %q",
		colorIndexOutRange: "Color index out of range: %d",
		readImageFailed:    "Failed to read image: %v",
		decodeImageFailed:  "Unable to decode image: %v",
		saveImageFailed:    "Failed to save image: %v",
		defaultImageName:   "Custom Image",
		unknownAction:      "Unknown action %q",
		invalidColor:       "Invalid color %q",
		invalidLatency:     "Connection latency must be between 20 and 2000 ms",
		manualModel:        "HomePod (Manual)",
		invalidHost:        "Enter a valid IP address or hostname (without http:// or port)",
		invalidPort:        "Enter a valid port number (1-65535)",
		errDeviceMissing:   "Selected HomePod does not exist or was removed",
		errDeviceOfflineN:  "%s is currently offline",
		errDeviceOffline:   "Selected HomePod is currently offline",
		errStereoOffline:   "A HomePod in the stereo pair is offline and cannot be connected",
		errPwdRejectedN:    "%s rejected the saved AirPlay password",
		errPwdRejected:     "Incorrect AirPlay password",
		errSavePassword:    "Failed to save AirPlay password",
		errSaveReceiver:    "Failed to save manual device list",
		errLocalReceiver:   "Cannot use this device as an output target",
		errFairPlay:        "This device requires FairPlay authorization, which is not supported",
		errEndpointMoved:   "Device network address changed; please rescan and reconnect",
		errSessionOpenN:    "Failed to open session: %s",
		errSessionOpen:     "Unable to connect to HomePod; verify it is online and IP/port are correct",
		errReconnectStop:   "Auto-reconnect stopped; please reconnect manually",
		errReceiverMissing: "Device record not found",
		errDeletePassword:  "Failed to delete saved password",
		presets: map[string]string{
			"aurora": "Aurora", "tide": "Tide", "sunset": "Sunset", "tundra": "Tundra",
			"cream": "Cream", "amber": "Amber", "crimson": "Crimson", "sakura": "Sakura",
			"yuzu": "Yuzu", "pine": "Pine", "mint": "Mint", "frost": "Frost",
			"blues": "Blues", "berry": "Berry", "neon": "Neon", "mist": "Mist",
		},
	},
}

func catalogFor(locale string) apiCatalog {
	key := NormalizeLocale(locale, LocaleZhHans)
	if cat, ok := catalogs[key]; ok {
		return cat
	}
	return catalogs[LocaleEn]
}

// PresetsForLocale returns all 16 curated presets with names localized for locale.
func PresetsForLocale(locale string) []Preset {
	cat := catalogFor(locale)
	out := Presets()
	for i := range out {
		if localized, ok := cat.presets[out[i].ID]; ok {
			out[i].Name = localized
		}
	}
	return out
}

func formatColorError(locale, hex string) error {
	return fmt.Errorf(catalogFor(locale).invalidColor, hex)
}
