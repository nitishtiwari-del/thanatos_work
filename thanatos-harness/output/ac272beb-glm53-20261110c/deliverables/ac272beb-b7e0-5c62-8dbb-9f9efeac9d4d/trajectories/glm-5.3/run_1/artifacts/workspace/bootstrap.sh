#!/bin/bash
# ⚔️ UKSFTA Platinum DevOps Bootstrap Script
# This script establishes a "Diamond Grade" development environment.
# Supported: Arch (pacman), Debian/Ubuntu (apt), Fedora/RHEL (dnf), BSD/Termux (pkg)

set -e

echo -e "\033[1;34m"
echo " ⚔️  UKSF TASKFORCE ALPHA | DEVOPS BOOTSTRAP"
echo " ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo -e "\033[0m"

# --- 1. OS DETECTION & SYSTEM PKG INSTALL ---
install_pkg() {
    if command -v pacman &> /dev/null; then
        echo "📦 [pacman] Installing system dependencies..."
        sudo pacman -S --needed --noconfirm git github-cli rust ffmpeg zip unzip gnupg
    elif command -v apt-get &> /dev/null; then
        echo "📦 [apt] Installing system dependencies..."
        sudo apt-get update
        sudo apt-get install -y git gh rustc cargo ffmpeg zip unzip gnupg
    elif command -v dnf &> /dev/null; then
        echo "📦 [dnf] Installing system dependencies..."
        sudo dnf install -y git gh rustc cargo ffmpeg zip unzip gnupg
    elif command -v pkg &> /dev/null; then
        echo "📦 [pkg] Installing system dependencies..."
        sudo pkg install -y git gh rust ffmpeg zip unzip gnupg
    else
        echo "⚠️  Package manager not recognized. Please ensure git, gh, rust, ffmpeg, and zip are installed."
    fi
}

install_pkg

# --- 2. THE TOOLBOX BINARY ---
echo "🦀 Building the UKSFTA toolbox..."
# The toolbox ships as one Rust binary, built offline from the vendored
# dependency set the repository pins.
if command -v cargo &> /dev/null; then
    if [ -d "./.uksf_tools" ]; then
        (cd ./.uksf_tools && cargo build --release --offline) || \
            echo "⚠️  Could not build the toolbox. Run 'cargo build --release --offline' in the submodule."
    else
        cargo build --release --offline || \
            echo "⚠️  Could not build the toolbox. Run 'cargo build --release --offline' in the repository."
    fi
    # Put the binary where the unit's projects can call it by name.
    for CANDIDATE in target/release/uksft-tools .uksf_tools/target/release/uksft-tools; do
        if [ -f "$CANDIDATE" ]; then
            sudo install -m 0755 "$CANDIDATE" /usr/local/bin/uksft-tools && break
        fi
    done
else
    echo "⚠️  cargo not found. Install Rust via 'rustup' to build the toolbox."
fi

# --- 3. ARMA DEVELOPMENT TOOLS ---
# HEMTT (The Builder)
if ! command -v hemtt &> /dev/null; then
    echo "🏗️  Installing HEMTT..."
    curl -s https://get.hemtt.dev | sh
    [ -f ./hemtt ] && sudo mv hemtt /usr/local/bin/
else
    echo "✅ HEMTT is already installed."
fi

# Mikero's Tools (Required for Mission Auditor)
echo "🔍 Setting up Mikero's Tools..."
if [ -f "./install_mikero.sh" ]; then
    bash ./install_mikero.sh
else
    echo "⚠️ install_mikero.sh not found. Skipping automatic install."
fi

# --- 4. GIT & SECURITY CONFIG ---
echo "🛡️  Verifying Security Posture..."
if ! gpg --list-secret-keys --keyid-format LONG | grep -q "sec"; then
    echo "ℹ️  Note: No GPG signing keys found. Remember to run 'gpg --full-generate-key' for Diamond commits."
else
    echo "✅ GPG Infrastructure ready."
fi

# Ensure git is configured for the unit standard
if [ -z "$(git config --global user.signingkey)" ]; then
    echo "ℹ️  Note: GPG signing is NOT enabled globally. Unit standard requires -S flag."
fi

echo " ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo -e "\033[1;32m🎉 Setup Complete! Your environment is now Diamond Grade.\033[0m"
echo "   Run: uksft-tools workspace_manager help"
echo " ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
