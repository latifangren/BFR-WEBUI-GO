# CLAUDE.md - Project Rules & Guidelines for Claude Code

## 1. Project Overview
`BFR-WEBUI-GO` is an ultra-lightweight, 100% offline-ready Android System Control Panel & WebUI designed to run as a Magisk / KernelSU / APatch module. It is written in modular Go and uses Svelte 5 + TypeScript + Tailwind CSS for the frontend, all embedded inside a single binary (~10-12MB) with a tiny memory footprint.

---

## 2. Codebase Structure
- `main.go`: Entry point, command line flags, server setup, background workers.
- `internal/auth/`: Cookie-based session authentication manager & password hashing.
- `internal/charger/`: Hardware-specific charging limitation controllers & sysfs scanners.
- `internal/filemanager/`: File navigation, download, upload, and archive management.
- `internal/handlers/`: Web controllers and API request routers.
- `internal/hotspot/`: SoftAP controls, MAC filtering & connected clients ARP parsing.
- `internal/logger/`: Centralized structured logging.
- `internal/modem/`: AT terminal & cellular band locking engine.
- `internal/modules/`: System module detection and command executions.
- `internal/nas/`: Local WebDAV & HTTP media sharing server.
- `internal/network/`: Persistent sysctl values, DNS options, dynamic SDK-aware TTL configurations.
- `internal/power/`: System power actions (`su -c reboot` wrapper).
- `internal/proxy/`: Clash/Mihomo configurations and watchdog loop logic.
- `internal/qos/`: Hybrid bandwidth control & traffic prioritization shaper (`tc HTB/IFB` + `iptables`).
- `internal/scrcpy/`: Scrcpy web integration, rendering and input event channels.
- `internal/smsviewer/`: AT-based/modem SMS parsing and retrieval handlers.
- `internal/speedtest/`: Multi-worker Go speedtest engine with ISP/Colo detection.
- `internal/ssh/`: Dropbear SSH client configuration and state manager.
- `internal/sysinfo/`: Hardware counters `/proc` reading utilities & per-core CPU usage.
- `internal/telegram/`: Bidirectional Telegram Bot daemon & SMS auto-forwarder.
- `internal/terminal/`: WebSocket interactive PTY terminal.
- `internal/tunnel/`: Persistent ARM64 daemon remote access tunnel (`cloudflared`, `tailscaled`, `zerotier-one`).
- `internal/vnstat/`: Vnstat bandwidth logging and analysis wrapper.
- `internal/worker/`: Periodic background task scheduler and cron events.
- `frontend/`: Modern Svelte 5 Single Page Application (embedded via `frontend/embed.go`).

---

## 3. Strict Routing & Verification Rules
- **UI Architecture**: Supports modular UI paradigms (Neobrutal & Modern Clean). Follow design instructions strictly without breaking CSS scoping (`[data-ui-style="..."]`).
- **Cross-Compilation Verification**: Always verify code modifications compile cleanly targeting `GOOS=android GOARCH=arm64` with the Android NDK and `CGO_ENABLED=1`; the Android system resolver is required for DNS. Run host tests as well (`go test ./...`).
- **Tuning Config Isolation**: System-level network tweaks must be driven by variables defined within `network_config.json` and resolved in `internal/network/config.go` dynamically. Never hardcode network config values or execute raw sysctl commands outside these properties.

---

## 4. Agent Behavior & Operational Constraints
- **Strict User Consent & Autonomy**: Adhere strictly to rules in `AGENTS.md` and `CLAUDE.md`. MUST NOT initiate any code modifications, refactoring, or file creations without explicit user requests.
- **Git Operations**: **DO NOT** run `git commit` or `git push` commands unless explicitly requested by the user.
- **No Arbitrary Code Editing**: Do not make arbitrary or unsolicited code modifications.
- **Language & Communication**:
  - Code, inline comments, commit messages, and configurations MUST be written in **English**.
  - ALL direct interaction and communication with the user MUST be conducted in **Indonesian (Bahasa Indonesia)**.
- **Code Length & Modularization**: If any single file contains code that is too long or complex, recommend splitting it into modular files rather than expanding it further.
- **Handling UI Feature Additions / Tabs**:
  - If the user requests a new UI feature or an addition to an existing tab, the agent **MUST** explicitly ask the user whether the feature should be created as a new dedicated tab or added to an existing tab.
  - Provide a recommendation with pros and cons for both options before the user decides.
- **Handling Inquiries, Analyses, and Feature Requests**:
  - If a user request involves analysis, proposes a new feature, ends with a "?" (indicating a question or exploratory intent), or has a tone representing an inquiry or questioning command, the agent **MUST NOT** directly modify the codebase.
  - Present clear recommendations or design candidates, detailing the pros, cons, and trade-offs of each option, and await explicit design/implementation approval from the user.

---

## 5. Strict Modem vs Non-Modem Isolation Rules (Dual-Flavor Distribution)
- **Branch Target Invariants**:
  - `dev`: Full private build containing all proprietary baseband tools (Qualcomm QRTR/DIAG/EFS2, Samsung SecRIL, Tensor Shannon). Uses `HAS_VENDOR_MODEM = true` and full routes in `routes_vendor_modem.go`.
  - `release/no-modem`: Public core release. 100% zero proprietary baseband code. Retains Cellular & Radio Telemetry (`/api/modem/signal`, SIM status, thermal) and SMS. Built with `-tags nomodem`.
- **Seam Preservation Rules**:
  - NEVER register proprietary vendor routes directly in `routes_modem.go`. All vendor routes MUST go through `routes_vendor_modem.go` (tagged `//go:build !nomodem`).
  - `routes_vendor_stub.go` (tagged `//go:build nomodem`) must remain a clean no-op without importing `efs`, `samsung`, or `shannon`.
  - Any new handler or package dealing with proprietary baseband hardware MUST include `//go:build !nomodem`.
  - In frontend, all vendor tabs MUST be registered exclusively through `vendor_tabs.ts` and gated by `HAS_VENDOR_MODEM` in `features.ts`.
  - `bin/sim_switcher.dex` is deprecated and deleted; SIM switching must remain pure native Android IPC (`service call isub 31`).
  - `bin/band_manager.dex` is strictly excluded from `release/no-modem`.
- **Merge Safety**:
  - When merging `dev` into `release/no-modem`, ensure the seams (`features.ts`, `vendor_tabs.ts`, build tags) remain intact so the resulting binary on `release/no-modem` has zero vendor strings or symbols.
