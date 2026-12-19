# SPDX-License-Identifier: GPL-3.0-only
param(
    [switch]$Installer,
    [string]$Version = "",
    [string]$MakeNSIS = ""
)

$ErrorActionPreference = "Stop"

$Root = Split-Path -Parent $PSScriptRoot
$WinDir = Join-Path $Root "platforms\windows"
$IconIco = Join-Path $WinDir "assets\lumapod.ico"
$DistDir = Join-Path $Root "dist\windows"
$OutExe = Join-Path $DistDir "LumaPod-Portable.exe"

function Resolve-AppVersion {
    param([string]$ExplicitVersion)
    if ($ExplicitVersion) {
        return $ExplicitVersion.Trim().TrimStart("v", "V")
    }
    $PropPath = Join-Path $Root "platforms\android-magisk-module\module\module.prop"
    if (Test-Path -LiteralPath $PropPath) {
        $Match = Select-String -LiteralPath $PropPath -Pattern '^\s*version\s*=\s*v?([0-9]+(?:\.[0-9]+)*)' | Select-Object -First 1
        if ($Match) {
            return $Match.Matches[0].Groups[1].Value
        }
    }
    return "1.0.0"
}

function Format-FourPartVersion {
    param([string]$Ver)
    $Parts = @()
    foreach ($Token in ($Ver -split '\.')) {
        if ($Token -match '^\d+$') {
            $Parts += [int]$Token
        } else {
            break
        }
    }
    while ($Parts.Count -lt 4) {
        $Parts += 0
    }
    return ($Parts[0..3] -join '.')
}

function Resolve-MakeNSIS {
    param([string]$ExplicitPath)
    if ($ExplicitPath) {
        if (-not (Test-Path -LiteralPath $ExplicitPath)) {
            throw "Specified makensis.exe not found: $ExplicitPath"
        }
        return (Resolve-Path -LiteralPath $ExplicitPath).Path
    }
    $Cmd = Get-Command makensis -CommandType Application -ErrorAction SilentlyContinue
    if ($Cmd) {
        return $Cmd.Source
    }
    $Candidates = @(
        "C:\Program Files (x86)\NSIS\makensis.exe",
        "C:\Program Files\NSIS\makensis.exe"
    )
    foreach ($RegPath in @("HKLM:\SOFTWARE\NSIS", "HKLM:\SOFTWARE\WOW6432Node\NSIS")) {
        if (Test-Path $RegPath) {
            $Dir = (Get-ItemProperty -Path $RegPath -ErrorAction SilentlyContinue).'(default)'
            if ($Dir) {
                $Candidates += (Join-Path $Dir "makensis.exe")
            }
        }
    }
    foreach ($Path in $Candidates) {
        if (Test-Path -LiteralPath $Path) {
            return $Path
        }
    }
    throw "NSIS (makensis.exe) not found. Install NSIS (e.g. 'winget install NSIS.NSIS') or pass -MakeNSIS <path>."
}

function Ensure-WindowsIconResource {
    param(
        [string]$IconPath,
        [string]$Arch
    )
    if (-not (Test-Path -LiteralPath $IconPath)) {
        throw "Windows icon not found: $IconPath"
    }
    $IconItem = Get-Item -LiteralPath $IconPath
    $Prefix = Join-Path $WinDir "cmd\lumapod\icon"
    $Resource = Get-Item -LiteralPath "${Prefix}_windows_$Arch.syso" -ErrorAction SilentlyContinue
    if ($Resource -and $Resource.LastWriteTimeUtc -ge $IconItem.LastWriteTimeUtc) {
        return
    }
    Write-Host "Generating Windows icon resource ($Arch) from $($IconItem.Name)..."
    $WinresArgs = @("simply", "--manifest", "none", "--arch", $Arch, "--icon", $IconItem.FullName, "--out", $Prefix)
    if (Get-Command go-winres -CommandType Application -ErrorAction SilentlyContinue) {
        go-winres @WinresArgs
    } else {
        $TargetArch = $env:GOARCH
        try {
            $env:GOARCH = go env GOHOSTARCH
            go run github.com/tc-hib/go-winres@v0.3.3 @WinresArgs
        } finally {
            $env:GOARCH = $TargetArch
        }
    }
    if ($LASTEXITCODE -ne 0) {
        throw "go-winres failed with exit code $LASTEXITCODE"
    }
}

New-Item -ItemType Directory -Force -Path $DistDir | Out-Null

$AppVersion = Resolve-AppVersion -ExplicitVersion $Version
$Now = [DateTimeOffset]::Now
$Offset = $Now.Offset
$Sign = if ($Offset -lt [TimeSpan]::Zero) { "-" } else { "+" }
$Abs = $Offset.Duration()
$BuildTime = "{0} UTC{1}{2:00}:{3:00}" -f $Now.ToString("yyyy-MM-dd HH:mm:ss"), $Sign, $Abs.Hours, $Abs.Minutes

Push-Location $WinDir
try {
    $env:CGO_ENABLED = "0"
    $env:GOOS = "windows"
    $Arch = go env GOARCH
    if ($LASTEXITCODE -ne 0) { throw "Could not determine Go target architecture" }
    Write-Host "Building LumaPod v$AppVersion for Windows ($Arch)..."
    Ensure-WindowsIconResource -IconPath $IconIco -Arch $Arch
    $LdFlags = "-H windowsgui -s -w -X 'lumapod/windows/dialogs.AppVersion=$AppVersion' -X 'lumapod/windows/dialogs.BuildTime=$BuildTime'"
    go build -trimpath -ldflags $LdFlags -o $OutExe ./cmd/lumapod
    if ($LASTEXITCODE -ne 0) {
        throw "go build failed with exit code $LASTEXITCODE"
    }
} finally {
    Pop-Location
}

$Info = Get-Item -LiteralPath $OutExe
$SizeMB = [Math]::Round($Info.Length / 1MB, 2)
Write-Host "Build succeeded: $OutExe ($SizeMB MB)"

if ($Installer) {
    $MakeNSISPath = Resolve-MakeNSIS -ExplicitPath $MakeNSIS
    $VIVersion = Format-FourPartVersion -Ver $AppVersion
    $NsiScript = Join-Path $WinDir "installer\lumapod.nsi"
    $OutSetup = Join-Path $DistDir "LumaPod-Setup.exe"

    Write-Host "Building Windows installer (v$AppVersion) using NSIS..."
    & $MakeNSISPath /INPUTCHARSET UTF8 `
        "/DAPP_VERSION=$AppVersion" `
        "/DAPP_VI_VERSION=$VIVersion" `
        "/DAPP_EXE=$OutExe" `
        "/DAPP_ICON=$IconIco" `
        "/DOUT_FILE=$OutSetup" `
        $NsiScript
    if ($LASTEXITCODE -ne 0) {
        throw "makensis failed with exit code $LASTEXITCODE"
    }

    $SetupInfo = Get-Item -LiteralPath $OutSetup
    $SetupSizeMB = [Math]::Round($SetupInfo.Length / 1MB, 2)
    Write-Host "Installer succeeded: $OutSetup ($SetupSizeMB MB)"
}
