# AgriReg - Registro Agricolo Digitale

🇬🇧 [English version](README.md) | 🇮🇹 **Italiano**

[![License: Elastic 2.0](https://img.shields.io/badge/License-Elastic%202.0-005571.svg)](LICENSE)
[![Docker](https://img.shields.io/badge/Docker-GHCR-2496ED?logo=docker&logoColor=white)](https://github.com/lhackyup/AgriReg/pkgs/container/agrireg)
[![Go](https://img.shields.io/badge/Backend-Go-00ADD8?logo=go&logoColor=white)](backend/)
[![Vue 3](https://img.shields.io/badge/Frontend-Vue%203%20PWA-4FC08D?logo=vue.js&logoColor=white)](frontend/)
[![Buy Me a Coffee](https://img.shields.io/badge/Support-Buy%20Me%20a%20Coffee-FFDD00?logo=buymeacoffee&logoColor=black)](https://buymeacoffee.com/lhackyup)

**AgriReg** è un'applicazione web leggera, self-hosted e cloud-agnostic pensata sia per **aziende agricole professionali** (conforme a **Reg. CE 1107/2009**, **Reg. UE 2023/564**, SIAN, FIR rifiuti e Direttiva Nitrati ZVN) sia per **hobbisti e coltivatori privati** (uliveti, vigneti, frutteti e orti familiari).

## Due Profili: Azienda Professionale & Hobbista

In fase di creazione o modifica del profilo aziendale puoi scegliere tra:

* **Azienda Professionale (`professional`):** suite normativa completa con P.IVA, importazione Fascicolo Aziendale SIAN (PDF) ed esportazione XML GSAA, Registro Rifiuti Speciali (FIR), taratura atomizzatori, scadenze visite mediche/corsi sicurezza e numero fattura obbligatorio sugli acquisti.
* **Hobbista / Uso Privato (`hobbyist`):** interfaccia semplificata che nasconde le voci puramente aziendali (*Adempimenti SIAN/FIR*, *Atomizzatori*, *Codici EPPO*), rende opzionali P.IVA e numero fattura/scontrino, e supporta operatori senza patentino per soli prodotti **PFnPE / PFnPO** (con avviso normativo chiaro che i prodotti professionali richiedono comunque il patentino ai sensi del D.Lgs. 150/2012).

## Screenshot

| Cruscotto (Dashboard) | Raccolte e Rese (Hobbista) |
| :---: | :---: |
| ![Cruscotto](docs/screenshots/dashboard.png) | ![Raccolte e Rese](docs/screenshots/harvests.png) |

| Diario Agronomico | Scadenzario Unificato |
| :---: | :---: |
| ![Diario Agronomico](docs/screenshots/agronomic-diary.png) | ![Scadenzario Unificato](docs/screenshots/deadlines.png) |

## Funzionalità Principali

* **Quaderno di Campagna:**
  * **Registro Trattamenti:** registrazione interventi fitosanitari con calcolo automatico del **tempo di carenza**, controllo dosaggi ed esportazione PDF/JSON.
  * **Inventario e Scorte:** carico/scarico prodotti, avvisi di scadenza e associazione codici a barre.
  * **Diario Agronomico:** concimazioni (organico/minerale con calcolo `% N`), lavorazioni (con incremento opzionale automatico delle ore lavorate sul trattore), potature, irrigazioni, semine e osservazioni di campo.
* **Raccolte e Rese:** traccia raccolte grezze e trasformazioni (es. olive → olio EVO, uva → vino) con calcolo automatico della **resa %**, confronto anno su anno e controllo del tempo di carenza.
* **Scadenzario Unificato:** vista a semaforo per scadenze di mezzi (assicurazione, revisione, tagliandi a ore, taratura), operatori (patentini, visite mediche, sicurezza) e contratti terreni.
* **Adempimenti:**
  * **Registro Rifiuti Speciali (FIR)** con codici CER.
  * **Registro Concimazioni & Bilancio Azoto (ZVN):** aggrega le concimazioni dal Diario Agronomico e verifica gli apporti organici rispetto al limite di `170 kg N/ha/anno` nelle Zone Vulnerabili ai Nitrati.
  * **Fascicolo SIAN:** importazione PDF e tracciati XML GSAA.
* **Bilancio Semplificato:** entrate, uscite, valore di autoconsumo, inclusione automatica dei costi di manutenzione mezzi e stima del costo unitario di produzione rispetto alle raccolte.
* **Anagrafiche & Manutenzione Mezzi:** Appezzamenti (con geometrie PostGIS), Operatori, Atomizzatori, Trattori e Registro Manutenzioni (tagliandi, riparazioni, revisioni, costi).
* **Sistema:**
  * **Banche Dati:** Catalogo Fitosanitari ministeriale e Codici EPPO condivisi (sola lettura per `owner`, eliminazione riservata ad `admin` con controllo globale di utilizzo).
  * **Impostazioni:** Profilo Azienda, Gestione Utenti/RBAC, Notifiche/SMTP e Importatori Open Data.

## Struttura del Progetto

* `/backend` - API REST in Go, validazioni normative, persistenza PostgreSQL/PostGIS, storage S3/MinIO e parser Open Data.
* `/frontend` - Progressive Web App (PWA) in Vue 3 + Vite con design system "Grass & Sun".
* `docker-compose.yml` - Stack multi-container pronto con app Go+Vue, PostgreSQL/PostGIS e MinIO.

## Avvio Rapido in Locale (Docker)

```bash
docker compose up -d
```

* Applicazione Web: `http://localhost:8082`
* PostgreSQL (PostGIS): `localhost:5435`
* Console MinIO: `http://localhost:9001`

Al primo avvio vengono create automaticamente due aziende dimostrative accessibili in sola lettura con l'utenza `demo`:
* **Azienda Agricola Demo - Le Colline** (Azienda Professionale)
* **Hobbista Demo** (Profilo Hobbista)

## Deploy su Render

Puoi deployare AgriReg su Render scegliendo uno dei due Blueprint:

* **PostgreSQL esterno (Neon / Supabase — consigliato per piano gratuito senza scadenza):**
  [![Deploy to Render](https://render.com/images/deploy-to-render-button.svg)](https://render.com/deploy?repo=https://github.com/lhackyup/AgriReg)
* **1-Click con PostgreSQL gestito da Render (branch `render-with-db` — il DB gratuito di Render scade dopo 30 giorni):**
  [![Deploy to Render with DB](https://render.com/images/deploy-to-render-button.svg)](https://render.com/deploy?repo=https://github.com/lhackyup/AgriReg/tree/render-with-db)

## Supporto

Se AgriReg ti è utile per la tua azienda agricola o il tuo hobby, puoi sostenere il progetto qui:
[Buy Me a Coffee](https://buymeacoffee.com/lhackyup)

## Licenza

Questo progetto è distribuito sotto licenza **Elastic License 2.0 (ELv2)** — vedi [LICENSE](LICENSE) per i dettagli.

In sintesi:
* Puoi usare, copiare, modificare e fare self-hosting di AgriReg per uso aziendale interno o privato.
* **Non** puoi offrire AgriReg a terzi come servizio ospitato o gestito (SaaS), né rimuovere/aggirare gli avvisi di licenza e copyright.
