# Hardening & Modularization Plan

> **Status**: Draft (read-only audit baseline)
> **Target Branch**: `release/1.3.2`
> **Audit Date**: 2026-12-29
> **Baseline HEAD**: `2e19660` (`fix(scrcpy): resolve golangci-lint S1033 and SA2001 findings`)

This document tracks safety guardrails, architectural layering fixes, and modularization targets across `BFR-WEBUI-GO`, modeled after the `scrcpy` refactor and hardening pass (`f25de75`, `75e85d7`, `113b400`, `18c93c3`, `2e19660`).

## Guiding Principles

- Fix highest-risk bugs and security guardrails first with minimal, reviewable diffs.
- Keep verified runtime behaviors intact; never mix unrelated refactoring into bug fixes.
- Preserve Neo-Brutalist (AMOLED/Light) visuals, Sakuga controls, and `$LL.*` i18n keys on frontend splits.
- Preserve `dev` vs `release/no-modem` isolation seams (`routes_vendor_modem.go`, `routes_vendor_stub.go`, `features.ts`, `vendor_tabs.ts`).
- End each phase with targeted verification (`go vet`, `go test -race`, `go build -tags nomodem`, Android ARM64 NDK `CGO_ENABLED=1` build, and `npm run check && npm run build` when touching frontend).

## Baseline Notes (Already Verified Clean)

- `go build -tags nomodem -o /dev/null .` succeeds.
- `internal/proxy/proxy.go:82-90` and `internal/terminal/terminal.go:146-148` already call `cmd.Wait()`.
- Frontend has no `{@html` usage and no unpaired `setInterval()` calls without `clearInterval()`.
- `internal/kernel/vm.go:49` already validates `tcpCongestion` via `isValidIdentifier`.
- `internal/hotspot/tethering.go:125,137` already wraps `cleanSSID`/`cleanPass` with `escapeSedReplacement` and `shellSingleQuote`.

---

## Phase 1 — Backend Safety Guardrails (P0 & P1)

- [x] **1.1 Fix nanosecond timeout bug in `internal/qos/qos.go`**
  - Lines `192`, `197`, `281`, `383`, `459`: replace bare integer durations (`5`, `10`) passed to `config.ExecSuTimeout(d time.Duration, ...)` with `5*time.Second` / `10*time.Second`.
  - Verify `iface` validation alongside existing `net.ParseIP` validation on `client.IP` (`isValidIface` regex `^[a-zA-Z0-9._-]{1,15}$`).
  - Add unit tests for QoS validation and command building (`TestIsValidIface`, `TestRejectInvalidIface`).
- [x] **1.2 Close shell injection in `internal/tunnel/tunnel.go`**
  - Lines `364` (`cfg.TailscaleAuthKey`) and `385` (`cfg.ZeroTierNetworkID`): add strict format/allowlist validation and shell quoting (including `binPath`) before passing to `config.ExecSuTimeout`.
  - Add unit tests covering valid inputs and injection payloads (`TestValidateTailscaleAuthKey`, `TestValidateZeroTierNetworkID`, `TestShellSingleQuote`, `TestStartTunnelRejectsInvalidInputsBeforeExec`).
- [x] **1.3 Close governor shell injection in `internal/kernel/cpu.go`**
  - Lines `151`, `162`, `186`: validate `governor` with `isValidIdentifier(governor)` (matching `internal/kernel/vm.go:49`).
  - Add unit tests for governor validation (`TestGovernorValidation`).
- [x] **1.4 Add `cmd.Wait()` reaper & larger scanner buffer in `internal/handlers/logcat_handler.go`**
  - Lines `66-79`: extracted `startLogcatCmd` & `streamCmd` so `cmd.Wait()` is called on both primary `cmd` and `cmdFallback` paths after `scanner.Scan()` finishes; added `<-done` sync on handler exit.
  - Bump scanner buffer (`scanner.Buffer(make([]byte, 64*1024), 256*1024)`) so lines >64KB do not terminate the stream.
  - Add unit tests (`TestLogcatStreamCmd_StreamsLongLineAndReaps`, `TestLogcatStreamCmd_KillsAndReapsOnWriteError`).
- [x] **1.5 Add `cmd.Wait()` reaper in `internal/tunnel/tunnel.go`**
  - Added shared `launchProcess` + `reapProcess` with generation tracking (`gen uint64`, `cmdDone chan struct{}`) and `outputWG.Wait()` before `cmd.Wait()`; `StopTunnel()` unlocks before killing and waits up to 2s.
  - Add unit tests (`TestReaperNaturalExitClearsState`, `TestReaperStopKillsAndReapsCleanly`, `TestReaperStaleGenerationDoesNotClearNewerSession`).
- [x] **1.6 Minor quoting & edge-case tests**
  - `internal/proxy/proxy.go:71`: added `tailLogShellCommand` reusing `shellQuote(logFile)` + `TestTailLogShellCommandQuoting`.
  - `internal/hotspot/tethering.go:125,137`: added `internal/hotspot/tethering_escape_test.go` covering `&`, `\`, `|`, `'`, `"`, including real `sed -i` temp-file check (no production bug found).
- [x] **Phase 1 Verification Gate**
  - [x] `go vet ./...`
  - [x] `go test -race ./internal/qos/... ./internal/tunnel/... ./internal/kernel/... ./internal/proxy/... ./internal/hotspot/... ./internal/handlers/...` (195 passed in 6 packages)
  - [x] `go build -tags nomodem -o /dev/null .`
  - [x] Android ARM64 NDK (`CGO_ENABLED=1`) build (`19.2M`)
  - [x] Smoke test on Galaxy Z Flip 3 (`RRCT700CDBJ`) — Logcat, QoS, and Proxy Logs confirmed OK by owner; Tunnel covered by unit tests only (no external tunnel binaries installed on device).

---

## Phase 2 — Layering & `nomodem` Seam Consistency

- [x] **2.1 Extract `internal/logcat/` service from `internal/handlers/logcat_handler.go`**
  - Moved `os/exec`, `bufio`, `io`, `config.SUBin`, startup fallback, 256KB scanner buffer, and `cmd.Wait()` reaper into `internal/logcat/logcat.go` (tests moved to `internal/logcat/logcat_test.go`).
- [x] **2.2 Align `//go:build !nomodem` tags across vendor packages**
  - Updated 42 files (`internal/efs/` 29, `internal/shannon/` 12, `internal/samsung/` 1; `samsung_test.go` already tagged) — header-only build-tag changes.
- [x] **2.3 Centralize direct frontend `fetch()` and `EventSource` calls into API client**
  - Added `requestBlob` (`api.blob`) and `createEventSource` (`api.eventSource`) in `frontend/src/api/client.ts`.
  - Migrated `TabFileManager.svelte`, `ShannonCAEditor.svelte` (×2), `TabTools.svelte`, and `ProxyLogs.svelte` (`grep` confirms 0 direct `fetch()`/`new EventSource()` left in `frontend/src/components/`).
- [x] **Phase 2 Verification Gate**
  - [x] `go vet ./...` & `go test -race ./internal/logcat/... ./internal/handlers/...` (ok)
  - [x] `go build -tags nomodem` + `go tool nm` confirmed zero `internal/(efs|shannon|samsung).` symbols
  - [x] `cd frontend && npm run check && npm run build` (0 errors, 0 warnings)

---

## Phase 3 — Backend Go Modularization (Largest Hotspots)

- [x] **3.1 `internal/proxy/` (4,727 lines / 12 files)** *(pure structural split)*
  - Split `installer.go` (916) → `installer.go` (480), `installer_resolve.go` (264), `installer_extract.go` (193).
  - Split `firewall.go` (739) → `firewall.go` (298), `firewall_rules.go` (448).
  - Split `service.go` (725) → `service.go` (320), `service_config.go` (415).
  - Note: existing `runPrivilegedCmd` & `shellQuote` remain reused in `service.go`; further helper consolidation optional.
- [x] **3.2 `internal/handlers/` (7,634 lines / 46 files)** *(pure structural split)*
  - Split `efs_handler.go` (715) → `efs_handler.go` (149), `efs_handler_files.go` (407), `efs_handler_backup.go` (179) — all tagged `//go:build !nomodem`.
  - Split `proxy_handler.go` (542) → `proxy_handler.go` (193), `proxy_handler_cores.go` (116), `proxy_handler_config.go` (249).
  - Optional later: `shannon_ca_handler.go` (492) and `file_handler.go` (470) when next modified.
- [ ] **3.3 Large single-file packages (opportunistic)**
  - `internal/qos/qos.go` (509) → `config.go`, `tc.go`, `iptables.go`
  - `internal/tunnel/tunnel.go` (489) → `config.go`, `manager.go`, `providers.go`
  - `internal/telegram/bot.go` (761) → `config.go`, `lifecycle.go`, `polling.go`
  - `internal/speedtest/speedtest.go` (659) & `internal/charger/charger.go` (498) → split only when actively worked on.
- [ ] **3.4 Vendor baseband packages (low priority unless touching baseband)**
  - `internal/efs/efs2_linux.go` (1,079), `internal/efs/diag_linux.go` (572), `internal/efs/nv_manager.go` (564)
  - `internal/modem/netmonster_parser.go` (867), `internal/modem/modem.go` (626), `internal/modem/qrtr_bands.go` (601)
  - `internal/shannon/nr_proto.go` (851), `internal/shannon/shannon_linux.go` (741)
  - Goal: separate transport/codec/command runners from operations and parsers.
- [x] **Phase 3 Verification Gate (3.1–3.2)**
  - [x] `go vet ./...` & `go vet -tags nomodem ./internal/handlers/...`
  - [x] `go test -race ./internal/proxy/... ./internal/handlers/...` (93 passed in 2 packages)
  - [x] `go build -tags nomodem -o /dev/null .`
  - [x] Android ARM64 NDK (`CGO_ENABLED=1`) build (`19.2M`)

---

## Phase 4 — Frontend Svelte 5 Modularization (`TabScrcpy` Pattern)

> Baseline: 37,487 lines in `frontend/src` (excluding `i18n/`).

- [x] **4.1 Shannon (2,199 lines / 2 files)** *(pure modular split)*
  - `TabShannon.svelte` (1,028 → 400) & `ShannonCAEditor.svelte` (1,161 → 211) + `shannonTypes.ts`, `ShannonBandsCard.svelte`, `ShannonRatModePanel.svelte`, `ShannonVonrDiagPanel.svelte`, `ShannonNREditorCard.svelte`, `ShannonLTEEditorCard.svelte`, `ShannonLTEModals.svelte`.
- [x] **4.2 Overview (`TabOverview.svelte`, 1,074 lines)** *(pure modular split)*
  - `TabOverview.svelte` (1,074 → 48) + `overviewUtils.ts`, `OverviewGauges.svelte`, `OverviewShortcuts.svelte`, `OverviewQuickActions.svelte`, `OverviewDeviceSpecs.svelte`, `OverviewCpuModal.svelte`, `OverviewBatteryModal.svelte`, `OverviewNetworkModal.svelte`.
- [x] **4.3 Appearance (`AppearanceModal.svelte`, 995 lines)** *(pure modular split)*
  - `AppearanceModal.svelte` (995 → 276) + `appearance/` (`types.ts`, `AppearanceThemeSection.svelte`, `AppearanceLayoutSection.svelte`, `AppearanceNeoTuningSection.svelte`, `AppearanceGlassTuningSection.svelte`, `AppearanceLoginWallpaperSection.svelte`).
- [x] **4.4 Qualcomm (6,961 lines / 13 files)** *(priority subset completed)*
  - `QualcommEFS.svelte` (951 → 580) + `qualcommEfsTypes.ts`, `QualcommEFSStatusCard.svelte`, `QualcommEFSTable.svelte` (reusing `EfsEditorModal` & `EfsModals`).
  - `QualcommNV.svelte` (803 → 382) + `qualcommNvTypes.ts`, `QualcommNVItemList.svelte`, `QualcommNVDetailPanel.svelte`, `QualcommNVModals.svelte`.
  - Secondary (optional later): `QualcommCapability.svelte` (698), `QualcommIMEI.svelte` (686), `QualcommBands.svelte` (674).
- [ ] **4.5 Single-file tabs (700–810 lines, prioritized by usage)**
  - `TabNAS.svelte` (807)
  - `TabSamsung.svelte` (795)
  - `TabCharger.svelte` (783)
  - `TabQoS.svelte` (745) — ideal to pair after Phase 1.1 if UI changes are needed
  - `TabModem.svelte` (713)
- [ ] **4.6 `TabScrcpy.svelte` (1,095 lines, optional)**
  - Extract header/toolbar and canvas overlay only if UI changes are requested.
- [ ] **Phase 4 Verification Gate (4.1–4.4)**
  - [x] Neo-Brutalist (AMOLED/Light) styles, Sakuga controls, and `$LL.*` keys preserved
  - [x] `cd frontend && npm run check && npm run build` (0 errors, 0 warnings)
  - [ ] Visual and interaction check on browser / Galaxy Z Flip 3 per split tab *(pending deploy)*

---

## Progress Log

| Date | Item | Commit | Notes |
|---|---|---|---|
| 2026-12-29 | Plan created from read-only audit | *(uncommitted)* | Baseline `release/1.3.2` at `2e19660` |
| 2026-12-29 | Phase 1 (1.1–1.6) completed & host/NDK verified | `7ff2a46`, `f55ce18` | `go vet ./...`, `-race` 195 passed (6 pkgs), `-tags nomodem`, Android ARM64 NDK `19.2M` all green; device deploy `ca0a2304...` PID `8310`, owner confirmed Logcat/QoS/Proxy OK (Tunnel not tested live: no binaries) |
| 2026-12-29 | Phase 2 (2.1–2.3) completed & verified | `691c22f`, `6cc734a`, `8f96de6`, `bd4b2c3` | `internal/logcat/` extracted, 42 vendor files aligned to `!nomodem` (`ZERO_VENDOR_PKG_SYMBOLS`), 5 direct `fetch`/`EventSource` centralized; deployed `1404be2f...` PID `11769` |
| 2026-12-29 | Phase 3 (3.1–3.2) structural split completed & verified | `abf5479`, `119092d`, `4a0a8db` | Split `installer.go`, `firewall.go`, `service.go`, `efs_handler.go` (`!nomodem`), `proxy_handler.go` into 13 focused files; `go vet`, `-race` (93 passed), `-tags nomodem`, Android ARM64 NDK `19.2M` all green |
| 2026-12-30 | Phase 4.1–4.3 frontend split completed & verified | *(uncommitted)* | Split `TabShannon`, `ShannonCAEditor`, `TabOverview`, `AppearanceModal`; `npm run check && npm run build` green (`0 errors, 0 warnings`, 4185 modules), zero direct `fetch`/`EventSource` |
| 2026-12-30 | Phase 4.4 priority (`QualcommEFS`, `QualcommNV`) split completed & verified | *(uncommitted)* | Split into 9 focused files (reusing `EfsEditorModal`/`EfsModals`); `npm run check && npm run build` + `-tags nomodem` build green; browser check pending |
