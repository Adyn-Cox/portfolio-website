# aacox01 — Personal Portfolio Site

## What We're Building

A personal website with 5 pages, fantasy football stats powered by the Sleeper API, and a Python ML microservice for analysis. User codes everything — Claude advises only.

## Tech Stack

- **Go + Chi** — HTTP server, routing, HTML rendering
- **HTMX** — dynamic UI, no JS framework
- **SQLite** — local storage for all fantasy data
- **Python FastAPI** — ML microservice (Go calls it internally)
- **Sleeper API** — free, no auth, fantasy data from 2017+

## Architecture

```
Browser (HTMX)
    ↓
Go Server (Chi router)
    ↓ reads/writes
SQLite DB
    ↓ calls internally
Python FastAPI (ML)
    ↓ returns JSON
Go formats → HTML partial → HTMX swaps in
```

## Pages

| Route | Page | Description |
|---|---|---|
| `/` | Home | Landing, name, nav |
| `/resume` | Resume | Work history, skills, education |
| `/about` | About Me | Personal story, interests |
| `/projects` | Projects | Projects including this site |
| `/fantasy` | Fantasy | Stats dashboard, ML analysis |
| `/fantasy/players/{playerID}` | Player Modal | HTMX partial, not a full page |

## Fantasy Features

- All-time W/L record per season
- Best lineups ever
- Players owned + stats while on your team
- Draft history
- Head-to-head rivalry records
- Player modals — click row → HTMX fetches partial → modal with stats + ML projection

## ML Analysis (Python microservice)

| Algorithm | Purpose |
|---|---|
| Linear Regression | Predict weekly fantasy points |
| Logistic Regression | Win probability per matchup |
| K-Means Clustering | Auto-tier players |
| Random Forest | Start/sit recommendations |
| Time Series (ARIMA) | Scoring trends over a season |

## Folder Structure

```
portfolio-website/
├── main.go
├── go.mod
├── CLAUDE.md
├── handlers/
│   ├── home.go
│   ├── resume.go
│   ├── about.go
│   ├── projects.go
│   └── fantasy.go
├── templates/
│   ├── layout.html
│   ├── home.html
│   ├── resume.html
│   ├── about.html
│   ├── projects.html
│   ├── fantasy.html
│   └── partials/
│       └── fantasy_stats.html
├── static/
│   ├── css/
│   │   └── style.css
│   └── js/
├── db/
│   ├── schema.sql
│   └── db.go
├── sleeper/
│   └── client.go
├── ml/
│   └── client.go
└── python/
    ├── main.py
    ├── models/
    │   └── fantasy.py
    └── requirements.txt
```

## Current State

- `.gitignore` done
- Folder structure created
- `main.go` written with Chi router
- `handlers/home.go` — fixing 3 bugs (package name, import syntax, ResponseWriter typo)
- Module name: `portfolio` (run `go mod edit -module portfolio` if not done)

## Next Steps

1. Fix `home.go` bugs and get `go run main.go` running
2. Create `templates/layout.html` with nav
3. Stub out remaining handlers (resume, about, projects, fantasy)
4. Build SQLite schema
5. Wire Sleeper API sync
6. Build fantasy pages + modals
7. Python ML microservice last
