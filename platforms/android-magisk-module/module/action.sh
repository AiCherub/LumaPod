#!/system/bin/sh
# Isolate am from any file-backed stdout/stderr under /data/adb/ (SELinux Binder FD check).
out=$(am start --user 0 -n com.lumapod/.ui.MainActivity </dev/null 2>&1)
rc=$?
[ -n "$out" ] && printf '%s\n' "$out"
exit "$rc"
