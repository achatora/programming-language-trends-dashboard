# Programming Language Trends Dashboard

A web-based dashboard for analyzing programming language popularity, usage, rankings, comparison trends, and employer demand using real public datasets.

## Overview

This project combines a React frontend, a Go backend, and PostgreSQL to present thesis-aligned analytics from multiple public sources, including Stack Overflow, TIOBE, GitHub, RedMonk, and technology job-posting data.

The dashboard includes:

- `Dashboard`: summary cards and source-switchable popularity views
- `Trends`: time-series language trend exploration
- `Rankings`: cross-source ranking snapshots
- `Comparison`: side-by-side language comparison
- `Job Demand`: hiring-demand and salary-oriented language views
- `About the Data`: dataset coverage and import notes

## Tech Stack

- `Frontend`: React, TypeScript, Vite, Tailwind CSS
- `Backend`: Go
- `Database`: PostgreSQL
- `Orchestration`: Docker Compose

## Real Data Sources

The project is built around real public-source datasets rather than mock CSVs.

- `Stack Overflow Developer Survey` (`2015-2024`)
- `TIOBE Index` historical language popularity and ranking support
- `GitHub Octoverse` and `GitHub Innovation Graph`
- `RedMonk Programming Language Rankings`
- `LinkedIn job postings` public dataset mirror used for demand extraction

Detailed source selection, cleaning, coverage, and limitations are documented in [docs/dataset-status.md](/home/siralfredthegreat/Documents/Go-Pracs/programming-language-trends/docs/dataset-status.md).

## Project Structure

```text
backend/   Go API, importer, migrations, analytics services
frontend/  React app and UI tests
data/      Normalized CSVs and cached raw source files
docs/      Dataset documentation
infra/     Docker Compose setup
scripts/   Dataset preparation utilities
```

## Getting Started


### 1. Start the stack

```bash
docker compose -f infra/docker-compose.yml up -d --build
```

### 2. Open the app

- Frontend: `http://localhost:5173/#/dashboard`
- Backend API: `http://localhost:8080/api/health`

## Data Preparation and Import

Normalize the real-source datasets:

```bash
python3 scripts/prepare_real_datasets.py
```

Import them into PostgreSQL from the backend directory:

```bash
cd backend
go run -buildvcs=false ./cmd/importer -data-dir ../data
```

The normalized CSV outputs are:

- `data/popularity.csv`
- `data/developer_usage.csv`
- `data/rankings.csv`
- `data/job_demand.csv`
- `data/languages.csv`

## Development

Frontend:

```bash
cd frontend
npm test
npm run build
```

Backend:

```bash
cd backend
go test ./...
```

## Notes

- The frontend uses hash routing, so direct app routes are opened as `/#/dashboard`, `/#/trends`, `/#/compare`, and so on.
- Real secret files such as `.env` and `infra/.env` should remain untracked.
- The job-demand dataset is the closest public fit to the thesis requirement, but its retained filtered rows currently land in `2024` after the project's language-demand cleaning step.
