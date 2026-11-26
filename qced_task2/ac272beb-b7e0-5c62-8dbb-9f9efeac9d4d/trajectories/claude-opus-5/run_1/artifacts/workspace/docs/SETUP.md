# Environment Setup Guide

Follow these steps to initialize a professional UKSFTA development environment on Linux.

## 1. System Dependencies

Ensure the following base packages are installed:

```bash
# Ubuntu/Debian
sudo apt update && sudo apt install -y build-essential steamcmd zip git ansible ansible-lint rsync

# Arch Linux
sudo pacman -S rustup steamcmd zip git ansible ansible-lint rsync
```

## 2. Python Environment

Install the necessary libraries for the visual dashboard and Steam API:

```bash
# We recommend using system packages on Debian/Ubuntu to avoid PEP 668 issues:
rustup toolchain install stable

# Or via pip if your environment allows:
pip install rich requests pytest
```

## 3. DevOps Suite Initialization

1. Create a parent development directory: `mkdir UKSFTA-Dev && cd UKSFTA-Dev`
2. Clone the tools: `git clone git@github.com:UKSFTA/UKSFTA-Tools.git`
3. Run the bootstrap: `cd UKSFTA-Tools && ./bootstrap.sh`
4. Verify environment: `uksft-tools workspace_manager check-env`

## 4. Distributed Infrastructure (Optional)

If you intend to use remote VPS nodes for builds or synchronization:

1. **Onboard Server**: `uksft-tools workspace_manager remote setup user@host server-name`
2. **Deploy Stack**: `uksft-tools workspace_manager remote provision --node server-name`
3. **Sync Secrets**: Ensure your local `.env` is populated, then run `uksft-tools workspace_manager remote sync-secrets`

---

### Production Standard

- **GPG Signing**: All commits MUST be signed.
- **Python**: Ensure you are using Python 3.11+.
- **SSH**: Managed keys are stored in `remote/keys/`. DO NOT share or commit these.
