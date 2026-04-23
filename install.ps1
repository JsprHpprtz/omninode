# Omninode Installer for Windows
# Usage: irm https://raw.githubusercontent.com/JsprHpprtz/omninode/main/install.ps1 | iex

$ErrorActionPreference = "Stop"

$Repo = "JsprHpprtz/omninode"
$InstallDir = "$env:LOCALAPPDATA\Omninode"

# Detect architecture
$Arch = switch ($env:PROCESSOR_ARCHITECTURE) {
    "AMD64" { "amd64" }
    "ARM64" { "arm64" }
    default { Write-Error "Unsupported architecture: $env:PROCESSOR_ARCHITECTURE"; exit 1 }
}

$Suffix = "windows-$Arch.exe"
Write-Host "Installing Omninode for windows/$Arch..."

# Get latest release
$LatestUrl = "https://api.github.com/repos/$Repo/releases/latest"
try {
    $Release = Invoke-RestMethod -Uri $LatestUrl -UseBasicParsing
    $OmninodeUrl = $Release.assets | Where-Object { $_.name -eq "omninode-$Suffix" } | Select-Object -ExpandProperty browser_download_url
    $OmniUrl = $Release.assets | Where-Object { $_.name -eq "omni-$Suffix" } | Select-Object -ExpandProperty browser_download_url
    $RelayUrl = $Release.assets | Where-Object { $_.name -eq "relay-$Suffix" } | Select-Object -ExpandProperty browser_download_url
} catch {
    Write-Error "Failed to fetch release info. $_"
    exit 1
}

if (-not $OmninodeUrl) {
    Write-Error "No prebuilt binary found for $Suffix. Please build from source."
    exit 1
}

# Create install directory
New-Item -ItemType Directory -Force -Path $InstallDir | Out-Null

# Download binaries
Write-Host "Downloading binaries..."
Invoke-WebRequest -Uri $OmninodeUrl -OutFile "$InstallDir\omninode.exe" -UseBasicParsing
Invoke-WebRequest -Uri $OmniUrl -OutFile "$InstallDir\omni.exe" -UseBasicParsing
Invoke-WebRequest -Uri $RelayUrl -OutFile "$InstallDir\relay.exe" -UseBasicParsing

# Add to PATH if not already there
$UserPath = [Environment]::GetEnvironmentVariable("Path", "User")
if ($UserPath -notlike "*$InstallDir*") {
    [Environment]::SetEnvironmentVariable("Path", "$UserPath;$InstallDir", "User")
    Write-Host "Added $InstallDir to PATH. Restart your terminal to use omninode."
}

Write-Host ""
Write-Host "✓ Omninode installed to $InstallDir"
Write-Host ""
Write-Host "Quick start:"
Write-Host "  1. Start relay:              relay.exe -addr :8443"
Write-Host "  2. Start node:               `$env:OMNI_RELAY='wss://your-server:8443/ws'; omninode.exe start"
Write-Host "  3. Show pairing code:        omninode.exe pair"
Write-Host ""
Write-Host "Permission modes:"
Write-Host "  `$env:OMNI_MODE='readonly'   # Read-only access"
Write-Host "  `$env:OMNI_MODE='readwrite'  # Read/write access (default)"
Write-Host "  `$env:OMNI_MODE='root'       # Full system access"
