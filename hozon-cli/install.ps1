# Build and install hozon CLI on Windows (no make required).
# Usage (from repo):  powershell -ExecutionPolicy Bypass -File .\install.ps1
# Optional:           .\install.ps1 -BinDir "$env:LOCALAPPDATA\hozon\bin"

param(
    [string]$BinDir = (Join-Path $env:USERPROFILE "bin"),
    [string]$Version = "1.1.0"
)

$ErrorActionPreference = "Stop"

if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
    Write-Error @"
Go is not on PATH.
Install it, then reopen the terminal:
  winget install GoLang.Go
  # or https://go.dev/dl/
"@
}

$Root = $PSScriptRoot
$BuildDir = Join-Path $Root "bin"
$Built = Join-Path $BuildDir "hozon.exe"
$Target = Join-Path $BinDir "hozon.exe"

New-Item -ItemType Directory -Force -Path $BuildDir | Out-Null
New-Item -ItemType Directory -Force -Path $BinDir | Out-Null

$Commit = "none"
try {
    $Commit = (& git -C $Root rev-parse --short HEAD 2>$null)
    if (-not $Commit) { $Commit = "none" }
} catch {
    $Commit = "none"
}
$Date = (Get-Date).ToUniversalTime().ToString("yyyy-MM-ddTHH:mm:ssZ")

$ldflags = @(
    "-X github.com/DimitryusX/hozon/hozon-cli/internal/version.Version=$Version"
    "-X github.com/DimitryusX/hozon/hozon-cli/internal/version.Commit=$Commit"
    "-X github.com/DimitryusX/hozon/hozon-cli/internal/version.Date=$Date"
) -join " "

Push-Location $Root
try {
    go build -ldflags $ldflags -o $Built ./cmd/hozon
} finally {
    Pop-Location
}

Copy-Item -Force $Built $Target
Write-Host "Installed: $Target"

$pathEntries = $env:PATH -split ';' | Where-Object { $_ }
if ($pathEntries -notcontains $BinDir) {
    $userPath = [Environment]::GetEnvironmentVariable("Path", "User")
    if (-not $userPath) { $userPath = "" }
    $userEntries = $userPath -split ';' | Where-Object { $_ }
    if ($userEntries -notcontains $BinDir) {
        [Environment]::SetEnvironmentVariable("Path", ($userPath.TrimEnd(';') + ";" + $BinDir).TrimStart(';'), "User")
        Write-Host "Added $BinDir to your user PATH."
        Write-Host "Open a new terminal, then run: hozon version"
    } else {
        Write-Host "$BinDir is already in your user PATH, but not in this session."
        Write-Host "Open a new terminal, then run: hozon version"
    }
} else {
    Write-Host "Run: hozon version"
}

# Tab completion needs scripts allowed for $PROFILE (CurrentUser only, no admin).
try {
    $userPolicy = Get-ExecutionPolicy -Scope CurrentUser
    if ($userPolicy -notin @("RemoteSigned", "Unrestricted", "Bypass")) {
        # Process-scoped Bypass (e.g. this installer) can make Set-ExecutionPolicy warn even when
        # CurrentUser was updated successfully — check the scope afterwards.
        try {
            Set-ExecutionPolicy -Scope CurrentUser -ExecutionPolicy RemoteSigned -Force -ErrorAction Stop
        } catch {
            # Ignore override-from-Process noise when CurrentUser is already correct.
        }
        if ((Get-ExecutionPolicy -Scope CurrentUser) -in @("RemoteSigned", "Unrestricted", "Bypass")) {
            Write-Host "Set ExecutionPolicy CurrentUser=RemoteSigned (required for PowerShell profile)."
        } else {
            Write-Host "Warning: could not set ExecutionPolicy CurrentUser."
            Write-Host "Run manually (no admin): Set-ExecutionPolicy -Scope CurrentUser RemoteSigned"
        }
    }
} catch {
    Write-Host "Warning: could not set ExecutionPolicy: $_"
    Write-Host "Run manually (no admin): Set-ExecutionPolicy -Scope CurrentUser RemoteSigned"
}

$marker = "# hozon completion"
$completionLine = "hozon completion powershell | Out-String | Invoke-Expression"
# Only CurrentUserCurrentHost — avoids duplicate loads / extra profile files.
$profilePath = $PROFILE.CurrentUserCurrentHost
if (-not $profilePath) {
    $profilePath = Join-Path $HOME "Documents\WindowsPowerShell\Microsoft.PowerShell_profile.ps1"
}
$profileDir = Split-Path -Parent $profilePath
if (-not (Test-Path $profileDir)) {
    New-Item -ItemType Directory -Force -Path $profileDir | Out-Null
}
if (-not (Test-Path $profilePath)) {
    New-Item -ItemType File -Force -Path $profilePath | Out-Null
}
$profileText = Get-Content -Raw -Path $profilePath -ErrorAction SilentlyContinue
if (-not $profileText) { $profileText = "" }
if ($profileText -notmatch [regex]::Escape($marker)) {
    Add-Content -Path $profilePath -Value "`r`n$marker`r`n$completionLine`r`n"
    Write-Host "Enabled PowerShell tab completion in: $profilePath"
} else {
    Write-Host "PowerShell tab completion already registered."
}

try {
    Invoke-Expression (& $Target completion powershell | Out-String)
    Write-Host "Tab completion loaded in this session."
} catch {
    Write-Host "Open a new terminal to load tab completion."
}
Write-Host "Try: hozon pull <Tab>"
