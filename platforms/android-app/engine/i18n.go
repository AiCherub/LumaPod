// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"fmt"
	"sync"

	"lumapod/core/api"
)

type engineI18n struct {
	mu     sync.RWMutex
	locale string
}

var engLocale = &engineI18n{locale: api.LocaleEn}

func setEngineLocale(tag string) string {
	norm := api.NormalizeLocale(tag, api.LocaleEn)
	engLocale.mu.Lock()
	engLocale.locale = norm
	engLocale.mu.Unlock()
	return norm
}

func currentEngineLocale() string {
	engLocale.mu.RLock()
	loc := engLocale.locale
	engLocale.mu.RUnlock()
	return loc
}

type engineCatalog struct {
	invalidInit      string
	invalidVaultKey  string
	initVaultFailed  string
	pcmStartFailed   string
	ctrlInitFailed   string
	engineStartFail  string
	invalidCmdFormat string
	unsupportedOp    string
}

var engineCatalogs = map[string]engineCatalog{
	api.LocaleZhHans: {
		invalidInit:      "引擎初始化消息无效",
		invalidVaultKey:  "凭据密钥格式无效",
		initVaultFailed:  "初始化凭据加密库失败: %v",
		pcmStartFailed:   "音频通道启动失败: %v",
		ctrlInitFailed:   "控制器初始化失败: %v",
		engineStartFail:  "引擎启动失败: %v",
		invalidCmdFormat: "无效指令格式",
		unsupportedOp:    "不支持的操作 %q",
	},
	api.LocaleZhHant: {
		invalidInit:      "引擎初始化訊息無效",
		invalidVaultKey:  "憑證金鑰格式無效",
		initVaultFailed:  "初始化憑證加密庫失敗：%v",
		pcmStartFailed:   "音訊通道啟動失敗：%v",
		ctrlInitFailed:   "控制器初始化失敗：%v",
		engineStartFail:  "引擎啟動失敗：%v",
		invalidCmdFormat: "無效指令格式",
		unsupportedOp:    "不支援的操作 %q",
	},
	api.LocaleJa: {
		invalidInit:      "エンジンの初期化メッセージが無効です",
		invalidVaultKey:  "認証キーの形式が無効です",
		initVaultFailed:  "認証情報ボールトの初期化に失敗しました: %v",
		pcmStartFailed:   "オーディオチャネルの起動に失敗しました: %v",
		ctrlInitFailed:   "コントローラーの初期化に失敗しました: %v",
		engineStartFail:  "エンジンの起動に失敗しました: %v",
		invalidCmdFormat: "コマンド形式が無効です",
		unsupportedOp:    "未対応の操作です: %q",
	},
	api.LocaleKo: {
		invalidInit:      "엔진 초기화 메시지가 올바르지 않습니다",
		invalidVaultKey:  "자격 증명 키 형식이 올바르지 않습니다",
		initVaultFailed:  "자격 증명 저장소 초기화 실패: %v",
		pcmStartFailed:   "오디오 채널 시작 실패: %v",
		ctrlInitFailed:   "컨트롤러 초기화 실패: %v",
		engineStartFail:  "엔진 시작 실패: %v",
		invalidCmdFormat: "잘못된 명령 형식입니다",
		unsupportedOp:    "지원하지 않는 작업입니다: %q",
	},
	api.LocaleEn: {
		invalidInit:      "Invalid engine initialization message",
		invalidVaultKey:  "Invalid credential vault key format",
		initVaultFailed:  "Failed to initialize credential vault: %v",
		pcmStartFailed:   "Failed to start audio channel: %v",
		ctrlInitFailed:   "Failed to initialize controller: %v",
		engineStartFail:  "Failed to start engine: %v",
		invalidCmdFormat: "Invalid command format",
		unsupportedOp:    "Unsupported action %q",
	},
}

func engCat() engineCatalog {
	if cat, ok := engineCatalogs[currentEngineLocale()]; ok {
		return cat
	}
	return engineCatalogs[api.LocaleEn]
}

func engErrf(format string, args ...any) string {
	return fmt.Sprintf(format, args...)
}
