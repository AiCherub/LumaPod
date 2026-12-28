#!/system/bin/sh
MODDIR=${0%/*}
MOD_APK="$MODDIR/system/app/LumaPod/LumaPod.apk"
SYS_APK=/system/app/LumaPod/LumaPod.apk
PKG=com.lumapod
STATE=/data/adb/lumapod
PATH="/system/bin:/system/xbin:/vendor/bin:${PATH:-}"
export PATH
umask 077
mkdir -p "$STATE" || exit 1
chmod 700 "$STATE"
# Some vendor builds invoke late_start twice during a single boot.
if command -v flock >/dev/null 2>&1; then
  exec 9>"$STATE/service.lock"
  flock -n 9 || exit 0
fi
[ ! -f "$STATE/service.log" ] || mv -f "$STATE/service.log" "$STATE/service.old"
exec >>"$STATE/service.log" 2>&1

CR=$(printf '\r')

# Run Binder-backed CLI tools (pm/cmd/dumpsys) with stdin=/dev/null and stderr
# attached to the command-substitution pipe so system_server never receives an
# adb_data_file descriptor (which SELinux rejects with FAILED_TRANSACTION).
run_pm() {
  if command -v pm >/dev/null 2>&1; then
    pm "$@" </dev/null 2>&1
  elif command -v cmd >/dev/null 2>&1; then
    cmd package "$@" </dev/null 2>&1
  else
    return 127
  fi
}

controller_path_ok() {
  ACTIVE_APK=
  _raw=$(run_pm path --user 0 "$PKG")
  case "$_raw" in
    *package:*) ;;
    *) _raw=$(run_pm path "$PKG") ;;
  esac
  LAST_PATH_OUT=$_raw
  _ifs=$IFS
  IFS='
'
  set -f
  for _line in $_raw; do
    _line=${_line%"$CR"}
    case "$_line" in
      package:*)
        _cand=${_line#package:}
        if [ "$_cand" = "$SYS_APK" ] && [ -f "$SYS_APK" ] && cmp -s "$MOD_APK" "$SYS_APK"; then
          ACTIVE_APK=$_cand
          set +f
          IFS=$_ifs
          return 0
        fi
        # Also accept an identical APK installed in /data/app (e.g. user
        # installed the matching standalone APK, or KernelSU without a
        # metamodule installed it via the fallback path below).
        if [ -f "$_cand" ] && cmp -s "$MOD_APK" "$_cand"; then
          ACTIVE_APK=$_cand
          set +f
          IFS=$_ifs
          return 0
        fi
        ;;
    esac
  done
  set +f
  IFS=$_ifs
  return 1
}

pm_ready() {
  _out=$(run_pm path android)
  case "$_out" in
    *package:*) return 0 ;;
  esac
  return 1
}

install_fallback_apk() {
  _tmp=/data/local/tmp/lumapod-install.apk
  rm -f "$_tmp"
  # Redirect into /data/local/tmp so the staged file inherits shell_data_file
  # rather than /data/adb's adb_data_file SELinux context.
  if ! cat "$MOD_APK" >"$_tmp"; then
    rm -f "$_tmp"
    echo "Failed to stage fallback controller APK"
    return 1
  fi
  chmod 644 "$_tmp"
  _out=$(run_pm install -r --user 0 "$_tmp")
  _rc=$?
  rm -f "$_tmp"
  echo "Fallback controller install (rc=$_rc): $_out"
  case "$_out" in
    *Success*) return 0 ;;
  esac
  if ! cat "$MOD_APK" >"$_tmp"; then
    rm -f "$_tmp"
    return 1
  fi
  chmod 644 "$_tmp"
  _out=$(run_pm install -r "$_tmp")
  _rc=$?
  rm -f "$_tmp"
  echo "Fallback controller install retry (rc=$_rc): $_out"
  case "$_out" in
    *Success*) return 0 ;;
  esac
  return 1
}

resolve_app_uid() {
  APP_UID=
  # 1. Preferred: pm list packages -U (pure POSIX parsing, no awk dependency).
  _raw=$(run_pm list packages -U --user 0 "$PKG")
  case "$_raw" in
    *"package:$PKG"*) ;;
    *) _raw=$(run_pm list packages -U "$PKG") ;;
  esac
  LAST_UID_OUT=$_raw
  _ifs=$IFS
  IFS='
'
  set -f
  for _line in $_raw; do
    _line=${_line%"$CR"}
    case "$_line" in
      "package:$PKG "*uid:*)
        _uid=${_line#*uid:}
        _uid=${_uid%%[!0-9]*}
        case "$_uid" in
          ''|*[!0-9]*) ;;
          *)
            if [ "$_uid" -ge 10000 ] && [ "$_uid" -le 19999 ]; then
              APP_UID=$_uid
              set +f
              IFS=$_ifs
              return 0
            fi
            ;;
        esac
        ;;
    esac
  done
  set +f
  IFS=$_ifs

  # 2. Fallback: dumpsys package (Android 9-12 userId=, Android 13+ appId=).
  if command -v dumpsys >/dev/null 2>&1; then
    _dump=$(dumpsys package "$PKG" </dev/null 2>&1)
    _ifs=$IFS
    IFS='
'
    set -f
    for _line in $_dump; do
      _line=${_line%"$CR"}
      case "$_line" in
        *appId=*)  _uid=${_line#*appId=} ;;
        *userId=*) _uid=${_line#*userId=} ;;
        *) continue ;;
      esac
      _uid=${_uid%%[!0-9]*}
      case "$_uid" in
        ''|*[!0-9]*) ;;
        *)
          if [ "$_uid" -ge 10000 ] && [ "$_uid" -le 19999 ]; then
            APP_UID=$_uid
            set +f
            IFS=$_ifs
            return 0
          fi
          ;;
      esac
    done
    set +f
    IFS=$_ifs
  fi

  # 3. Fallback: /data/system/packages.list.
  if [ -r /data/system/packages.list ]; then
    while read -r _p _u _rest; do
      if [ "$_p" = "$PKG" ]; then
        case "$_u" in
          ''|*[!0-9]*) ;;
          *)
            if [ "$_u" -ge 10000 ] && [ "$_u" -le 19999 ]; then
              APP_UID=$_u
              return 0
            fi
            ;;
        esac
      fi
    done </data/system/packages.list
  fi
  return 1
}

has_ipv4_route() {
  command -v ip >/dev/null 2>&1 || return 0
  ip -4 route show </dev/null 2>/dev/null | grep -q ' src ' && return 0
  ip -4 addr show scope global </dev/null 2>/dev/null | grep -q ' inet ' && return 0
  return 1
}

while [ "$(getprop sys.boot_completed)" != 1 ]; do sleep 2; done
if [ ! -f "$MOD_APK" ]; then
  echo "LumaPod module APK missing"
  exit 1
fi

OVERLAY_OK=0
if [ -f "$SYS_APK" ] && cmp -s "$MOD_APK" "$SYS_APK"; then
  OVERLAY_OK=1
fi

count=0
while [ "$count" -lt 30 ] && ! pm_ready; do
  count=$((count+1))
  sleep 2
done

count=0
APP_UID=
ACTIVE_APK=
LAST_PATH_OUT=
LAST_UID_OUT=
FALLBACK_TRIED=0
while [ "$count" -lt 30 ]; do
  if controller_path_ok && resolve_app_uid; then
    break
  fi
  if [ "$OVERLAY_OK" -eq 0 ] && [ "$FALLBACK_TRIED" -eq 0 ]; then
    FALLBACK_TRIED=1
    echo "System overlay unavailable; installing module controller APK via pm"
    install_fallback_apk
    if controller_path_ok && resolve_app_uid; then
      break
    fi
  fi
  count=$((count+1))
  sleep 2
done
if [ "$count" -ge 30 ] || [ -z "$APP_UID" ] || [ -z "$ACTIVE_APK" ]; then
  echo "System controller not registered (overlay=$OVERLAY_OK, path=[$LAST_PATH_OUT], uid=[$LAST_UID_OUT])"
  exit 1
fi

# boot_completed can precede DHCP. A saved manual IP connects immediately
# when the engine starts, so give the interface time to obtain a route.
count=0
while [ "$count" -lt 15 ] && ! has_ipv4_route; do
  count=$((count+1))
  sleep 1
done

echo "Starting lumapodd (uid=$APP_UID, apk=$ACTIVE_APK)"
# Retry transient boot failures, but never continually crash-loop.
tries=0
while [ "$tries" -lt 4 ] && [ ! -f "$MODDIR/disable" ] && [ ! -f "$MODDIR/remove" ]; do
  "$MODDIR/lumapodd" "$APP_UID" "$ACTIVE_APK" </dev/null && exit 0
  tries=$((tries+1))
  sleep 10
done
