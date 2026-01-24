# Phishing Simulation Platform

A lightweight phishing simulation and security awareness training platform written in Go.  
Designed for **security awareness training, user behavior telemetry, and management-level security reporting**.

**The system does NOT store or process any real user credentials.**

> ⚠️ This project is intended for security awareness training and defensive simulations only.  
> It must NOT be used for real phishing attacks or credential harvesting.

---

## ✨ Features

### 🪝 Phishing Simulation (Security Awareness Use)
- Simulated phishing pages for security awareness training (`/ph/s/{id}`)
- Supports multiple scenarios with **fixed and stable scenario IDs**
- All pages are intended for **internal training simulations**
- The system does not validate or store any usernames or passwords

---

### 📊 Telemetry & Metrics
- Event types:
  - `visit`: Accessing a phishing simulation page
  - `submit`: Submitting a form (content not stored)
  - `education_view`: Viewing the security education page
- Privacy-friendly design:
  - IP addresses are used only to generate **non-reversible hashes**
  - Raw IP addresses are never stored
- Supports unique user metrics (device-level: IP hash + User-Agent)
- All telemetry data is used **only for analytics and training effectiveness evaluation**

---

### 🧠 Behavioral Detection & Risk Scoring
- Rule-based behavioral analysis and risk assessment
- Risk scores calculated per scenario (0–100)
- Aggregated risk levels: **LOW / MEDIUM / HIGH / CRITICAL**
- Risk scores are used **only to evaluate training effectiveness**
- Not used for individual performance evaluation, accountability, or punishment

---

### 🧾 Admin & Management Reports
- Management-style **Executive Summary**
- Key performance indicators (KPIs):
  - Total visits / submits / education views
  - Unique user counts
  - Submit rate / education conversion rate
- Time range filtering supported (1h / 24h / 7d / all)
- CSV export supported for offline analysis
- Scenario-level breakdown and explainable detection findings
- All reports are **aggregated statistics**
- No personally identifiable information (PII) is displayed or exported

---

### 🧪 Synthetic Traffic Generator
- Synthetic traffic scripts for testing and demonstrations
- Configurable visit / submit / education ratios
- Simulates unique users via User-Agent
- Intended only for testing, demonstration, and validation of this project
- All requests target local or controlled environments only

---

## 🏗️ Project Structure Overview

## 🏗️ Project Structure Overview

```text
.
├── cmd/
│   └── server/
│       └── main.go
├── data/
│   ├── phishing.db
│   ├── phishing.db-shm
│   └── phishing.db-wal
├── go.mod
├── go.sum
├── internal/
│   ├── detection/
│   │   └── engine.go
│   ├── http/
│   │   ├── handlers/
│   │   │   ├── admin.go
│   │   │   ├── phishing.go
│   │   │   ├── reports.go
│   │   │   ├── reports_csv.go
│   │   │   ├── scenarios.go
│   │   │   ├── store.go
│   │   │   └── training.go
│   │   └── router.go
│   └── telemetry/
│       ├── events.go
│       ├── scenarios.go
│       ├── store.go
│       ├── store_mem.go
│       └── store_sqlite.go
├── scripts/
│   └── generate_traffic.go
└── web/
    └── templates/
        ├── admin/
        │   ├── home.html
        │   ├── reports.html
        │   └── scenarios.html
        ├── phishing/
        │   ├── form.html
        │   └── login.html
        └── training/
            └── awareness.html



Server starts at:http://localhost:8080
This simulates:

Unique users

Visits, submits, and education views

Realistic timing and ratios

🧑‍💼 Admin Interface
Page	URL
Admin home	/admin
Scenario management	/admin/scenarios
Reports dashboard	/admin/reports
CSV export	/admin/reports.csv

Admin pages are protected with Basic Auth in development mode.

🛡️ Security & Privacy Design

No real credentials are stored or processed
Raw IPs are not stored; only non-reversible hashes are used
All telemetry data is anonymous and aggregated
Clear separation between simulation pages and security education content
The project aims to improve security awareness, not to enable attacks

📌 Intended Use

This project is suitable for:
Internal security awareness training
Phishing simulation effectiveness evaluation
Blue team behavioral analysis and telemetry experiments
Teaching, demonstrations, and prototyping
Not intended for:
Real phishing attacks
Credential harvesting
Unauthorized user monitoring
