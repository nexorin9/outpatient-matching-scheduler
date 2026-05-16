# Outpatient-Matching-Scheduler (Outpatient Slot Stable Matching Fairness Allocator)

A clinic slot allocation tool based on the Deferred Acceptance stable matching algorithm, minimizing "waiting time variance" rather than using a "first-come-first-served" approach. Outputs a fairness index dashboard and CLI query tool to assist outpatient department decision-making.

## Project Overview

This project addresses the uneven waiting time problem caused by traditional "first-come-first-served" registration. Through stable matching algorithm, patients with longer waiting times get priority selection, achieving fair allocation.

### Core Features

- **Stable Matching Algorithm**: Based on Deferred Acceptance algorithm to ensure stable allocation results
- **Fairness Metrics**: Waiting time variance, maximum waiting time, allocation rate and other indicators
- **CLI Tool**: Supports import, allocation, query, statistics and other functions
- **Web Dashboard**: Real-time display of allocation progress and fairness index

## Tech Stack

- **Golang**: Core algorithm implementation
- **Node.js/TypeScript**: Web API and frontend
- **SQLite**: Data storage

## Quick Start

### Prerequisites

- Go 1.21+
- Node.js 18+
- SQLite3

### Installation

```bash
# Clone the project
git clone <repository-url>
cd outpatient-matching-scheduler

# Golang CLI tool
cd matcher
go build -o matcher main.go

# Node.js Web service
cd web
npm install
```

### Usage

```bash
# Execute allocation
./matcher assign --date 2026-05-20

# Query allocation results
./matcher query --patient-id 12345

# View fairness index
./matcher stats --date 2026-05-20

# Import data
./matcher import --type patients --file data/patients.csv

# View slots
./matcher slots --date 2026-05-20 --department 内科
```

### Web Service

```bash
cd web
npm run dev
```

Visit http://localhost:3000 to view the dashboard.

## Project Structure

```
outpatient-matching-scheduler/
├── matcher/                 # Golang CLI tool
│   ├── algorithm/          # Stable matching algorithm
│   ├── cmd/                 # CLI commands
│   ├── db/                  # Database
│   ├── data/                # Data import/export
│   └── models/              # Data models
├── web/                    # Node.js Web service
│   ├── src/
│   │   ├── server/         # Express API
│   │   ├── client/         # React frontend
│   │   └── shared/         # Shared types
│   └── package.json
└── data/                   # Sample data
```

## Algorithm Description

### Deferred Acceptance Algorithm

1. Patients are sorted by priority (longer waiting time = higher priority)
2. Each round, each patient applies to their first choice available department
3. Departments accept applications within capacity; rejected patients enter next round
4. Repeat until all patients are allocated or no slots remain

### Fairness Metrics

- **Waiting Time Variance**: Measures allocation uniformity
- **Maximum Waiting Time**: Ensures no one waits too long
- **Allocation Rate**: Successful allocation ratio

## Data Format

### Patient Data (patients.csv)

```csv
patient_id,name,phone,department_id,preferred_slots,registration_time
P001,张三,13800138000,DEP01,"08:00,09:00",2026-05-20 08:30:00
```

### Department Data (departments.csv)

```csv
department_id,name,capacity_per_hour,open_hours
DEP01,内科,10,"08:00-12:00,14:00-17:00"
```

### Slot Data (slots.csv)

```csv
slot_id,department_id,doctor_id,date,time,remaining_capacity
SL001,DEP01,DOC01,2026-05-20,08:00,10
```

## Architecture Diagram

```mermaid
graph TB
    subgraph Data Layer
        SQLite[("SQLite Database")]
    end

    subgraph Golang Core
        CLI[("CLI Tool<br/>matcher")]
        Algo[("Algorithm<br/>Stable Matching")]
        FM[("Fairness Metrics")]
    end

    subgraph Node.js Web
        API[("Express API<br/>:3000")]
        WS[("WebSocket")]
        Routes[("REST Routes")]
    end

    subgraph Frontend
        REACT[("React Dashboard<br/>:3000")]
    end

    CLI --> SQLite
    Algo --> FM
    API --> CLI
    API --> SQLite
    WS --> REACT
    Routes --> SQLite
    REACT --> API
    REACT --> WS

    style CLI fill:#f96,stroke:#333
    style Algo fill:#96f,stroke:#333
    style API fill:#9f9,stroke:#333
    style REACT fill:#f9f,stroke:#333
```

## Data Flow

```
Patient registration data → CSV import → SQLite storage
                              ↓
CLI (matcher assign) ← API call ← Frontend trigger
                              ↓
Stable matching algorithm execution → Allocation results written to SQLite
                              ↓
WebSocket push progress → Frontend real-time display
```

## Demo Story

Scenario: Wednesday afternoon, Outpatient Department Director Li notices the internal medicine waiting area is crowded and noisy, with rising complaint rates.
Using this tool:
1. Import today's registration data (50 patients)
2. Execute stable matching allocation
3. View fairness index: waiting time variance dropped from 45 to 12
4. Confirm balanced allocation across departments

## FAQ

**Q: How does the stable matching algorithm ensure fairness?**

A: The algorithm uses "waiting time" as the priority weight. Patients with longer waiting times get priority in selecting departments. Compared to "first-come-first-served," this allows more even distribution of waiting times.

**Q: How to handle insufficient department capacity?**

A: When a department's capacity is full, lower priority patients are rejected and enter the next round to reapply to their second choice. Patients who cannot be allocated to any department enter the pending allocation queue.

**Q: What data import formats are supported?**

A: CSV format is supported for patient, department, and slot data import. CSV files must include header rows, and field names must match the sample files.

**Q: How to view historical fairness index?**

A: Use `curl http://localhost:3000/api/fairness/history?days=30` or view the trend chart on the fairness index page of the Web dashboard.

**Q: How to start in Docker environment?**

```bash
docker-compose up -d
# Visit http://localhost:3000
```

**Q: How to adjust department capacity configuration?**

A: Edit the `capacity_per_hour` field in `departments.csv`, or modify the default capacity configuration in `config.yaml`.

## License

MIT

---

## Support the Author

If you find this project helpful, feel free to buy me a coffee! ☕

![Buy Me a Coffee](buymeacoffee.png)

**Buy me a coffee (crypto)**

| Chain | Address |
|-------|---------|
| BTC | `bc1qc0f5tv577z7yt59tw8sqaq3tey98xehy32frzd` |
| ETH / USDT | `0x3b7b6c47491e4778157f0756102f134d05070704` |
| SOL | `6Xuk373zc6x6XWcAAuqvbWW92zabJdCmN3CSwpsVM6sd` |
