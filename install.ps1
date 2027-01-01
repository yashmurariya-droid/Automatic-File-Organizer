#!/usr/bin/env pwsh
# install.ps1 - Install SortVault for Windows
# Downloads the latest release from GitHub, verifies SHA256, and installs to %LOCALAPPDATA%\sortvault

$ErrorActionPreference = "Stop"

$repo = "yashmurariya-droid/sortvault"
$installDir = Join-Path $env:LOCALAPPDATA "sortvault"
$exeName = "sortvault.exe"

Write-Host "SortVault Installer (Windows)"
Write-Host "============================="

# Ensure install directory exists
if (-not (Test-Path $installDir)) {
    New-Item -ItemType Directory -Path $installDir -Force | Out-Null
}

# Get latest release info from GitHub API
Write-Host "Fetching latest release info from GitHub..."
$apiUrl = "https://api.github.com/repos/$repo/releases/latest"
$release = Invoke-RestMethod -Uri $apiUrl -Headers @{ Accept = "application/vnd.github+json" } -ErrorAction Stop

# Find the Windows amd64 zip asset
$asset = $release.assets | Where-Object { $_.name -eq "sortvault-windows-amd64.zip" }
if (-not $asset) {
    Write-Error "Could not find sortvault-windows-amd64.zip in latest release"
    exit 1
}

$downloadUrl = $asset.browser_download_url
$expectedHash = $asset.sha256

Write-Host "Downloading $downloadUrl ..."
$zipPath = Join-Path $env:TEMP "sortvault-windows-amd64.zip"
Invoke-WebRequest -Uri $downloadUrl -OutFile $zipPath -ErrorAction Stop

# Verify SHA256
Write-Host "Verifying SHA256 checksum..."
$actualHash = Get-FileHash -Path $zipPath -Algorithm SHA256 | ForEach-Object { $_.Hash.ToLower() }
if ($actualHash -ne $expectedHash.ToLower()) {
    Write-Error "SHA256 mismatch! Expected: $expectedHash, Got: $actualHash"
    exit 1
}
Write-Host "Checksum OK."

# Extract zip
Write-Host "Extracting to $installDir ..."
Expand-Archive -Path $zipPath -DestinationPath $installDir -Force

# Remove the zip from install dir if it was extracted
$zipInDir = Join-Path $installDir "sortvault-windows-amd64.zip"
if (Test-Path $zipInDir) {
    Remove-Item $zipInDir -Force
}

# Add to user PATH
Write-Host "Adding $installDir to user PATH..."
$currentPath = [Environment]::GetEnvironmentVariable("Path", "User")
if (-not $currentPath) {
    $currentPath = ""
}
$paths = $currentPath -split ";" | Where-Object { $_ -ne "" }
if ($paths -notcontains $installDir) {
    $newPath = ($paths + $installDir) -join ";"
    [Environment]::SetEnvironmentVariable("Path", $newPath, "User")
    Write-Host "PATH updated. Please restart your terminal or run:`
      `& { [Environment]::SetEnvironmentVariable('Path', '$newPath', 'User') }"
} else {
    Write-Host "Already in PATH."
}

Write-Host ""
Write-Host "Installation complete!"
Write-Host "Run: sortvault"
