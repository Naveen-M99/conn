#
# conn installer for Windows PowerShell
#
#   irm https://raw.githubusercontent.com/Naveen-M99/conn/main/install.ps1 | iex
#
# Environment overrides:
#   $env:CONN_INSTALL_DIR = "C:\tools\conn"   install somewhere specific
#   $env:CONN_VERSION     = "v1.1.0"          install a specific release
#
$ErrorActionPreference = "Stop"
$ProgressPreference = "SilentlyContinue"   # Invoke-WebRequest is far faster without the progress bar

$repo = "Naveen-M99/conn"
$binaryName = "conn.exe"
$version = if ($env:CONN_VERSION) { $env:CONN_VERSION } else { "latest" }

# TLS 1.2 for older Windows PowerShell hosts
try {
    [Net.ServicePointManager]::SecurityProtocol = [Net.SecurityProtocolType]::Tls12
} catch { }

# Detect architecture. On ARM64 Windows the amd64 build runs under emulation.
$arch = if ([Environment]::Is64BitOperatingSystem) { "amd64" } else { "386" }
$asset = "conn-windows-$arch.exe"
$downloadUrl = if ($version -eq "latest") {
    "https://github.com/$repo/releases/latest/download/$asset"
} else {
    "https://github.com/$repo/releases/download/$version/$asset"
}

# Target directory inside the user profile: no admin prompt required.
$destDir = if ($env:CONN_INSTALL_DIR) { $env:CONN_INSTALL_DIR } else { Join-Path $env:LOCALAPPDATA "Programs\conn" }
$destPath = Join-Path $destDir $binaryName

Write-Host "==> Platform: windows/$arch"
Write-Host "==> Target directory: $destDir"
if (-not (Test-Path $destDir)) {
    New-Item -ItemType Directory -Force -Path $destDir | Out-Null
}

# Download to a temporary file first, so a failed download cannot leave a
# half-written binary in place.
$tmpPath = Join-Path ([System.IO.Path]::GetTempPath()) ("conn-" + [System.Guid]::NewGuid().ToString("N") + ".exe")
Write-Host "==> Downloading $asset ($version)..."
try {
    Invoke-WebRequest -Uri $downloadUrl -OutFile $tmpPath -UseBasicParsing
} catch {
    Write-Host "Error: download failed: $downloadUrl" -ForegroundColor Red
    Write-Host "       $($_.Exception.Message)" -ForegroundColor Red
    exit 1
}

Write-Host "==> Installing to $destPath..."
try {
    Move-Item -Path $tmpPath -Destination $destPath -Force
} catch {
    Remove-Item $tmpPath -Force -ErrorAction SilentlyContinue
    Write-Host "Error: could not write $destPath" -ForegroundColor Red
    Write-Host "       $($_.Exception.Message)" -ForegroundColor Red
    Write-Host "       Close any running 'conn' process and try again." -ForegroundColor Red
    exit 1
}

# Register in the user PATH if missing.
$userPath = [Environment]::GetEnvironmentVariable("Path", "User")
if (-not $userPath) { $userPath = "" }
$alreadyOnPath = ($userPath -split ';' | Where-Object { $_.TrimEnd('\') -ieq $destDir.TrimEnd('\') }).Count -gt 0
if (-not $alreadyOnPath) {
    Write-Host "==> Adding $destDir to the user PATH..."
    $newPath = if ($userPath.TrimEnd(';') -eq "") { $destDir } else { $userPath.TrimEnd(';') + ";" + $destDir }
    [Environment]::SetEnvironmentVariable("Path", $newPath, "User")
}
if (-not (($env:Path -split ';') -contains $destDir)) {
    $env:Path = $env:Path.TrimEnd(';') + ";" + $destDir
}

Write-Host "==> Verifying..."
try {
    $output = & $destPath -version 2>&1
    Write-Host "    $output"
} catch {
    Write-Host "Error: the installed binary could not be executed: $destPath" -ForegroundColor Red
    Write-Host "       $($_.Exception.Message)" -ForegroundColor Red
    exit 1
}

Write-Host ""
Write-Host "==> Successfully installed conn to $destPath" -ForegroundColor Green
Write-Host "Run 'conn --help' to get started."
Write-Host "If 'conn' is not recognised, open a new PowerShell window so it picks up the updated PATH."
