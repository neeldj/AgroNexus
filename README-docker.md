# Docker setup for AgroNexus

This project can be run as a set of containerized services with Docker Compose.

## Prerequisites

- Docker Desktop or Docker Engine with Compose support

## Start everything

```bash
docker compose up --build
```

## Access the app

- Frontend: http://localhost/
- Auth service: http://localhost/api/auth/
- Customer service: http://localhost/api/customer/
- Analytics service: http://localhost/api/analytics/
- GIS service: http://localhost/api/gis/

## Stop everything

```bash
docker compose down
```
