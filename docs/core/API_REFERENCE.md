# BFR-WEBUI-GO API Reference

This document provides complete, definitive documentation for all REST API endpoints and WebSocket channels exposed by the **BFR-WEBUI-GO** system control panel.

> **Interactive API Playground**: When the daemon is running, interactive OpenAPI documentation rendered with Scalar is available at `http://<device-ip>:80/docs` (with raw schema at `/openapi.json`).

---

## 🔒 Authentication & Security Architecture

All API endpoints (except login, auth status, public wallpaper file preview, and the interactive `/docs` UI) require active session authentication.

- **Session Cookie**: Set upon login (`bfr_session=<token>`, `SameSite=Strict`, `HttpOnly`).
- **CSRF Protection**: Stateful POST/PUT/DELETE requests accept and validate the `X-CSRF-Token` header.
- **Security Headers**: All HTTP responses strictly include:
  - `X-Frame-Options: DENY`
  - `X-Content-Type-Options: nosniff`
  - `Referrer-Policy: no-referrer`
- **Request Body Limits**: Enforced via `http.MaxBytesReader`:
  - Standard JSON requests: **1 MB** ceiling.
  - File / Module / Firmware uploads: **32 MB** ceiling.

---

## 1. 🔑 Authentication Endpoints

### `POST /api/auth/login`
Authenticates a user session against configured hash or environment variable (`BFR_PASSWORD`).
- **Request Body**:
  ```json
  { "password": "your_password" }
  ```
- **Response** (`200 OK`):
  ```json
  { "success": true, "token": "..." }
  ```

### `GET /api/auth/status`
Verifies whether the current browser request carries an active, valid session.
- **Response** (`200 OK`):
  ```json
  { "authenticated": true }
  ```

### `POST /api/auth/logout`
Terminates the session and invalidates the session cookie.

### `POST /api/auth/change-password`
Updates the WebUI authentication password.
- **Request Body**:
  ```json
  { "old_password": "old", "new_password": "new" }
  ```

---

## 2. 📊 System Information & Hardware Metrics

### `GET /api/sysinfo` (or `/api/stats`)
Returns realtime hardware metrics, CPU/RAM usage, temperatures, storage, battery status, and network details.
- **Response** (`200 OK`):
  ```json
  {
    "cpu_usage": 15.2,
    "cpu_cores": [12.0, 18.5, 9.0, 14.2],
    "cpu_temp": 38.5,
    "mem_total": 7800000000,
    "mem_used": 3400000000,
    "mem_free": 200000000,
    "mem_available": 4200000000,
    "mem_used_pct": 43.5,
    "battery_level": 85,
    "battery_temp": 31.0,
    "battery_status": "Charging",
    "active_services": [
      { "name": "Web UI Server", "key": "webui", "running": true, "pid": 21800, "cpu": 0.2, "ram": 20.7 }
    ],
    "network_detail": {
      "ip_addresses": ["192.168.100.55"],
      "gateway": "192.168.100.1",
      "dns": ["1.1.1.1 (Active)", "8.8.8.8 (Active)"],
      "wifi_ssid": "Pixel_5G",
      "hotspot_clients": 2
    }
  }
  ```

### `GET /api/sysinfo/governor`
Returns the active CPU scaling governors across all CPU clusters.

### `POST /api/sysinfo/governor`
Applies a CPU governor preset (e.g., `schedutil`, `performance`, `powersave`).

---

## 3. ⚙️ Kernel Tuning & SoC Cluster Management

- `GET /api/kernel/status`: CPU frequencies, cluster topology, available governors, and thermal throttling status.
- `POST /api/kernel/profile`: Sets CPU power profiles (`powersave`, `balanced`, `performance`, `gaming`).
- `POST /api/kernel/cluster`: Configures min/max frequencies per CPU core cluster.
- `POST /api/kernel/vm`: Tunes Linux virtual memory sysctl parameters (`dirty_ratio`, `swappiness`, `vfs_cache_pressure`).

---

## 4. ⚡ Power Management & Automation

### `POST /api/power`
Executes hardware power actions asynchronously.
- **Request Body**:
  ```json
  { "action": "reboot | shutdown | soft_reboot | recovery | bootloader" }
  ```

### `GET /api/power/schedule` & `POST /api/power/schedule`
Manages scheduled reboot and shutdown timers.

---

## 5. 🔋 Smart Battery & PMIC Charger Limiter

- `GET /api/charger/config`: Returns auto-detected PMIC sysfs paths, current charge limit, and bypass status.
- `POST /api/charger/config`: Saves battery stop-level percentage (e.g., stop at 80%, resume at 75%).
- `POST /api/charger/toggle`: Toggles charging limitation daemon on/off.
- `GET /api/charger/probe`: Force re-scans Linux `/sys/class/power_supply` for battery control nodes.

---

## 6. 📁 Advanced File Manager

- `GET /api/files/list?path={path}`: Lists directory entries with octal permissions, file sizes, and mod times.
- `GET /api/files/read?path={path}`: Reads text file contents (max 5MB).
- `POST /api/files/save`: Saves text content to path (`{ "path": "...", "content": "..." }`).
- `POST /api/files/upload`: Multipart upload with `path` and `file`.
- `GET /api/files/download?path={path}`: Downloads binary file stream.
- `POST /api/files/delete`: Deletes file or directory (`{ "path": "..." }`).
- `POST /api/files/rename`: Renames item (`{ "old_path": "...", "new_path": "..." }`).
- `POST /api/files/mkdir` & `POST /api/files/create`: Creates directories or blank files.
- `POST /api/files/copy` & `POST /api/files/move`: Recursive file/folder operations.
- `POST /api/files/batch`: Bulk actions (`delete`, `copy`, `move` across array of paths).
- `POST /api/files/permissions`: Changes octal permissions (`chmod`) and ownership (`chown`).
- `POST /api/files/compress` & `POST /api/files/extract`: ZIP archive compression and extraction.
- `GET /api/files/search?path={root}&query={keyword}`: Recursive filename search.
- `GET /api/files/storage`: Storage usage summary (internal storage, SD card, OTG).

---

## 7. 📦 System Modules, Backups & Partitions

- `GET /api/modules`: Lists installed Magisk / KernelSU / APatch modules.
- `POST /api/modules/toggle`: Enables or disables a module (`{ "id": "...", "enable": true }`).
- `POST /api/modules/install`: Flashes a new module `.zip` package via root manager backend.
- `GET /api/backup/export`: Exports system configuration JSON bundle.
- `POST /api/backup/import`: Restores configuration bundle.
- `GET /api/backup/cloud/config` & `POST /api/backup/cloud/sync`: Cloud WebDAV automated backup synchronization.
- `GET /api/partitions`: Detects UFS/EMMC partitions (`/dev/block/by-name/*`).
- `POST /api/partitions/backup`: Dumps partition raw block image (e.g., `modemst1`, `modemst2`, `boot`).
- `POST /api/partitions/flash`: Writes raw image to partition block device.

---

## 8. 🌐 Network Tuning, DNS & TTL Spoofing

- `GET /api/network/dns`: Returns active interface DNS resolvers and DNS provider presets.
- `POST /api/network/dns`: Applies custom DNS resolvers and iptables port 53 redirection.
- `POST /api/network/dns/reset`: Restores default operator/DHCP DNS servers.
- `GET /api/network/ttl` & `POST /api/network/ttl`: Toggles dynamic TTL spoofing (`iptables -t mangle -A POSTROUTING -j TTL --ttl-set 65`).
- `POST /api/network/ping`: Runs ICMP diagnostics to a host (`{ "host": "1.1.1.1", "count": 4 }`).

---

## 9. 📶 SoftAP Hotspot & Client Management

- `GET /api/hotspot/status`: Returns SoftAP state, active SSID, channel, security mode, and interface.
- `POST /api/hotspot/control`: Enables or disables Android SoftAP tethering.
- `GET /api/hotspot/clients`: Parses ARP cache and DHCP leases to list connected devices, IP, MAC, and hostnames.
- `POST /api/hotspot/mac-filter`: Manages MAC whitelist/blacklist firewall rules.
- `POST /api/hotspot/settings`: Updates SoftAP SSID and passphrase.

---

## 10. 🛡️ Proxy Engine (Clash / Mihomo)

- `GET /api/proxy/status`: Core binary state, uptime, port status, and active configuration mode.
- `POST /api/proxy/control`: Controls core (`start`, `stop`, `restart`, `mode: rule|global|direct`).
- `GET /api/proxy/nodes` & `POST /api/proxy/nodes/select`: Lists outbound proxy groups and selects active node.
- `GET /api/proxy/delay`: Measures latency (HTTP/TCP ping) to selected proxy node.
- `GET /api/proxy/subs`: Manages remote subscription URLs and auto-update cron.
- `GET /api/proxy/hotspot` & `POST /api/proxy/hotspot`: Toggles transparent proxy redirection for connected hotspot clients.
- `GET /api/proxy/watchdog`: Watchdog health check status and auto-recovery rules.

---

## 11. ⚖️ Quality of Service (QoS) & Bandwidth Limiter

- `GET /api/qos/status`: Current traffic shaper state, active interface, download/upload bandwidth limits.
- `POST /api/qos/apply`: Applies HTB / CAKE SQM queue disciplines and IP-specific bandwidth ceilings.
- `POST /api/qos/clear`: Clears all active `tc` queue disciplines and iptables mangle markers.

---

## 12. 📈 Bandwidth Accounting (Vnstat)

- `GET /api/vnstat/stats`: Hourly, daily, and monthly bandwidth telemetry across all network interfaces.
- `POST /api/vnstat/reset`: Resets interface bandwidth accounting database.

---

## 13. 🚀 Multi-Worker Speedtest Engine

- `POST /api/speedtest/start`: Initiates native multi-threaded HTTP download & upload speedtest.
- `GET /api/speedtest/status`: Realtime throughput streaming (bps, jitter, ping, progress).
- `POST /api/speedtest/stop`: Aborts active speedtest worker goroutines.
- `GET /api/speedtest/history`: Historical speedtest result log.

---

## 14. 🚇 Remote Access Tunnels

- `GET /api/tunnel/status`: Detects installed tunnel binaries (`cloudflared`, `tailscaled`, `zerotier-one`) and active connection status.
- `POST /api/tunnel/start`: Launches tunnel daemon with user-provided token or configuration.
- `POST /api/tunnel/stop`: Terminates running tunnel daemon.
- `POST /api/tunnel/upload`: Uploads custom pre-compiled ARM64 tunnel executable directly to device storage.

---

## 15. 🗄️ Local NAS & Media Sharing

- `GET /api/nas/status`: WebDAV and HTTP local file sharing service status.
- `POST /api/nas/start`: Starts local file sharing daemon on designated port (default `:8088`).
- `POST /api/nas/stop`: Stops local file sharing server.

---

## 16. 🤖 Telegram Bot & Dropbear SSH

### Telegram Bot
- `GET /api/telegram/status`: Bot daemon status and webhook/polling health.
- `POST /api/telegram/config`: Configures Telegram Bot Token, Admin Chat ID, and SMS auto-forwarding flags.
- `POST /api/telegram/control`: Starts, stops, or restarts the bot worker daemon.

### Dropbear SSH Daemon
- `GET /api/ssh/status`: Dropbear daemon status, listening port, and PID.
- `POST /api/ssh/config`: Configures SSH port (default `:2222`), root login permissions, and authorized keys.
- `POST /api/ssh/control`: Starts or stops Dropbear daemon.

---

## 17. 📱 Cellular Radio Telemetry & SMS Viewer

- `GET /api/modem/signal`: Cellular network status, RAT (LTE/5G NR), RSRP, RSRQ, RSSI, SINR, eNB/gNB ID, and Cell ID.
- `GET /api/modem/sim/status`: SIM slot status, IMSI, ICCID, operator name, and roaming state.
- `POST /api/modem/sim/switch`: Switches active SIM subscription via native AOSP telephony IPC (`service call isub 31`).
- `GET /api/modem/thermal`: Cellular baseband RF and transceiver temperature sensors.
- `GET /api/modem/cell_scan`: Scans neighboring cell towers and carrier frequencies.
- `GET /api/sms/inbox`: Reads SMS inbox messages directly from Android telephony provider database.

---

## 18. 📡 Proprietary Vendor Baseband (*Full Private `dev` Build Only*)

> **Seam Notice**: In public distribution builds (`release/no-modem`), all endpoints below are completely stripped and compiled out via build tags (`//go:build !nomodem`).

### Generic Band Locking & AT Commands
- `POST /api/modem/bands`: Applies LTE/5G NR band mask locks via AT commands or modem drivers.
- `POST /api/modem/at`: Sends raw AT command to cellular modem interface (`/dev/smd11`, `/dev/at_usb0`).
- `POST /api/modem/cell_lock`: Locks modem to specific EARFCN / PCI cell tower.
- `POST /api/modem/cell_lock/clear`: Releases cell tower lock.

### Samsung SecRIL Endpoints (`/api/samsung/*`)
- `GET /api/samsung/status`: Samsung modem interface state and active bands.
- `POST /api/samsung/lock`: Locks LTE/NR bands via Samsung RIL IPC.
- `POST /api/samsung/auto`: Restores automatic multi-band selection.

### Google Tensor Shannon Endpoints (`/api/shannon/*`)
- `GET /api/shannon/status` & `POST /api/shannon/lock`: Band locking for Shannon modem hardware.
- `GET /api/shannon/ca/status`: Shannon LTE Carrier Aggregation (CA) configuration document.
- `POST /api/shannon/ca/upload`, `/save`, `/validate`: Edits and validates Shannon CA combos.
- `GET /api/shannon/nr/status` & `POST /api/shannon/nr/upload`: 5G NR and EN-DC policy tuning.

### Qualcomm Snapdragon EFS2 & DIAG Endpoints (`/api/efs/*`, `/api/qualcomm/*`)
- `GET /api/efs/status`: DIAG port connection status (`/dev/diag`).
- `POST /api/efs/connect` & `/disconnect`: Opens/closes DIAG kernel port session.
- `GET /api/efs/list?path=...`: Lists files within Qualcomm EFS filesystem.
- `GET /api/efs/read` & `POST /api/efs/write`: Reads and writes EFS item files (with auto-backup).
- `POST /api/efs/nv/read` & `POST /api/efs/nv/write`: Reads and writes raw NV items.
- `POST /api/efs/spc`: Sends 6-digit Service Programming Code (SPC `000000`) authentication.
- `POST /api/efs/ssr`: Triggers Subsystem Restart (SSR) of Qualcomm MPSS modem core.
- `GET /api/efs/imei` & `POST /api/efs/imei/write`: Reads / writes IMEI NV items with checksum calculation.
- `GET /api/qualcomm/mbn` & `POST /api/qualcomm/mbn/activate`: Carrier MBN policy overview and activation.

---

## 19. 💻 WebSockets

### `GET /api/terminal/ws`
Full interactive root pseudo-terminal (PTY) session over WebSocket.
- Uses xterm.js binary frames for bidirectional stdin/stdout streaming and window resize packets.

### `GET /api/scrcpy/ws`
High-performance Android Remote Screen Mirroring & Touch Input channel.
- **Outbound Stream**: Hardware H.264 video NAL units decoded by client browser using `WebCodecs`.
- **Inbound Stream**: Binary 20-byte control packets injecting pointer events (tap, drag, swipe, mouse coordinates) directly into Android `app_process`.
- Includes automated graceful fallback to `screencap` JPEG streaming if hardware server is unavailable.

### `GET /api/logs/logcat/stream`
Live system logcat and daemon stdout event streaming over WebSocket.
