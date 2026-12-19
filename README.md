<div align="center">

<img src="assets/logo.png" alt="Farm2Bill Logo" width="96" height="96" />

# Farm2Bill

**Offline-First Billing, Inventory, Multi-Printer & GST Compliance Suite for Farmer Producer Companies (FPOs)**

[![Version](https://img.shields.io/badge/version-1.1.3-15803d?style=flat-square)](installer.iss)
[![Platform](https://img.shields.io/badge/platform-Windows%2010%20%7C%2011%20(x64)-0078D6?style=flat-square)](#-quick-start)
[![Built with Go](https://img.shields.io/badge/backend-Go-00ADD8?style=flat-square&logo=go&logoColor=white)](#-architecture)
[![Database](https://img.shields.io/badge/database-SQLite%20(WAL)-003B57?style=flat-square&logo=sqlite&logoColor=white)](#-data-storage-backups--recovery)
[![Offline First](https://img.shields.io/badge/mode-100%25%20Offline-2e7d32?style=flat-square)](#-key-features)

[User Manual (Markdown)](docs/USER_MANUAL.md) · [Interactive Manual (HTML)](docs/USER_MANUAL.html) · [GSTR-1 Guide](docs/GSTR1_TAX_FILING.txt) · [Mobile LAN Guide](docs/MOBILE_BILLING_GUIDE.txt) · [Shortcuts](docs/KEYBOARD_SHORTCUTS.txt)

</div>

---

## Overview

**Farm2Bill** is a standalone, single-executable point-of-sale and operations suite engineered specifically for **Farmer Producer Companies (FPOs)**, rural retail outlets, and agricultural value-added businesses.

It runs **100% offline on Windows** with an embedded SQLite database (zero CGO, zero external runtime dependencies), native Windows GDI printing, system tray background execution, and instant LAN access for mobile/tablet billing counters.

---

## Table of Contents

- [Key Features](#-key-features)
- [Screenshots](#-screenshots)
- [Architecture](#-architecture)
- [Quick Start](#-quick-start)
- [Mobile & LAN Staff Terminals](#-mobile--lan-staff-terminals)
- [Keyboard Shortcuts](#-keyboard-shortcuts)
- [Data Storage, Backups & Recovery](#-data-storage-backups--recovery)
- [Project Structure](#-project-structure)
- [Building from Source](#-building-from-source)
- [Documentation](#-documentation)
- [License](#-license)

---

## ✨ Key Features

| Area | Capabilities |
| :--- | :--- |
| **Multi-FPO Ready** | First-run onboarding wizard, zero hardcoded company data, customizable company name, brand name (English/Tamil), tagline, GSTIN, FSSAI, email, bill prefix, bank details, UPI ID, **primary/secondary logos**, and **authorised signatory signature**. |
| **POS Billing & MRP Savings** | Fast barcode/search billing, B2B/B2C customer handling with GSTIN & state selection, GST vs. Retail Cash Memo toggle, MRP / Discount % / Net Price tracking, and automatic **"You Saved ₹X.XX on MRP Today!"** summary on receipts and invoices. |
| **Multi-Printer Engine** | Native Windows GDI direct printing (silent, zero print dialogs) + browser/PDF export across **80mm thermal**, **58mm thermal**, **A4 corporate tax invoice** (single or 2-up Original + Duplicate), and **A5 delivery slip**. |
| **UPI QR & Bank Details** | Independent toggles to display Bank Account details (A4) and dynamic amount-encoded UPI Payment QR codes (A4 & 80mm). |
| **Strict GST & HSN Compliance** | Item-only HSN summary tables, automatic CGST/SGST vs. IGST split based on place of supply, and CA-ready **GSTR-1** reports (Table 4 B2B, Table 7 B2C Small, Table 12 HSN Summary). |
| **Operations & Inventory** | Stock catalog with CSV bulk import, batch production/crushing logs, raw-material procurement/purchases, overhead expenses, returns/cancellations, and customer ledger. |
| **Master vs. Staff Security** | **Master Mode** (`localhost:8080`) provides full admin controls. **Staff LAN Mode** (`http://<pc-ip>:8080`) restricts phones/tablets to POS billing unless unlocked with the owner's Master PIN. |
| **Offline Exports & Backups** | Multi-tab **Excel (.xlsx)** registers, **GSTR-1 Excel**, **Tally-friendly CSV**, vector **PDF** invoices, automated SQLite backups (every 30 mins, 6-hour retention), and in-app **`.db` / `.json` restore**. |
| **Native Windows Experience** | Single portable executable (`Farm2Bill.exe`), native **system tray icon**, optional auto-start at boot, frameless desktop app window, and interactive 8-step in-app walkthrough tutorial. |

---

## 📸 Screenshots

| Executive Dashboard | POS Billing Counter |
| :---: | :---: |
| ![Dashboard](docs/screenshots/01_dashboard.png) | ![POS Billing](docs/screenshots/02_pos_billing.png) |

| Active Cart & Checkout | GSTR-1 CA Reports |
| :---: | :---: |
| ![Active Cart](docs/screenshots/03_active_cart.png) | ![GSTR-1 Reports](docs/screenshots/09_reports_gstr1.png) |

| Company & Printer Settings | Mobile / LAN QR Access |
| :---: | :---: |
| ![Settings](docs/screenshots/10_settings.png) | ![Mobile Wi-Fi Modal](docs/screenshots/11_mobile_wifi_modal.png) |

> See all 12 annotated screenshots in the [**Complete User Manual**](docs/USER_MANUAL.md).

---

## 🏗 Architecture

```mermaid
flowchart LR
    A["Desktop App Window<br/>(Edge/Chrome App Mode)"] --> S["Farm2Bill.exe<br/>(Go HTTP Server + Tray)"]
    B["Staff Phones / Tablets<br/>(LAN Wi-Fi / PWA)"] --> S
    S --> DB["SQLite (WAL Mode)<br/>data/pos.db + Auto-Backups"]
    S --> GDI["Windows GDI Spooler<br/>(A4 / A5 / 80mm / 58mm)"]
    S --> WEB["Embedded Web Assets<br/>(HTML / CSS / JS / SheetJS)"]
```

- **Backend:** Pure Go standard library HTTP server (`farm2bill`), embedded static assets via `go:embed`, native Win32 GDI & system tray bindings.
- **Database:** Embedded SQLite with WAL journaling for crash resilience and safe concurrent reads.
- **Frontend:** Vanilla HTML/CSS/JS Progressive Web App (PWA) with offline Service Worker caching, bundled **SheetJS** (`.xlsx`), and bundled **QRCode** generator — zero CDN dependencies.

---

## 🚀 Quick Start

### Option 1: Windows Installer (Recommended)

Run the versioned setup wizard from `output/` (e.g., `Farm2Bill_Setup_v1.1.3.exe`). It installs Farm2Bill to Program Files, creates Desktop/Start Menu shortcuts, configures persistent storage in `C:\ProgramData\Farm2Bill\data\`, and optionally enables auto-start on boot.

### Option 2: Portable Executable

Double-click **`Farm2Bill.exe`**. It initializes SQLite automatically, starts the local server on port `8080`, adds a tray icon, and opens the frameless desktop app window.

### Option 3: Silent Background Launcher

Double-click **`start_silent.vbs`** to run Farm2Bill silently in the background with no console window.

### Command-Line Flags

```powershell
# Default: port 8080, opens native desktop window
.\Farm2Bill.exe

# Custom HTTP port
.\Farm2Bill.exe -port 5050

# Headless background service (no desktop window)
.\Farm2Bill.exe -headless

# Explicit SQLite database path
.\Farm2Bill.exe -db "C:\path\to\pos.db"
```

---

## 📱 Mobile & LAN Staff Terminals

1. Connect the phone or tablet to the **same Wi-Fi router** as the main Windows PC.
2. On the main PC, click **📱 Mobile / LAN Access** in the top bar.
3. Scan the displayed QR code or browse to `http://<main-pc-ip>:8080`.
4. *(Optional)* Tap **Add to Home Screen** in the mobile browser to install Farm2Bill as a full-screen app.

Staff terminals default to **restricted POS billing** and require the owner's Master PIN to unlock Inventory, Expenses, Reports, or Settings.

---

## ⌨️ Keyboard Shortcuts

| Shortcut | Action |
| :---: | :--- |
| `F2` | Focus Cart / New Transaction |
| `F3` | Focus Barcode Scanner / Product Search |
| `F4` | Toggle GST Tax Invoice vs. Cash Bill |
| `F10` | Save & Print (routes to default configured printer) |
| `Esc` | Clear Cart / Dismiss Modals |

---

## 💾 Data Storage, Backups & Recovery

- **Installer mode:** `C:\ProgramData\Farm2Bill\data\pos.db` (logos stored in `data\logos\`)
- **Portable mode:** `.\data\pos.db` relative to `Farm2Bill.exe`
- **Automated Backups:** Timestamped snapshots are created automatically every **30 minutes** in `%USERPROFILE%\Documents\Farm2Bill\backups\` (auto-created, customizable in Settings; also mirrored to `data\backups\`). Older backups past **6 hours** are deleted automatically while always keeping the latest snapshot.
- **Restore:** Navigate to **Settings → Backup & Restore** to restore from either a **`.db` SQLite backup** or a **`.json` export**.
- **Uninstall Safety:** Updating or reinstalling preserves your existing database and uploaded logos.

---

## 📂 Project Structure

```text
farm2bill/
├── main.go                 # Entrypoint, CLI flags, HTTP server & native window launcher
├── tray_windows.go         # Native Windows system tray icon & menu
├── db/                     # SQLite schema, migrations, models & backup/restore engine
├── handlers/               # REST API endpoints (bills, products, reports, print queue, auth)
├── printer/                # Windows GDI vector print engine (A4/80mm) & ESC/POS support
├── web/                    # Embedded PWA frontend (HTML pages, CSS, JS, Service Worker)
├── assets/                 # Vector app icons & branding assets
├── docs/                   # User manual (MD/HTML/TXT), guides & annotated screenshots
├── build.bat               # Builds Farm2Bill.exe + Inno Setup installer (keeps all versions)
├── installer.iss           # Inno Setup Windows installer definition
└── output/                 # Versioned Farm2Bill_Setup_v*.exe release artifacts
```

---

## 🛠 Building from Source

**Prerequisites:** Go 1.22+ (Windows x64) and [Inno Setup 6/7](https://jrsoftware.org/isinfo.php) (only required to package the `.exe` installer).

```powershell
# Download / verify Go modules
go mod tidy

# Run static checks and unit tests
go vet ./...
go test ./...

# Build standalone portable executable
go build -ldflags "-s -w" -o Farm2Bill.exe .

# Build both Farm2Bill.exe and versioned Windows installer in output\
.\build.bat
```

> **Release Policy:** Every release increments the version in `installer.iss`, `web/static/sw.js` (when static assets change), and CSS `?v=` query strings in `web/static/index.html` (when CSS changes). Previous installers in `output\` are always retained.

---

## 📖 Documentation

- 📘 [**Complete User Manual (Markdown)**](docs/USER_MANUAL.md) — Full walkthrough with 12 annotated screenshots
- 🌐 [**Interactive / Printable Manual (HTML)**](docs/USER_MANUAL.html) — Open directly in Edge/Chrome
- 🧾 [**GSTR-1 Tax Filing Guide**](docs/GSTR1_TAX_FILING.txt)
- 📱 [**Mobile Billing Guide**](docs/MOBILE_BILLING_GUIDE.txt)
- ⌨️ [**Keyboard Shortcuts Reference**](docs/KEYBOARD_SHORTCUTS.txt)

---

## 📄 License

Distributed under the terms specified in [LICENSE.txt](LICENSE.txt).

<div align="center">
  <sub>Built for Farmer Producer Companies · 100% Offline · Fast · Reliable</sub>
</div>
