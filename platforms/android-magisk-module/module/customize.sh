#!/system/bin/sh

detect_lang() {
  raw=$(getprop persist.sys.locale)
  [ -n "$raw" ] || raw=$(getprop ro.product.locale)
  if [ -z "$raw" ]; then
    l=$(getprop persist.sys.language)
    c=$(getprop persist.sys.country)
    [ -n "$l" ] && raw="${l}${c:+-$c}"
  fi
  if [ -z "$raw" ]; then
    l=$(getprop ro.product.locale.language)
    c=$(getprop ro.product.locale.region)
    [ -n "$l" ] && raw="${l}${c:+-$c}"
  fi
  low=$(printf '%s' "$raw" | tr '[:upper:]_' '[:lower:]-')
  case "$low" in
    zh-hant*|zh-tw*|zh-hk*|zh-mo*) echo "zh-Hant" ;;
    zh*) echo "zh-Hans" ;;
    ja*) echo "ja" ;;
    ko*) echo "ko" ;;
    *)   echo "en" ;;
  esac
}

LANG_CODE=$(detect_lang)

case "$LANG_CODE" in
  zh-Hans)
    MSG_ANDROID9="! LumaPod 需要 Android 9 及以上系统"
    MSG_BAD_ABI="! 不支持的 CPU 架构:"
    MSG_NO_BIN="! 缺少对应架构的守护程序:"
    MSG_NO_APK="! 缺少控制器 APK"
    MSG_ARCH="- 正在安装 LumaPod，目标架构:"
    MSG_SELECT_FAIL="! 无法部署守护程序"
    MSG_DONE="- 安装完成，请重启设备后打开 LumaPod"
    MODULE_DESC="Android 系统音频转发至 HomePod，支持 AudioPolicy 全系统混音、系统音量联动、跟随画面/专辑封面取色与开机重连。"
    ;;
  zh-Hant)
    MSG_ANDROID9="! LumaPod 需要 Android 9 及以上系統"
    MSG_BAD_ABI="! 不支援的 CPU 架構："
    MSG_NO_BIN="! 缺少對應架構的守護程式："
    MSG_NO_APK="! 缺少控制器 APK"
    MSG_ARCH="- 正在安裝 LumaPod，目標架構："
    MSG_SELECT_FAIL="! 無法部署守護程式"
    MSG_DONE="- 安裝完成，請重新開機後開啟 LumaPod"
    MODULE_DESC="Android 系統音訊轉發至 HomePod，支援 AudioPolicy 全系統混音、系統音量連動、跟隨畫面/專輯封面取色與開機重連。"
    ;;
  ja)
    MSG_ANDROID9="! LumaPod には Android 9 以上が必要です"
    MSG_BAD_ABI="! 未対応の ABI:"
    MSG_NO_BIN="! 対象 ABI のバイナリが見つかりません:"
    MSG_NO_APK="! コントローラー APK が見つかりません"
    MSG_ARCH="- LumaPod をインストール中:"
    MSG_SELECT_FAIL="! デーモンを選択できません"
    MSG_DONE="- 再起動後に LumaPod を開いてください"
    MODULE_DESC="Android システム音声を HomePod へ転送。AudioPolicy 全体ミックス・音量連動・画面/アルバムアート連動ライト・起動時自動再接続に対応。"
    ;;
  ko)
    MSG_ANDROID9="! LumaPod는 Android 9 이상이 필요합니다"
    MSG_BAD_ABI="! 지원하지 않는 ABI:"
    MSG_NO_BIN="! 해당 ABI용 바이너리가 없습니다:"
    MSG_NO_APK="! 컨트롤러 APK가 없습니다"
    MSG_ARCH="- LumaPod 설치 중:"
    MSG_SELECT_FAIL="! 데몬을 선택할 수 없습니다"
    MSG_DONE="- 재부팅 후 LumaPod를 실행하세요"
    MODULE_DESC="Android 시스템 오디오를 HomePod로 전달합니다. AudioPolicy 전체 믹싱, 볼륨 연동, 화면/앨범 커버 무드등 및 부팅 자동 재연결을 지원합니다."
    ;;
  *)
    MSG_ANDROID9="! LumaPod requires Android 9+"
    MSG_BAD_ABI="! Unsupported ABI:"
    MSG_NO_BIN="! Missing binary for"
    MSG_NO_APK="! Missing controller APK"
    MSG_ARCH="- LumaPod for"
    MSG_SELECT_FAIL="! Cannot select daemon"
    MSG_DONE="- Reboot, then open LumaPod"
    MODULE_DESC="Forward Android system audio to HomePod with AudioPolicy full-system mixing, volume sync, screen/album glow, and auto-reconnect."
    ;;
esac

[ "$API" -ge 28 ] || abort "$MSG_ANDROID9"
ABI=$(getprop ro.product.cpu.abi)
if [ -z "$ABI" ]; then
  ABI=$(getprop ro.product.cpu.abilist)
  ABI=${ABI%%,*}
fi
if [ -z "$ABI" ]; then
  case "${ARCH:-}" in
    arm)   ABI=armeabi-v7a ;;
    arm64) ABI=arm64-v8a ;;
    x86)   ABI=x86 ;;
    x64)   ABI=x86_64 ;;
  esac
fi
case "$ABI" in
  armeabi-v7a) ISA=arm ;;
  arm64-v8a)   ISA=arm64 ;;
  x86)         ISA=x86 ;;
  x86_64)      ISA=x86_64 ;;
  *) abort "$MSG_BAD_ABI $ABI" ;;
esac
[ -f "$MODPATH/bin/$ABI/lumapodd" ] || abort "$MSG_NO_BIN $ABI"
[ -f "$MODPATH/system/app/LumaPod/LumaPod.apk" ] || abort "$MSG_NO_APK"
ui_print "$MSG_ARCH $ABI"
mv "$MODPATH/bin/$ABI/lumapodd" "$MODPATH/lumapodd" || abort "$MSG_SELECT_FAIL"
rm -rf "$MODPATH/bin"
mkdir -p "$MODPATH/system/app/LumaPod/lib/$ISA"
unzip -o -j "$MODPATH/system/app/LumaPod/LumaPod.apk" "lib/$ABI/*" -d "$MODPATH/system/app/LumaPod/lib/$ISA" >/dev/null 2>&1 || true
set_perm_recursive "$MODPATH/system/app/LumaPod/lib" 0 0 0755 0755
set_perm "$MODPATH/lumapodd" 0 0 0755
set_perm "$MODPATH/service.sh" 0 0 0755
set_perm "$MODPATH/action.sh" 0 0 0755
set_perm "$MODPATH/uninstall.sh" 0 0 0755

# Localize module.prop description for the device's system language.
if [ -f "$MODPATH/module.prop" ]; then
  TMP_PROP="$MODPATH/module.prop.tmp"
  grep -v '^description=' "$MODPATH/module.prop" > "$TMP_PROP" 2>/dev/null || true
  printf 'description=%s\n' "$MODULE_DESC" >> "$TMP_PROP"
  mv -f "$TMP_PROP" "$MODPATH/module.prop"
  set_perm "$MODPATH/module.prop" 0 0 0644
fi

rm -f /data/system/package_cache/*/LumaPod-* /data/system/package_cache/*/com.lumapod-* 2>/dev/null || true
ui_print "$MSG_DONE"
