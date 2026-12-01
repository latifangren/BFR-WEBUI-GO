# BFR-WEBUI-GO Development Guide

This guide explains how to set up, build, test, and contribute to **BFR-WEBUI-GO**.

---

## 🛠️ Development Prerequisites

- **Go**: Version 1.26.0 or newer (the minimum required by `go.mod`).
- **Bun or Node.js**: Bun (recommended) or Node.js 20+ (for frontend development & compilation).
- **Git**: For source version control.
- **Android Device or Emulator**: Rooted with Magisk, KernelSU, or APatch (for testing on real hardware over ADB).

---

## 🚀 Building & Cross-Compiling

The project uses Go's `embed.FS` (`frontend/embed.go`) to embed the compiled frontend bundle into a single self-contained binary. Binary size depends on the build flavor and toolchain; see the Pixel 5 reference measurements in the README.

### 1. Build the Frontend Distribution
```bash
cd frontend
bun install    # or: pnpm install / npm install
bun run check  # verify type-safety & typesafe-i18n sync
bun run build  # or: pnpm build / npm run build
cd ..
```
This generates optimized static production assets inside `frontend/dist/`.

### 2. Dual-Flavor Cross-Compilation (ARM64)

The project supports two build flavors:
- **`dev` (Full Private Build)**: Includes all proprietary baseband tools (Qualcomm QRTR/DIAG, Samsung SecRIL, Tensor Shannon).
- **`release/no-modem` (Public Clean Build)**: Excludes all proprietary baseband code via build tag `-tags nomodem`. Zero leaks guaranteed.

#### Option A: Using Helper Build Scripts (Recommended)
- **Windows**:
  ```powershell
  .\scripts\build.bat          # Compile Android ARM64 binary
  .\scripts\build_zip.bat      # Package Magisk/KernelSU ZIP module
  .\scripts\build-release.bat  # Package both full and no-modem ZIPs
  ```
- **Linux / macOS**:
  ```bash
  ./scripts/build.sh           # Auto-detects branch; compile ARM64 binary
  ./scripts/build.sh nomodem   # Explicitly compile public no-modem binary
  ```

#### Option B: Manual Cross-Compilation Commands
- **Full Build (`dev`)**:
  - Linux/macOS:
    ```bash
    GOOS=android GOARCH=arm64 CGO_ENABLED=0 go build -ldflags="-s -w" -o webui .
    ```
  - Windows PowerShell:
    ```powershell
    $env:GOOS='android'; $env:GOARCH='arm64'; $env:CGO_ENABLED='0'; go build -ldflags="-s -w" -o webui .
    ```
- **Public No-Modem Build (`release/no-modem`)**:
  - Linux/macOS:
    ```bash
    GOOS=android GOARCH=arm64 CGO_ENABLED=0 go build -tags nomodem -ldflags="-s -w" -o webui .
    ```
  - Windows PowerShell:
    ```powershell
    $env:GOOS='android'; $env:GOARCH='arm64'; $env:CGO_ENABLED='0'; go build -tags nomodem -ldflags="-s -w" -o webui .
    ```

### 3. Local Standalone Testing
You can run the backend and frontend locally for UI & non-root feature development:

- **Backend**:
  ```bash
  go run main.go
  ```
  The server starts at `http://localhost:80` using default fallback values.

- **Frontend Hot-Reloading (Vite Dev Server)**:
  ```bash
  cd frontend
  bun run dev  # or: pnpm dev / npm run dev
  ```
  Vite will serve the frontend with HMR at `http://localhost:5173`, proxying API requests to the Go backend.

---

## 🏗️ Project Architecture Overview

The codebase is split into modular Go backend packages and a modern Svelte 5 SPA frontend:

### Backend Structure (`internal/`)
1. **`main.go`**: Program entry point. Parses flags, registers middleware, initializes HTTP server, and sets up graceful shutdown signals.
2. **`internal/config/`**: Centralized configuration module. Handles environment variable overrides (`BFR_*`) with hardcoded defaults.
3. **`internal/auth/`**: Cookie-based session authentication manager with CSPRNG tokens.
4. **`internal/charger/`**: Hardware PMIC charging limitation controllers with auto-detection.
5. **`internal/filemanager/`**: Path sanitization, directory listing, file CRUD, octal permissions, and zip archives.
6. **`internal/handlers/`**: Web controllers and REST API routers, decomposed into modular domain route files (`routes_system.go`, `routes_network.go`, `routes_services.go`, `routes_modem.go`, `routes_vendor_modem.go`, `routes_kernel.go`) orchestrated by `router.go`.
7. **`internal/hotspot/`**: SoftAP controls, connected clients ARP parsing, and MAC filtering.
8. **`internal/logger/`**: Real-time log capture and structured log streaming.
9. **`internal/modem/`**: Cellular telemetry, RSRP/RSRQ/SINR calculation, and AT band locking engine.
10. **`internal/modules/`**: Magisk/KernelSU/APatch installed module detection and state toggle.
11. **`internal/nas/`**: Local WebDAV server and LAN media/file sharing hub.
12. **`internal/network/`**: Persistent sysctl values, DNS resolvers, and dynamic SDK-aware TTL configurations.
13. **`internal/power/`**: Power management (`reboot`, `shutdown`, `soft_reboot`, `recovery`, `bootloader`).
14. **`internal/proxy/`**: Clash/Mihomo configurations and watchdog monitoring.
15. **`internal/qos/`**: Hybrid bandwidth control & traffic prioritization shaper (`tc HTB/IFB` + `iptables`).
16. **`internal/scrcpy/`**: Scrcpy web streaming canvas, H.264 server process management, and touch input event channels.
17. **`internal/smsviewer/`**: AT modem SMS parsing and message inbox management.
18. **`internal/speedtest/`**: Multi-worker Go native speedtest engine with ISP/Colo detection.
19. **`internal/ssh/`**: Dropbear SSH server daemon configuration and state manager.
20. **`internal/sysinfo/`**: Hardware counters `/proc` and `/sys` sensor reader.
21. **`internal/telegram/`**: Bidirectional Telegram Bot daemon & SMS auto-forwarder.
22. **`internal/terminal/`**: WebSocket interactive PTY terminal.
23. **`internal/tunnel/`**: Persistent ARM64 remote daemon tunnels (`cloudflared`, `tailscaled`, `zerotier-one`).
24. **`internal/vnstat/`**: Vnstat bandwidth accounting and telemetry engine.
25. **`internal/worker/`**: Periodic background task scheduler and cron events.
26. **`internal/efs/`, `internal/samsung/`, `internal/shannon/`**: Proprietary vendor baseband interfaces (`//go:build !nomodem`).

### Frontend Structure (`frontend/`)
- **`frontend/src/App.svelte`**: Main application shell with dynamic reactive tab resolution via `registry.ts`.
- **`frontend/src/components/layout/`**: Header, Sidebar, BottomNav, and Toast notifications.
- **`frontend/src/components/tabs/`**: Individual tab components categorized under System, Network, Services, Connectivity, Diagnostics, and About.
- **`frontend/src/components/tabs/vendor_tabs.ts`**: Dual-flavor seam: dynamically registers vendor modem tabs in `dev`, tree-shaken to empty `{}` in `release/no-modem`.
- **`frontend/src/components/ui/`**: Reusable Neo-Brutalist & Modern Clean design components (Card, Button, Badge, Modal, Input, Toggle).
- **`frontend/src/stores/`**: Reactive Svelte 5 rune stores (`auth.svelte.ts`, `navigation.svelte.ts`, `toast.svelte.ts`, `theme.svelte.ts`).
- **`frontend/src/i18n/`**: Fully type-safe internationalization via `typesafe-i18n` supporting Indonesian (`id`) and English (`en`).
- **`frontend/src/api/client.ts`**: Unified HTTP fetch wrapper with error handling and CSRF/auth management.
- **`frontend/embed.go`**: Single-binary asset embed point exporting `DistFS`.

---

## 🧪 Testing & Code Quality

Run tests and verification before submitting code:

```bash
# Frontend validation
cd frontend
bun run check
bun run build
cd ..

# Go formatting and verification
go fmt ./...
go vet ./...

# Run all Go package tests
go test -v ./...

# Android ARM64 compilation verification
GOOS=android GOARCH=arm64 CGO_ENABLED=0 go test -c ./...

# Forensic zero-leak check for no-modem build
python scripts/audit_nomodem.py
```

---

## 📲 Rapid Device Testing (ADB Hot-Replace)

For developers testing on rooted Android hardware over ADB without rebooting:

```powershell
# 1. Cross-compile Android binary
$env:CGO_ENABLED="0"; $env:GOOS="android"; $env:GOARCH="arm64"; go build -ldflags="-s -w" -o webui .

# 2. Push to temporary directory
adb push webui /data/local/tmp/webui

# 3. Replace running module binary and restart daemon instantly
adb shell "su -c 'pkill -9 -f webui; sleep 1; cp /data/local/tmp/webui /data/adb/modules/bfr_webui_go/webui; chmod 755 /data/adb/modules/bfr_webui_go/webui; chown root:root /data/adb/modules/bfr_webui_go/webui; rm -f /data/local/tmp/webui; nohup /data/adb/modules/bfr_webui_go/webui > /data/adb/modules/bfr_webui_go/webui.log 2>&1 &'"

# 4. Forward port to host machine
adb forward tcp:8080 tcp:80
```
Browse to `http://localhost:8080` to verify live updates instantly.
