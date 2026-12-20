; SPDX-License-Identifier: GPL-3.0-only
; LumaPod Windows Installer (NSIS 3.x, Unicode, MultiUser)

Unicode True
ManifestDPIAware true
ManifestSupportedOS all

SetCompressor /SOLID lzma
SetCompressorDictSize 16

; --- Build-time parameters (overridden via makensis /D...) ---
!ifndef APP_VERSION
  !define APP_VERSION "1.1.0"
!endif
!ifndef APP_VI_VERSION
  !define APP_VI_VERSION "1.1.0.0"
!endif
!ifndef APP_EXE
  !define APP_EXE "..\..\..\dist\windows\LumaPod-Portable.exe"
!endif
!ifndef APP_ICON
  !define APP_ICON "..\assets\lumapod.ico"
!endif
!ifndef OUT_FILE
  !define OUT_FILE "..\..\..\dist\windows\LumaPod-Setup.exe"
!endif

!define APP_NAME "LumaPod"
!define APP_ID "LumaPod"
!define APP_PUBLISHER "Cherub"
!define APP_EXE_NAME "LumaPod.exe"
!define APP_UNINST_NAME "Uninstall.exe"
!define APP_TRAY_CLASS "LumaPodTrayWindow"
!define APP_UNINST_KEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\${APP_ID}"
!define APP_RUN_KEY "Software\Microsoft\Windows\CurrentVersion\Run"
!define APP_RUN_VALUE "LumaPod"

; --- MultiUser configuration (All Users vs Current User) ---
!define MULTIUSER_EXECUTIONLEVEL Highest
!define MULTIUSER_MUI
!define MULTIUSER_INSTALLMODE_COMMANDLINE
!define MULTIUSER_INSTALLMODE_INSTDIR "${APP_ID}"
!define MULTIUSER_USE_PROGRAMFILES64
!define MULTIUSER_INSTALLMODE_DEFAULT_CURRENTUSER
!define MULTIUSER_INSTALLMODEPAGE_SHOWUSERNAME
!define MULTIUSER_INSTALLMODE_INSTDIR_REGISTRY_KEY "${APP_UNINST_KEY}"
!define MULTIUSER_INSTALLMODE_INSTDIR_REGISTRY_VALUENAME "InstallLocation"
!define MULTIUSER_INSTALLMODE_DEFAULT_REGISTRY_KEY "${APP_UNINST_KEY}"
!define MULTIUSER_INSTALLMODE_DEFAULT_REGISTRY_VALUENAME "InstallMode"

!include "MultiUser.nsh"
!include "MUI2.nsh"
!include "LogicLib.nsh"
!include "FileFunc.nsh"
!include "nsDialogs.nsh"
!include "WinMessages.nsh"
!include "x64.nsh"

!insertmacro un.GetOptions

; --- Installer metadata ---
Name "${APP_NAME} ${APP_VERSION}"
OutFile "${OUT_FILE}"
BrandingText "${APP_NAME} ${APP_VERSION}"

; --- MUI2 appearance ---
!ifdef APP_ICON
  !define MUI_ICON "${APP_ICON}"
  !define MUI_UNICON "${APP_ICON}"
!endif
!define MUI_ABORTWARNING
!define MUI_COMPONENTSPAGE_NODESC
!define MUI_FINISHPAGE_RUN
!define MUI_FINISHPAGE_RUN_TEXT "$(FinishRunText)"
!define MUI_FINISHPAGE_RUN_FUNCTION LaunchApp

; --- Remember installer language per installation scope ---
!define MUI_LANGDLL_ALLLANGUAGES
!define MUI_LANGDLL_REGISTRY_ROOT "SHCTX"
!define MUI_LANGDLL_REGISTRY_KEY "${APP_UNINST_KEY}"
!define MUI_LANGDLL_REGISTRY_VALUENAME "InstallerLanguage"

; --- Installer pages ---
!insertmacro MULTIUSER_PAGE_INSTALLMODE
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_COMPONENTS
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH

; --- Uninstaller pages ---
UninstPage custom un.ConfirmPageCreate un.ConfirmPageLeave
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_UNPAGE_FINISH

; --- Languages (must follow page macros) ---
!insertmacro MUI_LANGUAGE "English"
!insertmacro MUI_LANGUAGE "SimpChinese"
!insertmacro MUI_LANGUAGE "TradChinese"
!insertmacro MUI_LANGUAGE "Japanese"
!insertmacro MUI_LANGUAGE "Korean"

!insertmacro MUI_RESERVEFILE_LANGDLL

; --- Localized installer & uninstaller strings ---
LangString FinishRunText ${LANG_ENGLISH} "Run ${APP_NAME}(&R)"
LangString FinishRunText ${LANG_SIMPCHINESE} "运行 ${APP_NAME}(&R)"
LangString FinishRunText ${LANG_TRADCHINESE} "執行 ${APP_NAME}(&R)"
LangString FinishRunText ${LANG_JAPANESE} "${APP_NAME} を実行(&R)"
LangString FinishRunText ${LANG_KOREAN} "${APP_NAME} 실행(&R)"

LangString SecCoreName ${LANG_ENGLISH} "${APP_NAME} Core Application (Required)"
LangString SecCoreName ${LANG_SIMPCHINESE} "${APP_NAME} 主程序（必需）"
LangString SecCoreName ${LANG_TRADCHINESE} "${APP_NAME} 主程式（必需）"
LangString SecCoreName ${LANG_JAPANESE} "${APP_NAME} 本体（必須）"
LangString SecCoreName ${LANG_KOREAN} "${APP_NAME} 기본 프로그램 (필수)"

LangString SecStartMenuName ${LANG_ENGLISH} "Add Start Menu Shortcut"
LangString SecStartMenuName ${LANG_SIMPCHINESE} "添加开始菜单项"
LangString SecStartMenuName ${LANG_TRADCHINESE} "建立開始功能表捷徑"
LangString SecStartMenuName ${LANG_JAPANESE} "スタートメニューにショートカットを作成"
LangString SecStartMenuName ${LANG_KOREAN} "시작 메뉴 바로 가기 추가"

LangString SecDesktopName ${LANG_ENGLISH} "Add Desktop Shortcut"
LangString SecDesktopName ${LANG_SIMPCHINESE} "添加桌面快捷方式"
LangString SecDesktopName ${LANG_TRADCHINESE} "建立桌面捷徑"
LangString SecDesktopName ${LANG_JAPANESE} "デスクトップにショートカットを作成"
LangString SecDesktopName ${LANG_KOREAN} "바탕 화면 바로 가기 추가"

LangString UninstHeaderTitle ${LANG_ENGLISH} "Uninstall ${APP_NAME}"
LangString UninstHeaderTitle ${LANG_SIMPCHINESE} "卸载 ${APP_NAME}"
LangString UninstHeaderTitle ${LANG_TRADCHINESE} "解除安裝 ${APP_NAME}"
LangString UninstHeaderTitle ${LANG_JAPANESE} "${APP_NAME} のアンインストール"
LangString UninstHeaderTitle ${LANG_KOREAN} "${APP_NAME} 제거"

LangString UninstHeaderSub ${LANG_ENGLISH} "Review uninstall details and optionally remove configuration and logs."
LangString UninstHeaderSub ${LANG_SIMPCHINESE} "确认卸载信息，并可选择是否删除配置及日志目录。"
LangString UninstHeaderSub ${LANG_TRADCHINESE} "確認解除安裝資訊，並可選擇是否刪除設定與記錄資料夾。"
LangString UninstHeaderSub ${LANG_JAPANESE} "アンインストール内容を確認し、必要に応じて設定・ログフォルダの削除を選択してください。"
LangString UninstHeaderSub ${LANG_KOREAN} "제거 정보를 확인하고 설정 및 로그 폴더 삭제 여부를 선택하세요."

LangString UninstScopeAllUsers ${LANG_ENGLISH} "All users (system-wide)"
LangString UninstScopeAllUsers ${LANG_SIMPCHINESE} "所有用户（系统安装）"
LangString UninstScopeAllUsers ${LANG_TRADCHINESE} "所有使用者（系統安裝）"
LangString UninstScopeAllUsers ${LANG_JAPANESE} "すべてのユーザー（システム全体）"
LangString UninstScopeAllUsers ${LANG_KOREAN} "모든 사용자 (시스템 전체)"

LangString UninstScopeCurrentUser ${LANG_ENGLISH} "Current user only"
LangString UninstScopeCurrentUser ${LANG_SIMPCHINESE} "仅当前用户"
LangString UninstScopeCurrentUser ${LANG_TRADCHINESE} "僅目前使用者"
LangString UninstScopeCurrentUser ${LANG_JAPANESE} "現在のユーザーのみ"
LangString UninstScopeCurrentUser ${LANG_KOREAN} "현재 사용자만"

LangString UninstIntro ${LANG_ENGLISH} "This will remove ${APP_NAME} application files, shortcuts, and uninstall registration from this PC."
LangString UninstIntro ${LANG_SIMPCHINESE} "将从本机移除 ${APP_NAME} 的程序文件、快捷方式和卸载信息。"
LangString UninstIntro ${LANG_TRADCHINESE} "將從本機移除 ${APP_NAME} 的程式檔案、捷徑與解除安裝資訊。"
LangString UninstIntro ${LANG_JAPANESE} "${APP_NAME} のプログラムファイル、ショートカット、アンインストール情報をこの PC から削除します。"
LangString UninstIntro ${LANG_KOREAN} "이 PC에서 ${APP_NAME} 프로그램 파일, 바로 가기 및 제거 정보를 삭제합니다."

LangString UninstScopeLabel ${LANG_ENGLISH} "Install scope: "
LangString UninstScopeLabel ${LANG_SIMPCHINESE} "安装范围："
LangString UninstScopeLabel ${LANG_TRADCHINESE} "安裝範圍："
LangString UninstScopeLabel ${LANG_JAPANESE} "インストール範囲："
LangString UninstScopeLabel ${LANG_KOREAN} "설치 범위: "

LangString UninstDirLabel ${LANG_ENGLISH} "Install folder: "
LangString UninstDirLabel ${LANG_SIMPCHINESE} "安装目录："
LangString UninstDirLabel ${LANG_TRADCHINESE} "安裝資料夾："
LangString UninstDirLabel ${LANG_JAPANESE} "インストール先："
LangString UninstDirLabel ${LANG_KOREAN} "설치 폴더: "

LangString UninstDeleteDataCheck ${LANG_ENGLISH} "Also remove configuration and logs folder"
LangString UninstDeleteDataCheck ${LANG_SIMPCHINESE} "同时删除配置及日志目录"
LangString UninstDeleteDataCheck ${LANG_TRADCHINESE} "同時刪除設定與記錄資料夾"
LangString UninstDeleteDataCheck ${LANG_JAPANESE} "設定およびログフォルダも削除する"
LangString UninstDeleteDataCheck ${LANG_KOREAN} "설정 및 로그 폴더도 함께 삭제"

LangString UninstDataExists ${LANG_ENGLISH} "Folder: $UninstUserDataDir$\r$\nContains app settings, paired device credentials, custom glow images, and diagnostic logs."
LangString UninstDataExists ${LANG_SIMPCHINESE} "目录：$UninstUserDataDir$\r$\n包含应用设置、已配对设备凭据、自定义灯效图片及诊断日志。"
LangString UninstDataExists ${LANG_TRADCHINESE} "資料夾：$UninstUserDataDir$\r$\n包含應用程式設定、已配對裝置憑證、自訂燈效圖片及診斷記錄。"
LangString UninstDataExists ${LANG_JAPANESE} "フォルダ：$UninstUserDataDir$\r$\nアプリ設定、ペアリング済みデバイス認証情報、カスタム画像、診断ログが含まれます。"
LangString UninstDataExists ${LANG_KOREAN} "폴더: $UninstUserDataDir$\r$\n앱 설정, 페어링된 기기 자격 증명, 사용자 지정 이미지 및 진단 로그가 포함되어 있습니다."

LangString UninstDataMissing ${LANG_ENGLISH} "Folder: $UninstUserDataDir (not currently present)"
LangString UninstDataMissing ${LANG_SIMPCHINESE} "目录：$UninstUserDataDir（当前未检测到该目录）"
LangString UninstDataMissing ${LANG_TRADCHINESE} "資料夾：$UninstUserDataDir（目前未偵測到此資料夾）"
LangString UninstDataMissing ${LANG_JAPANESE} "フォルダ：$UninstUserDataDir（現在このフォルダは存在しません）"
LangString UninstDataMissing ${LANG_KOREAN} "폴더: $UninstUserDataDir (현재 감지되지 않음)"

LangString UninstBtnText ${LANG_ENGLISH} "Uninstall(&U)"
LangString UninstBtnText ${LANG_SIMPCHINESE} "卸载(&U)"
LangString UninstBtnText ${LANG_TRADCHINESE} "解除安裝(&U)"
LangString UninstBtnText ${LANG_JAPANESE} "アンインストール(&U)"
LangString UninstBtnText ${LANG_KOREAN} "제거(&U)"

; --- Version info (must follow MUI_LANGUAGE) ---
VIProductVersion "${APP_VI_VERSION}"
VIAddVersionKey /LANG=${LANG_ENGLISH} "ProductName" "${APP_NAME}"
VIAddVersionKey /LANG=${LANG_ENGLISH} "FileDescription" "${APP_NAME} Windows Installer"
VIAddVersionKey /LANG=${LANG_ENGLISH} "FileVersion" "${APP_VERSION}"
VIAddVersionKey /LANG=${LANG_ENGLISH} "ProductVersion" "${APP_VERSION}"
VIAddVersionKey /LANG=${LANG_ENGLISH} "CompanyName" "${APP_PUBLISHER}"
VIAddVersionKey /LANG=${LANG_ENGLISH} "LegalCopyright" "GPL-3.0-only"

VIAddVersionKey /LANG=${LANG_SIMPCHINESE} "ProductName" "${APP_NAME}"
VIAddVersionKey /LANG=${LANG_SIMPCHINESE} "FileDescription" "${APP_NAME} Windows 安装程序"
VIAddVersionKey /LANG=${LANG_SIMPCHINESE} "FileVersion" "${APP_VERSION}"
VIAddVersionKey /LANG=${LANG_SIMPCHINESE} "ProductVersion" "${APP_VERSION}"
VIAddVersionKey /LANG=${LANG_SIMPCHINESE} "CompanyName" "${APP_PUBLISHER}"
VIAddVersionKey /LANG=${LANG_SIMPCHINESE} "LegalCopyright" "GPL-3.0-only"

VIAddVersionKey /LANG=${LANG_TRADCHINESE} "ProductName" "${APP_NAME}"
VIAddVersionKey /LANG=${LANG_TRADCHINESE} "FileDescription" "${APP_NAME} Windows 安裝程式"
VIAddVersionKey /LANG=${LANG_TRADCHINESE} "FileVersion" "${APP_VERSION}"
VIAddVersionKey /LANG=${LANG_TRADCHINESE} "ProductVersion" "${APP_VERSION}"
VIAddVersionKey /LANG=${LANG_TRADCHINESE} "CompanyName" "${APP_PUBLISHER}"
VIAddVersionKey /LANG=${LANG_TRADCHINESE} "LegalCopyright" "GPL-3.0-only"

VIAddVersionKey /LANG=${LANG_JAPANESE} "ProductName" "${APP_NAME}"
VIAddVersionKey /LANG=${LANG_JAPANESE} "FileDescription" "${APP_NAME} Windows インストーラー"
VIAddVersionKey /LANG=${LANG_JAPANESE} "FileVersion" "${APP_VERSION}"
VIAddVersionKey /LANG=${LANG_JAPANESE} "ProductVersion" "${APP_VERSION}"
VIAddVersionKey /LANG=${LANG_JAPANESE} "CompanyName" "${APP_PUBLISHER}"
VIAddVersionKey /LANG=${LANG_JAPANESE} "LegalCopyright" "GPL-3.0-only"

VIAddVersionKey /LANG=${LANG_KOREAN} "ProductName" "${APP_NAME}"
VIAddVersionKey /LANG=${LANG_KOREAN} "FileDescription" "${APP_NAME} Windows 설치 프로그램"
VIAddVersionKey /LANG=${LANG_KOREAN} "FileVersion" "${APP_VERSION}"
VIAddVersionKey /LANG=${LANG_KOREAN} "ProductVersion" "${APP_VERSION}"
VIAddVersionKey /LANG=${LANG_KOREAN} "CompanyName" "${APP_PUBLISHER}"
VIAddVersionKey /LANG=${LANG_KOREAN} "LegalCopyright" "GPL-3.0-only"

; --- Uninstaller variables ---
Var UninstDialog
Var UninstDeleteDataCheck
Var UninstDeleteData
Var UninstUserDataDir
Var UninstCmdParams
Var UninstOptVal

; --- Helper: gracefully stop running LumaPod tray instance ---
!macro StopRunningApp PREFIX
Function ${PREFIX}StopRunningApp
  Push $0
  Push $1
  Push $2

  ; Ask the hidden tray window to close gracefully so speakers unmute & logs flush.
  FindWindow $0 "${APP_TRAY_CLASS}" ""
  ${If} $0 != 0
    SendMessage $0 ${WM_CLOSE} 0 0 /TIMEOUT=3000
    StrCpy $1 0
    ${DoWhile} $1 < 12
      Sleep 250
      FindWindow $2 "${APP_TRAY_CLASS}" ""
      ${If} $2 == 0
        ${ExitDo}
      ${EndIf}
      IntOp $1 $1 + 1
    ${Loop}
  ${EndIf}

  ; Wait briefly for process teardown; force-close only if the executable is still locked.
  ${If} ${FileExists} "$INSTDIR\${APP_EXE_NAME}"
    ClearErrors
    FileOpen $2 "$INSTDIR\${APP_EXE_NAME}" a
    ${If} ${Errors}
      nsExec::Exec 'taskkill /F /IM "${APP_EXE_NAME}"'
      Pop $2
      Sleep 500
    ${Else}
      FileClose $2
    ${EndIf}
  ${EndIf}

  Pop $2
  Pop $1
  Pop $0
FunctionEnd
!macroend

!insertmacro StopRunningApp ""
!insertmacro StopRunningApp "un."

; --- Installer initialization ---
Function .onInit
  ${If} ${RunningX64}
    SetRegView 64
  ${EndIf}
  ; Preserve explicit /D=<dir> override across MULTIUSER_INIT.
  StrCpy $R0 $INSTDIR
  !insertmacro MULTIUSER_INIT
  ${If} $R0 != ""
    StrCpy $INSTDIR $R0
  ${EndIf}
  !insertmacro MUI_LANGDLL_DISPLAY
FunctionEnd

; --- Launch installed app at normal user privilege when installer is elevated ---
Function LaunchApp
  ${If} $MultiUser.Privileges == "Admin"
    Exec '"$WINDIR\explorer.exe" "$INSTDIR\${APP_EXE_NAME}"'
  ${Else}
    Exec '"$INSTDIR\${APP_EXE_NAME}"'
  ${EndIf}
FunctionEnd

; --- Installation sections ---
Section "$(SecCoreName)" SecCore
  SectionIn RO

  Call StopRunningApp

  SetOutPath "$INSTDIR"
  File "/oname=${APP_EXE_NAME}" "${APP_EXE}"
  WriteUninstaller "$INSTDIR\${APP_UNINST_NAME}"

  ; Estimate installed size in KB for Add/Remove Programs.
  ${GetSize} "$INSTDIR" "/S=0K" $0 $1 $2
  IntFmt $0 "0x%08X" $0

  ; Write Add/Remove Programs registration to HKLM (AllUsers) or HKCU (CurrentUser).
  WriteRegStr SHCTX "${APP_UNINST_KEY}" "DisplayName" "${APP_NAME}"
  WriteRegStr SHCTX "${APP_UNINST_KEY}" "DisplayVersion" "${APP_VERSION}"
  WriteRegStr SHCTX "${APP_UNINST_KEY}" "Publisher" "${APP_PUBLISHER}"
  WriteRegStr SHCTX "${APP_UNINST_KEY}" "DisplayIcon" "$INSTDIR\${APP_EXE_NAME},0"
  WriteRegStr SHCTX "${APP_UNINST_KEY}" "InstallLocation" "$INSTDIR"
  WriteRegStr SHCTX "${APP_UNINST_KEY}" "InstallMode" "$MultiUser.InstallMode"
  WriteRegStr SHCTX "${APP_UNINST_KEY}" "InstallerLanguage" "$LANGUAGE"
  WriteRegStr SHCTX "${APP_UNINST_KEY}" "UninstallString" '"$INSTDIR\${APP_UNINST_NAME}" /$MultiUser.InstallMode'
  WriteRegStr SHCTX "${APP_UNINST_KEY}" "QuietUninstallString" '"$INSTDIR\${APP_UNINST_NAME}" /$MultiUser.InstallMode /S'
  WriteRegDWORD SHCTX "${APP_UNINST_KEY}" "EstimatedSize" "$0"
  WriteRegDWORD SHCTX "${APP_UNINST_KEY}" "NoModify" 1
  WriteRegDWORD SHCTX "${APP_UNINST_KEY}" "NoRepair" 1

  ; If HKCU autostart was already enabled for LumaPod, keep its path up to date.
  ReadRegStr $1 HKCU "${APP_RUN_KEY}" "${APP_RUN_VALUE}"
  ${If} $1 != ""
    WriteRegStr HKCU "${APP_RUN_KEY}" "${APP_RUN_VALUE}" '"$INSTDIR\${APP_EXE_NAME}" --autostart'
  ${EndIf}
SectionEnd

Section "$(SecStartMenuName)" SecStartMenu
  SetOutPath "$INSTDIR"
  CreateShortCut "$SMPROGRAMS\${APP_NAME}.lnk" "$INSTDIR\${APP_EXE_NAME}" "" "$INSTDIR\${APP_EXE_NAME}" 0 SW_SHOWNORMAL "" "${APP_NAME}"
  WriteRegStr SHCTX "${APP_UNINST_KEY}" "StartMenuShortcut" "$SMPROGRAMS\${APP_NAME}.lnk"
SectionEnd

Section "$(SecDesktopName)" SecDesktop
  SetOutPath "$INSTDIR"
  CreateShortCut "$DESKTOP\${APP_NAME}.lnk" "$INSTDIR\${APP_EXE_NAME}" "" "$INSTDIR\${APP_EXE_NAME}" 0 SW_SHOWNORMAL "" "${APP_NAME}"
  WriteRegStr SHCTX "${APP_UNINST_KEY}" "DesktopShortcut" "$DESKTOP\${APP_NAME}.lnk"
SectionEnd

; --- Uninstaller initialization ---
Function un.onInit
  ${If} ${RunningX64}
    SetRegView 64
  ${EndIf}

  StrCpy $UninstDeleteData "0"
  ; Preserve the actual directory of Uninstall.exe before MULTIUSER_UNINIT may override $INSTDIR.
  StrCpy $R0 $INSTDIR

  !insertmacro MULTIUSER_UNINIT

  ; If neither /AllUsers nor /CurrentUser was passed explicitly, match the
  ; uninstaller's own directory against HKCU / HKLM InstallLocation.
  ${un.GetParameters} $UninstCmdParams
  ClearErrors
  ${un.GetOptions} $UninstCmdParams "/AllUsers" $UninstOptVal
  ${If} ${Errors}
    ClearErrors
    ${un.GetOptions} $UninstCmdParams "/CurrentUser" $UninstOptVal
    ${If} ${Errors}
      ReadRegStr $0 HKCU "${APP_UNINST_KEY}" "InstallLocation"
      ${If} $0 == $R0
        Call un.MultiUser.InstallMode.CurrentUser
      ${Else}
        ReadRegStr $0 HKLM "${APP_UNINST_KEY}" "InstallLocation"
        ${If} $0 == $R0
          Call un.MultiUser.InstallMode.AllUsers
        ${EndIf}
      ${EndIf}
    ${EndIf}
  ${EndIf}

  ${If} $INSTDIR == ""
    StrCpy $INSTDIR $R0
  ${EndIf}

  ; Support silent deletion of config & log dir via /DeleteData.
  ClearErrors
  ${un.GetOptions} $UninstCmdParams "/DeleteData" $UninstOptVal
  ${IfNot} ${Errors}
    StrCpy $UninstDeleteData "1"
  ${EndIf}

  ; Always resolve %APPDATA%\LumaPod under the current user's roaming AppData
  ; (in AllUsers mode, $APPDATA would otherwise point to C:\ProgramData).
  ${If} $MultiUser.InstallMode == "AllUsers"
    SetShellVarContext current
    StrCpy $UninstUserDataDir "$APPDATA\${APP_ID}"
    SetShellVarContext all
  ${Else}
    StrCpy $UninstUserDataDir "$APPDATA\${APP_ID}"
  ${EndIf}

  !insertmacro MUI_UNGETLANGUAGE
FunctionEnd

; --- Custom uninstaller confirmation page with optional config/log cleanup ---
Function un.ConfirmPageCreate
  !insertmacro MUI_HEADER_TEXT "$(UninstHeaderTitle)" "$(UninstHeaderSub)"

  nsDialogs::Create 1018
  Pop $UninstDialog
  ${If} $UninstDialog == error
    Abort
  ${EndIf}

  ${If} $MultiUser.InstallMode == "AllUsers"
    StrCpy $0 "$(UninstScopeAllUsers)"
  ${Else}
    StrCpy $0 "$(UninstScopeCurrentUser)"
  ${EndIf}

  ${NSD_CreateLabel} 0 4u 100% 18u "$(UninstIntro)"
  Pop $1

  ${NSD_CreateLabel} 0 26u 100% 12u "$(UninstScopeLabel)$0"
  Pop $1

  ${NSD_CreateLabel} 0 40u 100% 24u "$(UninstDirLabel)$INSTDIR"
  Pop $1

  ${NSD_CreateCheckbox} 0 72u 100% 14u "$(UninstDeleteDataCheck)"
  Pop $UninstDeleteDataCheck
  ${If} $UninstDeleteData == "1"
    ${NSD_Check} $UninstDeleteDataCheck
  ${EndIf}

  ${If} ${FileExists} "$UninstUserDataDir\*.*"
    ${NSD_CreateLabel} 12u 89u -12u 34u "$(UninstDataExists)"
  ${Else}
    ${NSD_CreateLabel} 12u 89u -12u 34u "$(UninstDataMissing)"
  ${EndIf}
  Pop $1

  ; Change Next button label to Uninstall.
  GetDlgItem $2 $HWNDPARENT 1
  SendMessage $2 ${WM_SETTEXT} 0 "STR:$(UninstBtnText)"

  nsDialogs::Show
FunctionEnd

Function un.ConfirmPageLeave
  ${NSD_GetState} $UninstDeleteDataCheck $0
  ${If} $0 == ${BST_CHECKED}
    StrCpy $UninstDeleteData "1"
  ${Else}
    StrCpy $UninstDeleteData "0"
  ${EndIf}
FunctionEnd

; --- Uninstallation section ---
Section "Uninstall"
  Call un.StopRunningApp

  ; Remove shortcuts recorded at install time and default shortcut locations.
  ReadRegStr $0 SHCTX "${APP_UNINST_KEY}" "StartMenuShortcut"
  ${If} $0 != ""
    Delete "$0"
  ${EndIf}
  Delete "$SMPROGRAMS\${APP_NAME}.lnk"

  ReadRegStr $0 SHCTX "${APP_UNINST_KEY}" "DesktopShortcut"
  ${If} $0 != ""
    Delete "$0"
  ${EndIf}
  Delete "$DESKTOP\${APP_NAME}.lnk"

  ; Remove installed binaries only; remove $INSTDIR only if empty.
  Delete "$INSTDIR\${APP_EXE_NAME}"
  Delete "$INSTDIR\${APP_UNINST_NAME}"
  RMDir "$INSTDIR"

  ; Remove Add/Remove Programs registration.
  DeleteRegKey SHCTX "${APP_UNINST_KEY}"

  ; Remove HKCU autostart entry if it points to this installation.
  ReadRegStr $1 HKCU "${APP_RUN_KEY}" "${APP_RUN_VALUE}"
  ${If} $1 != ""
    ${UnStrStr} $2 $1 "$INSTDIR\${APP_EXE_NAME}"
    ${If} $2 != ""
      DeleteRegValue HKCU "${APP_RUN_KEY}" "${APP_RUN_VALUE}"
    ${EndIf}
  ${EndIf}

  ; Optionally remove user configuration and diagnostic logs directory.
  ${If} $UninstDeleteData == "1"
  ${AndIf} $UninstUserDataDir != ""
    RMDir /r "$UninstUserDataDir"
  ${EndIf}
SectionEnd
