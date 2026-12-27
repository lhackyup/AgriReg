# AgriReg - Digital Farm Register

🇬🇧 **English** | 🇮🇹 [Versione Italiana](README.it.md)

[![License: Elastic 2.0](https://img.shields.io/badge/License-Elastic%202.0-005571.svg)](LICENSE)
[![Docker](https://img.shields.io/badge/Docker-GHCR-2496ED?logo=docker&logoColor=white)](https://github.com/lhackyup/AgriReg/pkgs/container/agrireg)
[![Go](https://img.shields.io/badge/Backend-Go-00ADD8?logo=go&logoColor=white)](backend/)
[![Vue 3](https://img.shields.io/badge/Frontend-Vue%203%20PWA-4FC08D?logo=vue.js&logoColor=white)](frontend/)
[![Buy Me a Coffee](https://img.shields.io/badge/Support-Buy%20Me%20a%20Coffee-FFDD00?logo=buymeacoffee&logoColor=black)](https://buymeacoffee.com/lhackyup)

AgriReg is a lightweight, cloud-agnostic, self-hosted web application built for both **professional farms** (compliant with **Regulation EC 1107/2009**, **Execution Regulation EU 2023/564**, SIAN, FIR, and ZVN Nitrates Directive) and **hobbyists / private growers** (olive groves, vineyards, orchards, and family gardens).

The application is written using English database schemas and code structures, with localized user interfaces (Italian & English).

## Two Profiles: Professional Farm & Hobbyist

When creating or editing a farm profile, you can choose between:

* **Professional Farm (`professional`):** Full regulatory suite including VAT/SIAN dossier import & GSAA XML export, FIR special waste register, sprayer calibration tracking, employee medical/safety course alerts, and mandatory invoice numbers on purchases.
* **Hobbyist / Private Use (`hobbyist`):** Simplified interface that hides corporate compliance menus (*SIAN*, *FIR*, *Sprayers*, *EPPO*), makes VAT and invoice numbers optional, and supports non-professional **PFnPE / PFnPO** operators (with clear D.Lgs. 150/2012 reminders that professional plant protection products still require a valid license).

## Screenshots

| Dashboard | Harvests & Yields (Hobbyist) |
| :---: | :---: |
| ![Dashboard](docs/screenshots/dashboard.png) | ![Harvests & Yields](docs/screenshots/harvests.png) |

| Agronomic Diary | Unified Deadlines |
| :---: | :---: |
| ![Agronomic Diary](docs/screenshots/agronomic-diary.png) | ![Unified Deadlines](docs/screenshots/deadlines.png) |

## Key Features

* **Field Logbook (*Quaderno di Campagna*):**
  * **Treatment Log:** Pesticide applications with automatic safety interval (*tempo di carenza*) calculation, dosage checks, and PDF/JSON register export.
  * **Inventory & Stock:** Purchase tracking, expiration alerts, and barcode association.
  * **Agronomic Diary:** Fertilizations (organic/mineral with `% N` calculation), tillage (with optional automatic tractor working-hours increment), pruning, irrigation, sowing, and field observations.
* **Harvests & Yields (*Raccolte e Rese*):** Track raw harvests and transformed products (e.g., olives → olive oil, grapes → wine) with automatic yield `%`, year-over-year comparison, and pre-harvest interval warnings.
* **Unified Deadlines (*Scadenzario*):** Traffic-light overview of upcoming/expired deadlines for machinery (insurance, periodic inspection, service hours, calibration), operators (pesticide license, medical, safety), and plot leases.
* **Compliance (*Adempimenti*):**
  * **Special Waste Register (FIR)** with EWC/CER codes.
  * **Fertilization & Nitrogen Balance (ZVN):** Aggregates agronomic diary fertilizations per plot and checks organic nitrogen against the `170 kg N/ha/year` Nitrate Vulnerable Zone limit.
  * **SIAN Dossier:** PDF import and GSAA XML export.
* **Simplified Finances (*Bilancio*):** Track expenses, income, and self-consumption value; automatically includes machinery maintenance costs and estimates unit production cost against recorded harvests.
* **Master Data & Machinery Maintenance (*Anagrafiche*):** Plots (PostGIS geometry), Operators, Sprayers, Tractors, and Machinery Maintenance log (services, repairs, inspections, insurance, costs).
* **System (*Sistema*):**
  * **Reference Databases (*Banche Dati*):** Global Ministry pesticide catalog and EPPO codes (read-only for owners, admin-managed deletion with global usage checks).
  * **Settings (*Impostazioni*):** Farm profile, User & RBAC management, Email/SMTP & notification preferences, and Open Data importers (Pesticides CSV, EPPO XML, Barcode CSV).

## Project Structure

* `/backend` - Go REST API server, handling legal validations, PostgreSQL/PostGIS persistence, S3/MinIO storage, and open data parsing.
* `/frontend` - Vue 3 + Vite Progressive Web App (PWA) configured with a warm "Grass & Sun" (Green & Gold) design system.
* `docker-compose.yml` - Multi-container setup running the Go+Vue app, PostgreSQL with PostGIS, and MinIO.

## Getting Started (Local Development)

### Prerequisites

* Docker & Docker Compose
* Go 1.20+ (for manual backend development)
* Node.js 18+ (for manual frontend development)

### Start Services with Docker

```bash
docker compose up -d
```

* Web application: `http://localhost:8082`
* PostgreSQL (PostGIS): `localhost:5435`
* MinIO Console: `http://localhost:9001`

On first startup, AgriReg seeds two read-only demo farms accessible with the `demo` account:
* **Azienda Agricola Demo - Le Colline** (Professional Farm)
* **Hobbista Demo** (Hobbyist Farm)

## Deploy to Render

You can deploy AgriReg on Render using one of two Blueprints:

* **External PostgreSQL (Neon / Supabase — recommended for permanent free DB):**
  [![Deploy to Render](https://render.com/images/deploy-to-render-button.svg)](https://render.com/deploy?repo=https://github.com/lhackyup/AgriReg)
* **1-Click with Render-managed PostgreSQL (`render-with-db` branch — free Render DB expires after 30 days):**
  [![Deploy to Render with DB](https://render.com/images/deploy-to-render-button.svg)](https://render.com/deploy?repo=https://github.com/lhackyup/AgriReg/tree/render-with-db)

## Support

If AgriReg is useful for your farm or hobby, you can support the project here:
[Buy Me a Coffee](https://buymeacoffee.com/lhackyup)

## License

This project is licensed under the **Elastic License 2.0 (ELv2)** — see the [LICENSE](LICENSE) file for details.

In short:
* You may use, copy, modify, and self-host AgriReg for internal farm or personal use.
* You may **not** provide AgriReg to third parties as a hosted or managed service (SaaS), nor remove/bypass licensing or copyright notices.
