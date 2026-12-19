# SPDX-License-Identifier: GPL-3.0-only
[CmdletBinding()]
param(
    [string]$Sdk = $env:ANDROID_HOME,
    [string]$Jdk = $env:JAVA_HOME,
    [string]$Gradle = '',
    [string]$GradleHome = '',
    [string]$KeyStore = (Join-Path $HOME '.android\lumapod.p12'),
    [string]$Apk = '',
    [string]$BuildTools = '34.0.0'
)
$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName System.IO.Compression
Add-Type -AssemblyName System.IO.Compression.FileSystem

$root = Split-Path -Parent $PSScriptRoot
$project = Join-Path $root 'platforms\android-magisk-module'
$dist = Join-Path $root 'dist\android-magisk-module'
$work = Join-Path $dist 'build'
$stage = Join-Path $work 'module'
$target = Join-Path $dist 'LumaPod-Magisk.zip'

if (!$Sdk) { $Sdk = $env:ANDROID_SDK_ROOT }
if (!$Sdk -or !$Jdk) { throw 'Specify -Sdk and -Jdk (Android SDK and JDK 17)' }
$tools = Join-Path $Sdk "build-tools\$BuildTools"
$javaBin = Join-Path $Jdk 'bin'
if (!(Test-Path -LiteralPath "$javaBin\keytool.exe")) {
    throw "Missing $javaBin\keytool.exe"
}

function Invoke-BuildTool([string]$Path, [string[]]$Arguments) {
    & $Path @Arguments
    if ($LASTEXITCODE -ne 0) { throw "$Path failed ($LASTEXITCODE)" }
}
function New-BuildFolder([string]$Path) {
    New-Item -Path $Path -ItemType Directory -Force | Out-Null
}
function Write-ModuleZip([string]$Folder, [string]$Destination) {
    $baseLen = ([IO.Path]::GetFullPath($Folder).TrimEnd('\')).Length + 1
    $stream = [IO.File]::Create($Destination)
    try {
        $zip = New-Object System.IO.Compression.ZipArchive($stream, [System.IO.Compression.ZipArchiveMode]::Create)
        try {
            foreach ($file in (Get-ChildItem -LiteralPath $Folder -File -Recurse | Sort-Object FullName)) {
                $entry = $file.FullName.Substring($baseLen).Replace('\', '/')
                [System.IO.Compression.ZipFileExtensions]::CreateEntryFromFile($zip, $file.FullName, $entry) | Out-Null
            }
        } finally { $zip.Dispose() }
    } finally { $stream.Dispose() }
}

# Only the fixed staging folder is disposable. Preserve other platforms' builds.
New-BuildFolder $dist
if (Test-Path -LiteralPath $work) {
    $item = Get-Item -LiteralPath $work -Force
    if ($item.LinkType -or $item.FullName -ne [IO.Path]::GetFullPath("$root\dist\android-magisk-module\build")) {
        throw "Unsafe staging path $work"
    }
    Remove-Item -LiteralPath $item.FullName -Recurse -Force
}
New-BuildFolder "$stage\system\app\LumaPod"
$stagedApk = "$stage\system\app\LumaPod\LumaPod.apk"

# 1. Ensure a stable signing key exists for system app upgrades, then build or copy unified Android APK.
$previousPass = $env:LUMAPOD_STORE_PASS
try {
    if (!$Apk) {
        if (!(Test-Path -LiteralPath $KeyStore)) {
            New-BuildFolder (Split-Path -Parent $KeyStore)
            if (!$env:LUMAPOD_STORE_PASS) {
                $bytes = New-Object byte[] 32
                $rng = [Security.Cryptography.RandomNumberGenerator]::Create()
                $rng.GetBytes($bytes)
                $rng.Dispose()
                $env:LUMAPOD_STORE_PASS = [Convert]::ToBase64String($bytes)
                [IO.File]::WriteAllText("$KeyStore.pass", $env:LUMAPOD_STORE_PASS)
            }
            Invoke-BuildTool "$javaBin\keytool.exe" @(
                '-genkeypair', '-alias', 'lumapod', '-storetype', 'PKCS12',
                '-keystore', $KeyStore, '-storepass:env', 'LUMAPOD_STORE_PASS',
                '-keyalg', 'RSA', '-keysize', '3072', '-validity', '10000',
                '-dname', 'CN=LumaPod'
            )
        }
        if (!$env:LUMAPOD_STORE_PASS -and (Test-Path -LiteralPath "$KeyStore.pass")) {
            $env:LUMAPOD_STORE_PASS = [IO.File]::ReadAllText("$KeyStore.pass").Trim()
        }

        Write-Host 'Building unified LumaPod Android APK...'
        $appArgs = @{
            Sdk       = $Sdk
            Jdk       = $Jdk
            KeyStore  = $KeyStore
            BuildType = 'Release'
        }
        if ($Gradle) { $appArgs['Gradle'] = $Gradle }
        if ($GradleHome) { $appArgs['GradleHome'] = $GradleHome }
        & "$PSScriptRoot\build-android-app.ps1" @appArgs | Out-Null
        $sourceApk = Join-Path $root 'dist\android-app\LumaPod-Android.apk'
    } else {
        if (!(Test-Path -LiteralPath $Apk)) { throw "Specified APK not found: $Apk" }
        $sourceApk = (Resolve-Path -LiteralPath $Apk).Path
    }
} finally {
    $env:LUMAPOD_STORE_PASS = $previousPass
}

if (!(Test-Path -LiteralPath $sourceApk)) { throw "Missing unified APK at $sourceApk" }
Copy-Item -LiteralPath $sourceApk -Destination $stagedApk -Force
$apksigner = Join-Path $tools 'lib\apksigner.jar'
if (Test-Path -LiteralPath $apksigner) {
    Invoke-BuildTool "$javaBin\java.exe" @('-jar', $apksigner, 'verify', '--verbose', $stagedApk)
}

foreach ($file in Get-ChildItem "$project\module" -File) {
    [IO.File]::WriteAllText("$stage\$($file.Name)", ([IO.File]::ReadAllText($file.FullName).Replace("`r`n", "`n")))
}
Copy-Item "$root\LICENSE", "$root\NOTICE", "$root\THIRD-PARTY-NOTICES.md", "$root\core\LICENSES" $stage -Recurse

# 2. Build static Linux ELF Magisk daemon binaries for all 4 Android ABIs.
$architectures = [ordered]@{'armeabi-v7a' = 'arm'; 'arm64-v8a' = 'arm64'; 'x86' = '386'; 'x86_64' = 'amd64'}
$old = @{}
foreach ($key in 'GOOS', 'GOARCH', 'GOARM', 'CGO_ENABLED') { $old[$key] = [Environment]::GetEnvironmentVariable($key) }
Push-Location $project
try {
    $env:CGO_ENABLED = '0'
    $env:GOOS = 'linux'
    $env:GOARM = '7'
    foreach ($abi in $architectures.Keys) {
        Write-Host "Building lumapodd ($abi)..."
        $env:GOARCH = $architectures[$abi]
        New-BuildFolder "$stage\bin\$abi"
        Invoke-BuildTool 'go' @('build', '-mod=readonly', '-trimpath', '-tags', 'lumapod_magisk', '-ldflags', '-s -w', '-o', "$stage\bin\$abi\lumapodd", './daemon')
    }
} finally {
    Pop-Location
    foreach ($key in $old.Keys) { [Environment]::SetEnvironmentVariable($key, $old[$key]) }
}

Write-ModuleZip $stage $target
if (Test-Path -LiteralPath $work) {
    $item = Get-Item -LiteralPath $work -Force
    if (-not $item.LinkType -and $item.FullName -eq [IO.Path]::GetFullPath("$root\dist\android-magisk-module\build")) {
        Remove-Item -LiteralPath $item.FullName -Recurse -Force
    }
}
Write-Host "Built $target"
$checksum = Get-FileHash -Algorithm SHA256 -LiteralPath $target
Set-Content -LiteralPath "$target.sha256" -Encoding ascii -Value "$($checksum.Hash.ToLowerInvariant())  $([IO.Path]::GetFileName($target))"
$checksum
