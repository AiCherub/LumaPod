// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"fmt"
	"os"
	"strings"
	"sync"

	"lumapod/core/api"
)

type daemonCatalog struct {
	connectedToast            string
	stutterToast              string
	audioCaptureFailed        string
	controlChannelUnavailable string
	screenUnavailable         string
	invalidRequest            string
	disconnectFirst           string
	disconnectCurrentFirst    string
	deviceNotFound            string
	invalidIPv4               string
	invalidHostOrIP           string
	pairingExpired            string
	emptyImage                string
	imageTooLarge             string
	coverTooLarge             string
	unsupportedAction         string
}

var daemonCatalogs = map[string]daemonCatalog{
	api.LocaleZhHans: {
		connectedToast:            "已连接 %s",
		stutterToast:              "检测到音频卡顿（当前延迟 %s），可在 LumaPod「音频」页选择更高延迟",
		audioCaptureFailed:        "系统音频采集失败，已恢复本机输出",
		controlChannelUnavailable: "系统控制通道不可用，请重新连接",
		screenUnavailable:         "画面暂不可用，保留当前配色",
		invalidRequest:            "请求格式无效",
		disconnectFirst:           "请先断开设备",
		disconnectCurrentFirst:    "请先断开当前设备",
		deviceNotFound:            "找不到设备，请刷新",
		invalidIPv4:               "请输入有效的局域网 IPv4 地址",
		invalidHostOrIP:           "请输入有效的局域网 IPv4 地址或主机名",
		pairingExpired:            "配对请求已失效",
		emptyImage:                "图片数据为空",
		imageTooLarge:             "图片体积超过 10 MB",
		coverTooLarge:             "封面数据过大",
		unsupportedAction:         "不支持的操作",
	},
	api.LocaleZhHant: {
		connectedToast:            "已連線 %s",
		stutterToast:              "偵測到音訊卡頓（目前延遲 %s），可在 LumaPod「音訊」頁選擇更高延遲",
		audioCaptureFailed:        "系統音訊擷取失敗，已恢復本機輸出",
		controlChannelUnavailable: "系統控制通道無法使用，請重新連線",
		screenUnavailable:         "畫面暫時無法使用，保留目前配色",
		invalidRequest:            "請求格式無效",
		disconnectFirst:           "請先中斷裝置連線",
		disconnectCurrentFirst:    "請先中斷目前裝置連線",
		deviceNotFound:            "找不到裝置，請重新整理",
		invalidIPv4:               "請輸入有效的區域網路 IPv4 位址",
		invalidHostOrIP:           "請輸入有效的區域網路 IPv4 位址或主機名稱",
		pairingExpired:            "配對請求已失效",
		emptyImage:                "圖片資料為空",
		imageTooLarge:             "圖片大小超過 10 MB",
		coverTooLarge:             "封面資料過大",
		unsupportedAction:         "不支援的操作",
	},
	api.LocaleJa: {
		connectedToast:            "%s に接続しました",
		stutterToast:              "音声の途切れを検出しました（現在 %s）。LumaPod「オーディオ」で高い遅延を選択できます",
		audioCaptureFailed:        "システム音声キャプチャに失敗しました。本体出力に戻しました",
		controlChannelUnavailable: "システム制御チャネルを利用できません。再接続してください",
		screenUnavailable:         "画面を取得できないため現在の配色を維持しています",
		invalidRequest:            "リクエスト形式が無効です",
		disconnectFirst:           "先にデバイスを切断してください",
		disconnectCurrentFirst:    "先に現在のデバイスを切断してください",
		deviceNotFound:            "デバイスが見つかりません。更新してください",
		invalidIPv4:               "有効な LAN IPv4 アドレスを入力してください",
		invalidHostOrIP:           "有効な LAN IPv4 アドレスまたはホスト名を入力してください",
		pairingExpired:            "ペアリング要求の有効期限が切れました",
		emptyImage:                "画像データが空です",
		imageTooLarge:             "画像サイズが 10 MB を超えています",
		coverTooLarge:             "アートワークデータが大きすぎます",
		unsupportedAction:         "未対応の操作です",
	},
	api.LocaleKo: {
		connectedToast:            "%s에 연결됨",
		stutterToast:              "오디오 끊김 감지됨(현재 %s). LumaPod 「오디오」에서 더 높은 지연 시간을 선택해 보세요",
		audioCaptureFailed:        "시스템 오디오 캡처에 실패하여 기기 출력으로 복원했습니다",
		controlChannelUnavailable: "시스템 제어 채널을 사용할 수 없습니다. 다시 연결하세요",
		screenUnavailable:         "화면을 사용할 수 없어 현재 색상을 유지합니다",
		invalidRequest:            "요청 형식이 올바르지 않습니다",
		disconnectFirst:           "먼저 기기 연결을 해제하세요",
		disconnectCurrentFirst:    "먼저 현재 기기 연결을 해제하세요",
		deviceNotFound:            "기기를 찾을 수 없습니다. 새로고침하세요",
		invalidIPv4:               "유효한 LAN IPv4 주소를 입력하세요",
		invalidHostOrIP:           "유효한 LAN IPv4 주소 또는 호스트 이름을 입력하세요",
		pairingExpired:            "페어링 요청이 만료되었습니다",
		emptyImage:                "이미지 데이터가 비어 있습니다",
		imageTooLarge:             "이미지 크기가 10 MB를 초과합니다",
		coverTooLarge:             "앨범 커버 데이터가 너무 큽니다",
		unsupportedAction:         "지원하지 않는 작업입니다",
	},
	api.LocaleEn: {
		connectedToast:            "Connected to %s",
		stutterToast:              "Audio stutter detected (current latency %s). Try selecting a higher latency in LumaPod → Audio.",
		audioCaptureFailed:        "System audio capture failed; local output restored",
		controlChannelUnavailable: "System control channel unavailable; please reconnect",
		screenUnavailable:         "Screen unavailable; keeping current palette",
		invalidRequest:            "Invalid request format",
		disconnectFirst:           "Disconnect the device first",
		disconnectCurrentFirst:    "Disconnect the current device first",
		deviceNotFound:            "Device not found; please refresh",
		invalidIPv4:               "Enter a valid LAN IPv4 address",
		invalidHostOrIP:           "Enter a valid LAN IPv4 address or hostname",
		pairingExpired:            "Pairing request expired",
		emptyImage:                "Image data is empty",
		imageTooLarge:             "Image exceeds 10 MB",
		coverTooLarge:             "Album artwork data is too large",
		unsupportedAction:         "Unsupported action",
	},
}

var daemonLocaleState = struct {
	mu           sync.RWMutex
	override     string
	overridePath string
}{}

func configureLocaleStorage(path string) {
	daemonLocaleState.mu.Lock()
	daemonLocaleState.overridePath = path
	daemonLocaleState.mu.Unlock()
	if path == "" {
		return
	}
	if data, err := os.ReadFile(path); err == nil {
		raw := strings.TrimSpace(string(data))
		if raw != "" {
			daemonLocaleState.mu.Lock()
			daemonLocaleState.override = api.NormalizeLocale(raw, api.LocaleEn)
			daemonLocaleState.mu.Unlock()
		}
	}
}

// setDaemonLocale updates the runtime locale override ("" clears the override to
// follow Android system properties) and persists it when storage is configured.
func setDaemonLocale(tag string) string {
	trimmed := strings.TrimSpace(tag)
	var next string
	if trimmed != "" {
		next = api.NormalizeLocale(trimmed, api.LocaleEn)
	}
	daemonLocaleState.mu.Lock()
	daemonLocaleState.override = next
	path := daemonLocaleState.overridePath
	daemonLocaleState.mu.Unlock()

	if path != "" {
		if next == "" {
			_ = os.Remove(path)
		} else {
			_ = os.WriteFile(path, []byte(next+"\n"), 0o600)
		}
	}
	return effectiveLocale()
}

func effectiveLocale() string {
	daemonLocaleState.mu.RLock()
	ov := daemonLocaleState.override
	daemonLocaleState.mu.RUnlock()
	if ov != "" {
		return ov
	}
	return api.NormalizeLocale(detectSystemLocale(), api.LocaleEn)
}

func daemonCatFor(locale string) daemonCatalog {
	norm := api.NormalizeLocale(locale, api.LocaleEn)
	if cat, ok := daemonCatalogs[norm]; ok {
		return cat
	}
	return daemonCatalogs[api.LocaleEn]
}

func dcat() daemonCatalog {
	return daemonCatFor(effectiveLocale())
}

func formatConnectedToast(name, locale string) string {
	return fmt.Sprintf(daemonCatFor(locale).connectedToast, name)
}

func formatStutterToast(latencyLabel, locale string) string {
	return fmt.Sprintf(daemonCatFor(locale).stutterToast, latencyLabel)
}
