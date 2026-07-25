# AgriReg - Digital Farm Register

AgriReg is a lightweight, cloud-agnostic, self-hosted web application built to manage mandatory agricultural registers for Italian and European farms, compliant with **Regulation EC 1107/2009** and **Execution Regulation EU 2023/564**.

The application is written strictly using English database schemas and code structures, supporting localized user interfaces.

## Project Structure

* `/backend` - Go REST API server, handling legal validations and agricultural open data parsing.
* `/frontend` - Vue 3 + Vite Progressive Web App (PWA) configured with a warm "Grass & Sun" (Green & Gold) design system.
* `docker-compose.yml` - Multi-container setup containing PostgreSQL with the PostGIS spatial extension.

## Getting Started (Local Development)

### Prerequisites

* Docker & Docker Compose
* Go 1.20+ (for manual backend development)
* Node.js 18+ (for manual frontend development)

### Start Database Services

To start the database service (with PostGIS enabled):

```bash
docker compose up -d
```

The database will be accessible locally on port `5432` with the credentials configured in `docker-compose.yml`.

