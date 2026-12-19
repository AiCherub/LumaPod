[CmdletBinding()]
param(
    [string]$Sdk = $env:ANDROID_HOME,
    [string]$Jdk = $env:JAVA_HOME,
    [string]$Gradle = '',
    [string]$GradleHome = '',
    [string]$KeyStore = $env:LUMAPOD_KEYSTORE,
    [ValidateSet('Debug', 'Release')]
    [string]$BuildType = 'Release',
    [string[]]$Abis = @('arm64-v8a', 'armeabi-v7a', 'x86_64', 'x86')
)

$ErrorActionPreference = 'Stop'

$root = Split-Path -Parent $PSScriptRoot
$project = Join-Path $root 'platforms\android-app'
$jniLibs = Join-Path $project 'app\src\main\jniLibs'
$dist = Join-Path $root 'dist\android-app'

if (!$Sdk) { $Sdk = $env:ANDROID_SDK_ROOT }
if (!$Sdk) { throw 'Specify -Sdk or set ANDROID_HOME / ANDROID_SDK_ROOT' }
if (!$Jdk) { throw 'Specify -Jdk or set JAVA_HOME (JDK 17)' }

if (!(Test-Path -LiteralPath (Join-Path $Jdk 'bin\javac.exe'))) {
    throw "JDK 17 javac.exe not found under $Jdk"
}
if (!(Test-Path -LiteralPath (Join-Path $Sdk 'platforms\android-34\android.jar'))) {
    throw "Android SDK Platform 34 not found under $Sdk"
}

if (!$Gradle) {
    $cmd = Get-Command gradle -ErrorAction SilentlyContinue
    if ($cmd) { $Gradle = $cmd.Source }
}
if (!$Gradle -or !(Test-Path -LiteralPath $Gradle)) {
    throw 'Specify -Gradle pointing to gradle.bat (Gradle 8.7+)'
}

function Invoke-Step([string]$Exe, [string[]]$Arguments) {
    & $Exe @Arguments
    if ($LASTEXITCODE -ne 0) {
        throw "$Exe failed with exit code $LASTEXITCODE"
    }
}

$abiToArch = @{
    'armeabi-v7a' = 'arm'
    'arm64-v8a'   = 'arm64'
    'x86'         = '386'
    'x86_64'      = 'amd64'
}

# 1. Build embedded Go core engine for requested Android ABIs
if (Test-Path -LiteralPath $jniLibs) {
    Remove-Item -LiteralPath $jniLibs -Recurse -Force
}

$savedEnv = @{}
foreach ($k in 'GOOS', 'GOARCH', 'GOARM', 'CGO_ENABLED') {
    $savedEnv[$k] = [Environment]::GetEnvironmentVariable($k)
}

Push-Location $project
try {
    $env:CGO_ENABLED = '0'
    $env:GOOS = 'linux'
    $env:GOARM = '7'
    foreach ($abi in $Abis) {
        if (!$abiToArch.ContainsKey($abi)) {
            throw "Unsupported ABI: $abi"
        }
        $outDir = Join-Path $jniLibs $abi
        New-Item -ItemType Directory -Path $outDir -Force | Out-Null
        $outBin = Join-Path $outDir 'liblumapod_engine.so'
        Write-Host "Building Go core engine ($abi)..."
        $env:GOARCH = $abiToArch[$abi]
        Invoke-Step 'go' @(
            'build', '-trimpath',
            '-tags', 'lumapod_android_app',
            '-ldflags', '-s -w',
            '-o', $outBin,
            './engine'
        )
    }
} finally {
    Pop-Location
    foreach ($k in $savedEnv.Keys) {
        [Environment]::SetEnvironmentVariable($k, $savedEnv[$k])
    }
}

# 2. Write local.properties for Gradle Android SDK resolution
$escapedSdk = $Sdk.Replace('\', '\\').Replace(':', '\:')
[IO.File]::WriteAllText((Join-Path $project 'local.properties'), "sdk.dir=$escapedSdk`n")

# 3. Assemble Android APK with Gradle
$oldJavaHome = $env:JAVA_HOME
$oldAndroidHome = $env:ANDROID_HOME
$oldGradleHome = $env:GRADLE_USER_HOME
$oldKeyStore = $env:LUMAPOD_KEYSTORE
$oldStorePass = $env:LUMAPOD_STORE_PASS

Push-Location $project
try {
    $env:JAVA_HOME = $Jdk
    $env:ANDROID_HOME = $Sdk
    if ($GradleHome) {
        $env:GRADLE_USER_HOME = $GradleHome
    }
    if ($KeyStore) {
        $env:LUMAPOD_KEYSTORE = $KeyStore
        if (!$env:LUMAPOD_STORE_PASS -and (Test-Path -LiteralPath "$KeyStore.pass")) {
            $env:LUMAPOD_STORE_PASS = [IO.File]::ReadAllText("$KeyStore.pass").Trim()
        }
    }
    $task = if ($BuildType -eq 'Release') { ':app:assembleRelease' } else { ':app:assembleDebug' }
    Write-Host "Running Gradle $task..."
    Invoke-Step $Gradle @($task, '--no-daemon')
} finally {
    Pop-Location
    $env:JAVA_HOME = $oldJavaHome
    $env:ANDROID_HOME = $oldAndroidHome
    $env:GRADLE_USER_HOME = $oldGradleHome
    $env:LUMAPOD_KEYSTORE = $oldKeyStore
    $env:LUMAPOD_STORE_PASS = $oldStorePass
}

# 4. Copy APK artifact to dist/android-app/
New-Item -ItemType Directory -Path $dist -Force | Out-Null
$apkSource = if ($BuildType -eq 'Release') {
    Join-Path $project 'app\build\outputs\apk\release\app-release.apk'
} else {
    Join-Path $project 'app\build\outputs\apk\debug\app-debug.apk'
}
if (!(Test-Path -LiteralPath $apkSource)) {
    throw "Expected APK not found at $apkSource"
}

$apkName = if ($BuildType -eq 'Release') { 'LumaPod-Android.apk' } else { 'LumaPod-Android-Debug.apk' }
$apkDest = Join-Path $dist $apkName
Copy-Item -LiteralPath $apkSource -Destination $apkDest -Force

$hash = Get-FileHash -Algorithm SHA256 -LiteralPath $apkDest
Set-Content -LiteralPath "$apkDest.sha256" -Encoding ascii -Value "$($hash.Hash.ToLowerInvariant())  $apkName"
Write-Host "Built $apkDest"
$hash
