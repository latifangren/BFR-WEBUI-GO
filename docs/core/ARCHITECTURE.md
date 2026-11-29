# Struktur & Arsitektur Proyek BFR-WEBUI-GO

Dokumen ini menjelaskan arsitektur folder dan struktur berkas repositori **BFR-WEBUI-GO**, mencakup komponen Backend Go, Frontend Modern Svelte 5, Modul Android (Magisk/KernelSU/APatch), serta struktur dokumentasi baru yang terorganisir.

---

## 📁 Pohon Direktori Utama

```text
BFR-WEBUI-GO/
├── main.go                      # Entry point aplikasi, inisialisasi server & flag CLI
├── tweaks.json                  # Konfigurasi bawaan untuk optimasi jaringan & kernel
│
├── module/                      # Isi modul Magisk (persis isi file ZIP rilis)
│   ├── module.prop              # Metadata modul Android (id, name, version v1.2.9, author)
│   ├── customize.sh             # Script instalasi & setup izin saat di-flash via Root Manager
│   ├── service.sh               # Script startup otomatis saat booting perangkat Android
│   ├── system.prop              # System properties bawaan modul Android
│   ├── uninstall.sh             # Script penghentian daemon saat modul dihapus
│   ├── update.json              # Manifest update Magisk (version, zipUrl, changelog)
│   ├── env.example              # Contoh konfigurasi environment (ikut di dalam ZIP)
│   ├── META-INF/                # Skrip installer Magisk (update-binary, updater-script)
│   └── bin/                     # Biner & alat bantu (dropbear, scrcpy-server.jar)
│
├── scripts/                     # Skrip build & packaging (dijalankan dari root repo)
│   ├── build.sh                 # Build biner Android ARM64 (Linux/macOS/Termux)
│   ├── build.bat                # Build biner Android ARM64 (Windows)
│   ├── build_zip.bat            # Build + packaging ZIP Magisk (Windows)
│   ├── build-release.bat        # Build dual-varian + packaging ZIP (Windows)
│   └── audit_nomodem.py         # Audit forensik zero-leak biner no-modem
│
├── .github/                     # GitHub Actions CI/CD Workflows
│   └── workflows/
│       ├── codeql.yml           # Static security analysis
│       ├── quality.yml          # Frontend check & Go unit test verification
│       └── release.yml          # Automated release & Magisk zip packager
│
├── docs/                        # Folder Dokumentasi Proyek Terstruktur
│   ├── README.md                # [Utama] Indeks Navigasi & Peta Dokumentasi
│   │
│   ├── core/                    # Dokumentasi Resmi & Spesifikasi Inti (Living Docs)
│   │   ├── API_REFERENCE.md     # Referensi REST API & WebSockets (Lengkap)
│   │   ├── ARCHITECTURE.md      # Struktur & Arsitektur Repositori (Dokumen Ini)
│   │   ├── DESIGN.md            # Spesifikasi Desain UI/UX & 9 Tema Warna
│   │   ├── MODEM-ISOLATION.md   # Aturan Isolasi Dual-Flavor (dev vs release/no-modem)
│   │   └── SECURITY.md          # Kebijakan Keamanan, Sandbox, & Hardening
│   │
│   ├── guides/                  # Panduan Operasional & Langkah Demi Langkah
│   │   ├── INSTALLATION_ID.md   # Panduan Instalasi (Bahasa Indonesia)
│   │   ├── INSTALLATION_EN.md   # Panduan Instalasi (English)
│   │   └── DEVELOPMENT.md       # Panduan Kompilasi, Setup & ADB Testing
│   │
│   ├── research/                # Riset Hardware, Telemetri & Reverse Engineering
│   │   ├── PIXEL5-MODEM.md      # Catatan Partisi EFS & Baseband Qualcomm Pixel 5
│   │   └── modemcaps/           # Dokumentasi Lengkap Teardown APK ModemCaps (9 Berkas)
│   │       ├── README.md        # Indeks Riset ModemCaps
│   │       ├── spec-qualcomm.md # Spek Implementasi Fitur ModemCaps untuk Jalur Qualcomm
│   │       └── ...              # Berkas analisa Ghidra, dekripsi string, kamus TSV
│   │
│   ├── archive/                 # Arsip RFC & Rencana Fitur yang Sudah Terlaksana
│   │   ├── FRONTEND_REWRITE_PLAN.md   # [Selesai] Migrasi Alpine.js ke Svelte 5 + Vite
│   │   ├── MODULAR_NAVIGATION_PLAN.md # [Selesai] Desain Tri-Engine Navigasi
│   │   └── I18N_SCOPING_PLAN.md       # [Selesai] Evaluasi & Implementasi typesafe-i18n
│   │
│   └── assets/                  # Aset Media Dokumentasi
│       └── qris.jpg             # Gambar showcase QRIS donasi penulis
│
├── internal/                    # Kode Sumber Backend (Go Internal Packages)
│   ├── auth/                    # Sesi login, Cookie SameSite=Strict, CSPRNG Token
│   ├── charger/                 # Kontrol sysfs pengisian daya baterai & auto-detect PMIC
│   ├── config/                  # Pengaturan Environment Variables terpusat (BFR_*)
│   ├── efs/                     # Driver EFS2 Qualcomm DIAG/QMI (//go:build !nomodem)
│   ├── filemanager/             # Modul operasi berkas (ops, archive, search, perm)
│   ├── handlers/                # HTTP Routers & Modular Domain Handlers (routes_system, routes_network, routes_modem, routes_vendor_modem, routes_services, routes_kernel)
│   ├── hotspot/                 # Kontrol SoftAP hotspot, client ARP, & MAC filtering
│   ├── logger/                  # Stream log sistem & audit aktivitas real-time
│   ├── modem/                   # Kontrol modem seluler, kalkulasi sinyal RSRP/RSRQ/SINR
│   ├── modules/                 # Deteksi dan manajemen modul sistem Magisk/KSU/APatch
│   ├── nas/                     # Integrasi file sharing & WebDAV backup cloud sync
│   ├── network/                 # Tweaks sysctl, DNS resolver, RPS, MTU, & TTL dynamic
│   ├── power/                   # Eksekusi aksi daya (reboot, shutdown, bootloader, dll)
│   ├── proxy/                   # Kontrol daemon Clash/Mihomo & watchdog loop
│   ├── qos/                     # Manajemen Quality of Service & bandwidth shaping
│   ├── samsung/                 # Driver SecRIL modem Samsung (//go:build !nomodem)
│   ├── scrcpy/                  # Sesi Web Mirroring Layar Android & input touch
│   ├── shannon/                 # Driver modem Tensor Shannon (//go:build !nomodem)
│   ├── smsviewer/               # Pembaca database SMS Android & inbox viewer
│   ├── speedtest/               # Native multi-worker Go speedtest engine
│   ├── ssh/                     # Kontrol daemon SSH / Dropbear
│   ├── sysinfo/                 # Polling hardware counters, CPU, RAM, Suhu, & Network
│   ├── telegram/                # Telegram bot remote management & command keyboards
│   ├── terminal/                # Interactive PTY Root Web Terminal via WebSocket
│   ├── tunnel/                  # Cloudflare / Tailscale / ZeroTier remote tunnel manager
│   ├── vnstat/                  # Pemantauan penggunaan data lalu lintas jaringan proc
│   └── worker/                  # Background worker & cron scheduler loop
│
└── frontend/                    # Frontend Single Page Application (Svelte 5 + Vite + Bun)
    ├── bun.lock                 # Lockfile dependensi Bun
    ├── package.json             # Manifest dependensi & script frontend
    ├── svelte.config.js         # Konfigurasi compiler Svelte 5
    ├── tsconfig.json            # TypeScript configuration
    ├── index.html               # Entry point HTML Single Page Application
    │
    └── src/                     # Kode Sumber Frontend Svelte 5
        ├── App.svelte           # Root application shell & router view
        ├── main.ts              # Frontend mounting entry point
        │
        ├── assets/              # Aset Statis Frontend (qris.jpg, dll)
        │
        ├── api/                 # API Client layer
        │   └── client.ts        # Typed fetch client dengan interceptor & auth handler
        │
        ├── config/              # Konfigurasi Fitur & Dual-Flavor Seam
        │   └── features.ts      # Flag HAS_VENDOR_MODEM (true di dev, false di no-modem)
        │
        ├── i18n/                # Internationalization Engine (typesafe-i18n)
        │   ├── i18n-types.ts    # Generated TypeScript definitions untuk pesan i18n
        │   ├── i18n-svelte.ts   # Svelte adapter store ($LL)
        │   ├── en/              # Terjemahan Bahasa Inggris
        │   └── id/              # Terjemahan Bahasa Indonesia
        │
        ├── components/          # Komponen Svelte 5 Berbasis Kategori
        │   ├── layout/          # Header, Sidebar, BottomNav, Toasts, AppearanceModal
        │   ├── ui/              # Komponen Reusable (Card, Button, Badge, Modal, Input)
        │   └── tabs/            # Tab Views & registry.ts
        │       ├── registry.ts         # Registri tab dinamis
        │       ├── vendor_tabs.ts      # Seam tab vendor modem (tree-shaken di no-modem)
        │       ├── overview/           # Tab Overview & CasaOS Application Shortcuts
        │       ├── sysinfo/            # Tab System Info, Hardware Sensors, CPU Cores
        │       ├── network/            # Tab Network Tweaks, DNS, TTL, MTU, Interfaces
        │       ├── vnstat/             # Tab Vnstat Bandwidth Accounting & Quota
        │       ├── proxy/              # Tab Clash/Mihomo Proxy Controller
        │       ├── modem/              # Tab Cellular Modem, Bands, & Signal Metrics
        │       ├── hotspot/            # Tab SoftAP Hotspot & Client Filtering
        │       ├── files/              # Modular Dual-Pane File Manager
        │       ├── terminal/           # Tab Web Terminal PTY xterm.js
        │       ├── scrcpy/             # Tab Android Screen Mirroring & Controls
        │       ├── charger/            # Tab Battery Charging Limiter & PMIC Controller
        │       ├── ssh/                # Tab Dropbear SSH Server Manager
        │       ├── sms/                # Tab SMS Inbox Reader & AT Commands
        │       ├── nas/                # Tab LAN Web Share & NAS File Server
        │       ├── tunnel/             # Tab Cloudflare / Tailscale / ZeroTier Tunnel
        │       ├── logs/               # Tab Live Daemon Logs & Logcat Stream
        │       ├── modules/            # Tab Magisk / KernelSU Module Manager
        │       ├── tools/              # Tab Peralatan Sistem & Snapshot Backup
        │       ├── telegram/           # Tab Bot Telegram Remote Management
        │       ├── speedtest/          # Tab Native Multi-Thread Speedtest
        │       ├── qos/                # Tab Smart Bandwidth Limiter & SQM CAKE
        │       ├── kernel/             # Tab CPU Frequency & Governor Tuner
        │       ├── qualcomm/           # Tab Qualcomm Baseband EFS/DIAG (dev only)
        │       ├── samsung/            # Tab Samsung SecRIL Baseband (dev only)
        │       ├── shannon/            # Tab Tensor Shannon Baseband (dev only)
        │       └── about/              # Tab About & Donasi QRIS
        │
        ├── stores/              # Svelte 5 Rune Reactive Stores
        │   ├── auth.svelte.ts          # State otentikasi sesi & token
        │   ├── navigation.svelte.ts    # State tab aktif, layout (topbar/sidebar)
        │   ├── theme.svelte.ts         # 9 Theme palettes & 2 UI styles switcher
        │   └── toast.svelte.ts         # Global notification toast store
        │
        └── styles/              # Global Styles
            └── app.css          # Tailwind directives & Neo-Brutalist utility classes
```
