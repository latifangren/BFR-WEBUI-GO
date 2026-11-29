# 📚 BFR-WEBUI-GO Documentation Hub

Welcome to the documentation repository for **BFR-WEBUI-GO**, an ultra-lightweight Android System Control Panel & WebUI built for Magisk, KernelSU, and APatch root environments.

---

## 🗂️ Documentation Directory Structure

The documentation is organized into clear functional categories:

```text
docs/
├── README.md                      # [You are here] Documentation directory index
│
├── core/                          # Living Architecture & Core Technical Specs
│   ├── API_REFERENCE.md           # Complete REST API & WebSocket endpoint reference
│   ├── ARCHITECTURE.md            # Repository anatomy & component structural map
│   ├── DESIGN.md                  # Dual-paradigm UI/UX, Neobrutalism & 9 theme palettes
│   ├── MODEM-ISOLATION.md         # Dual-flavor architecture (dev vs release/no-modem)
│   └── SECURITY.md                # Threat model, input sanitization, and security policies
│
├── guides/                        # Operational & Developer Guides
│   ├── INSTALLATION_ID.md         # Panduan Instalasi (Bahasa Indonesia)
│   ├── INSTALLATION_EN.md         # Installation Guide (English)
│   └── DEVELOPMENT.md             # Local setup, compilation, dual-flavor build, and ADB testing
│
├── research/                      # Hardware Research & Reverse Engineering
│   ├── PIXEL5-MODEM.md            # Google Pixel 5 (SM7250) EFS2 & baseband partition architecture
│   └── modemcaps/                 # Deep teardown analysis of Qct Modem Capabilities
│       ├── README.md              # ModemCaps research index & executive summary
│       ├── spec-qualcomm.md       # Implementation spec for Qualcomm EFS capability features
│       ├── analisis-utama.md      # Primary teardown report & decompiled application flow
│       ├── dekripsi-string.md     # 3,092 decrypted strings & SplitMix64 key extraction
│       ├── pendalaman-native-shell.md # Ghidra native analysis & root shell execution chain
│       ├── referensi-efs-token.md # Quick reference for Qualcomm EFS tokens & paths
│       ├── peta-ke-bfr.md         # Feature gap analysis & mapping to BFR-WEBUI-GO
│       ├── laporan-alur-java.md   # Java decompilation call paths & citations
│       ├── catatan-native-ghidra.md # Ghidra pseudocode analysis for liba.so / libb.so
│       └── kamus-string.tsv       # Complete dictionary of decrypted constant strings
│
├── archive/                       # Completed Project Plans & Historical RFCs
│   ├── FRONTEND_REWRITE_PLAN.md   # [Completed] Migration from Alpine.js to Svelte 5 + Vite
│   ├── MODULAR_NAVIGATION_PLAN.md # [Completed] Tri-Engine navigation (Topbar vs Sidebar)
│   └── I18N_SCOPING_PLAN.md       # [Completed] Internationalization scoping & typesafe-i18n
│
└── assets/                        # Documentation images & static media
    └── qris.jpg                   # Donation & author QRIS showcase image
```

---

## 📌 Document Quick Links

### 1. 🏛️ Core Architecture (`docs/core/`)
- [**API Reference**](core/API_REFERENCE.md) — Comprehensive guide to all HTTP REST routes and WebSocket streaming channels.
- [**Architecture & Directory Structure**](core/ARCHITECTURE.md) — Structural breakdown of backend Go packages, Svelte 5 frontend, and Android module files.
- [**UI/UX Design Specification**](core/DESIGN.md) — Layout governance, Neobrutalism vs Modern Clean paradigms, and 9 color themes.
- [**Dual-Flavor Modem Isolation**](core/MODEM-ISOLATION.md) — Seam rules and forensic leak verification separating private `dev` from public `release/no-modem`.
- [**Security Policy**](core/SECURITY.md) — Threat model, parameter sanitization, Zip Slip prevention, and vulnerability reporting.

### 2. 📖 User & Developer Guides (`docs/guides/`)
- [**Panduan Instalasi (ID)**](guides/INSTALLATION_ID.md) — Langkah pemasangan modul via Magisk/KernelSU/APatch dan shell root.
- [**Installation Guide (EN)**](guides/INSTALLATION_EN.md) — Step-by-step module installation and environment configuration.
- [**Development Guide**](guides/DEVELOPMENT.md) — Local prerequisites, frontend build, cross-compilation for ARM64, and ADB hot-replace.

### 3. 🔬 Hardware Research (`docs/research/`)
- [**Google Pixel 5 Hardware Notes**](research/PIXEL5-MODEM.md) — Qualcomm SM7250 partition layouts, EFS2 golden master recovery, and sysrq reset experiments.
- [**ModemCaps Reverse Engineering**](research/modemcaps/README.md) — Complete reverse-engineering repository for Qualcomm baseband capability tuning.

### 4. 📦 Archive & Completed Plans (`docs/archive/`)
- [**Frontend Modernization Plan**](archive/FRONTEND_REWRITE_PLAN.md) — Technical blueprint for Svelte 5 + TypeScript + Vite migration (Completed).
- [**Modular Navigation Plan**](archive/MODULAR_NAVIGATION_PLAN.md) — Architecture of Topbar and Sidebar dual-navigation layout (Completed).
- [**i18n Scoping Document**](archive/I18N_SCOPING_PLAN.md) — Architectural evaluation and implementation of typesafe-i18n (Completed).
