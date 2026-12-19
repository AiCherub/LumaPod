#!/usr/bin/env bash
set -euo pipefail

SDK="${ANDROID_HOME:-${ANDROID_SDK_ROOT:-}}"
JDK="${JAVA_HOME:-}"
GRADLE_BIN="${GRADLE_BIN:-gradle}"
GO_BIN="${GO_BIN:-go}"
KEYSTORE="$HOME/.android/lumapod.p12"
APK_INPUT=""
BUILD_TOOLS="34.0.0"

while [[ $# -gt 0 ]]; do
  case "$1" in
    --sdk) SDK="$2"; shift 2 ;;
    --jdk) JDK="$2"; shift 2 ;;
    --gradle) GRADLE_BIN="$2"; shift 2 ;;
    --go) GO_BIN="$2"; shift 2 ;;
    --keystore) KEYSTORE="$2"; shift 2 ;;
    --apk) APK_INPUT="$2"; shift 2 ;;
    --build-tools) BUILD_TOOLS="$2"; shift 2 ;;
    *) echo "Unknown option: $1" >&2; exit 1 ;;
  esac
done

if [[ -z "$SDK" || -z "$JDK" ]]; then
  echo "Specify --sdk and --jdk (Android SDK and JDK 17)" >&2
  exit 1
fi

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
PROJECT="$ROOT/platforms/android-magisk-module"
APP_PROJECT="$ROOT/platforms/android-app"
DIST="$ROOT/dist/android-magisk-module"
WORK="$DIST/build"
STAGE="$WORK/module"
TARGET="$DIST/LumaPod-Magisk.zip"

TOOLS="$SDK/build-tools/$BUILD_TOOLS"
JAVA_BIN="$JDK/bin"

mkdir -p "$DIST"
if [[ -e "$WORK" ]]; then
  if [[ -L "$WORK" ]]; then
    echo "Unsafe staging path $WORK" >&2
    exit 1
  fi
  rm -rf "$WORK"
fi
mkdir -p "$STAGE/system/app/LumaPod"
APK="$STAGE/system/app/LumaPod/LumaPod.apk"

ABIS=("armeabi-v7a:arm" "arm64-v8a:arm64" "x86:386" "x86_64:amd64")

if [[ -z "$APK_INPUT" ]]; then
  if [[ ! -f "$KEYSTORE" ]]; then
    mkdir -p "$(dirname "$KEYSTORE")"
    if [[ -z "${LUMAPOD_STORE_PASS:-}" ]]; then
      LUMAPOD_STORE_PASS="$(openssl rand -base64 32 | tr -d '\n')"
      printf '%s' "$LUMAPOD_STORE_PASS" > "$KEYSTORE.pass"
      chmod 600 "$KEYSTORE.pass"
    fi
    export LUMAPOD_STORE_PASS
    "$JAVA_BIN/keytool" -genkeypair -alias lumapod -storetype PKCS12 -keystore "$KEYSTORE" \
      -storepass:env LUMAPOD_STORE_PASS -keyalg RSA -keysize 3072 -validity 10000 -dname "CN=LumaPod"
  fi
  if [[ -z "${LUMAPOD_STORE_PASS:-}" && -f "$KEYSTORE.pass" ]]; then
    LUMAPOD_STORE_PASS="$(tr -d '\r\n' < "$KEYSTORE.pass")"
  fi
  export LUMAPOD_KEYSTORE="$KEYSTORE"
  export LUMAPOD_STORE_PASS

  echo "Building embedded Go core engine for unified Android APK..."
  rm -rf "$APP_PROJECT/app/src/main/jniLibs"
  (
    cd "$APP_PROJECT"
    export CGO_ENABLED=0
    export GOOS=linux
    export GOARM=7
    for pair in "${ABIS[@]}"; do
      abi="${pair%%:*}"
      arch="${pair##*:}"
      mkdir -p "$APP_PROJECT/app/src/main/jniLibs/$abi"
      GOARCH="$arch" "$GO_BIN" build -trimpath -tags lumapod_android_app -ldflags "-s -w" \
        -o "$APP_PROJECT/app/src/main/jniLibs/$abi/liblumapod_engine.so" ./engine
    done
  )
  printf 'sdk.dir=%s\n' "$SDK" > "$APP_PROJECT/local.properties"
  echo "Building unified LumaPod Android APK..."
  (
    cd "$APP_PROJECT"
    JAVA_HOME="$JDK" ANDROID_HOME="$SDK" "$GRADLE_BIN" :app:assembleRelease --no-daemon
  )
  APK_INPUT="$APP_PROJECT/app/build/outputs/apk/release/app-release.apk"
  mkdir -p "$ROOT/dist/android-app"
  cp -f "$APK_INPUT" "$ROOT/dist/android-app/LumaPod-Android.apk"
fi

cp -f "$APK_INPUT" "$APK"
if [[ -f "$TOOLS/lib/apksigner.jar" ]]; then
  "$JAVA_BIN/java" -jar "$TOOLS/lib/apksigner.jar" verify --verbose "$APK"
fi

for f in "$PROJECT/module"/*; do
  [[ -f "$f" ]] || continue
  tr -d '\r' < "$f" > "$STAGE/$(basename "$f")"
done
cp -R "$ROOT/LICENSE" "$ROOT/NOTICE" "$ROOT/THIRD-PARTY-NOTICES.md" "$ROOT/core/LICENSES" "$STAGE/"

(
  cd "$PROJECT"
  export CGO_ENABLED=0
  export GOOS=linux
  export GOARM=7
  for pair in "${ABIS[@]}"; do
    abi="${pair%%:*}"
    arch="${pair##*:}"
    echo "Building lumapodd ($abi)..."
    mkdir -p "$STAGE/bin/$abi"
    GOARCH="$arch" "$GO_BIN" build -mod=readonly -trimpath -tags lumapod_magisk -ldflags "-s -w" \
      -o "$STAGE/bin/$abi/lumapodd" ./daemon
  done
)

rm -f "$TARGET"
(
  cd "$STAGE"
  zip -qr "$TARGET" .
)
if [[ -e "$WORK" && ! -L "$WORK" ]]; then
  rm -rf "$WORK"
fi

echo "Built $TARGET"
HASH="$(shasum -a 256 "$TARGET" | awk '{print tolower($1)}')"
printf '%s  %s\n' "$HASH" "$(basename "$TARGET")" > "$TARGET.sha256"
cat "$TARGET.sha256"
