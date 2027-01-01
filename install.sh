#!/usr/bin/env bash
# install.sh - Install SortVault for macOS and Linux
# Downloads the latest release from GitHub, verifies SHA256, and installs to ~/.local/bin

set -euo pipefail

repo="yashmurariya-droid/sortvault"
install_dir="$HOME/.local/bin"
exe_name="sortvault"

echo "SortVault Installer (macOS / Linux)"
echo "============================="

# Detect platform
case "$(uname -s)" in
    Darwin*)
        if [ "$(uname -m)" = "arm64" ]; then
            asset_name="sortvault-darwin-arm64.tar.gz"
        else
            asset_name="sortvault-darwin-amd64.tar.gz"
        fi
        ;;
    Linux*)
        if [ "$(uname -m)" = "aarch64" ]; then
            echo "Linux arm64 is not yet supported."
            exit 1
        fi
        asset_name="sortvault-linux-amd64.tar.gz"
        ;;
    *)
        echo "Unsupported platform: $(uname -s)"
        exit 1
        ;;
esac

# Ensure install directory exists
mkdir -p "$install_dir"

# Get latest release info from GitHub API
echo "Fetching latest release info from GitHub..."
api_url="https://api.github.com/repos/$repo/releases/latest"
release=$(curl -sSL -H "Accept: application/vnd.github+json" "$api_url")

# Find the asset
download_url=$(echo "$release" | python3 -c "
import json, sys
data = json.load(sys.stdin)
for a in data.get('assets', []):
    if a['name'] == '$asset_name':
        print(a['browser_download_url'])
        sys.exit(0)
sys.exit(1)
")
expected_hash=$(echo "$release" | python3 -c "
import json, sys
data = json.load(sys.stdin)
for a in data.get('assets', []):
    if a['name'] == '$asset_name':
        print(a.get('sha256', ''))
        sys.exit(0)
sys.exit(1)
")

if [ -z "$download_url" ]; then
    echo "Error: Could not find $asset_name in latest release"
    exit 1
fi

echo "Downloading $download_url ..."
tmp_dir=$(mktemp -d)
trap 'rm -rf "$tmp_dir"' EXIT
archive_path="$tmp_dir/$asset_name"
curl -sSL -o "$archive_path" "$download_url"

# Verify SHA256
echo "Verifying SHA256 checksum..."
actual_hash=$(sha256sum "$archive_path" | awk '{print $1}')
if [ "$actual_hash" != "$expected_hash" ]; then
    echo "Error: SHA256 mismatch!"
    echo "  Expected: $expected_hash"
    echo "  Got:      $actual_hash"
    exit 1
fi
echo "Checksum OK."

# Extract
echo "Extracting to $install_dir ..."
tar -xzf "$archive_path" -C "$tmp_dir"
# Find the binary in the extracted contents
binary_path=$(find "$tmp_dir" -name "$exe_name" -type f | head -1)
if [ -z "$binary_path" ]; then
    echo "Error: Could not find $exe_name in archive"
    exit 1
fi
cp "$binary_path" "$install_dir/$exe_name"
chmod +x "$install_dir/$exe_name"

# Add to PATH
echo "Adding $install_dir to PATH..."
shell_rc=""
if [ -n "${ZSH_VERSION:-}" ]; then
    shell_rc="$HOME/.zshrc"
elif [ -n "${BASH_VERSION:-}" ]; then
    shell_rc="$HOME/.bashrc"
else
    shell_rc="$HOME/.profile"
fi

if ! grep -q "$install_dir" "$shell_rc" 2>/dev/null; then
    echo "" >> "$shell_rc"
    echo "# SortVault" >> "$shell_rc"
    echo "export PATH=\"$install_dir:\$PATH\"" >> "$shell_rc"
    echo "PATH updated in $shell_rc. Please restart your terminal or run: source $shell_rc"
else
    echo "Already in PATH."
fi

echo ""
echo "Installation complete!"
echo "Run: sortvault"
