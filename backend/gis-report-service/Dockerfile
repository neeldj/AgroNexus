# ---------- Build Stage ----------
FROM golang:1.25 AS builder

ENV CGO_ENABLED=1

WORKDIR /app

COPY backend/shared ./backend/shared
COPY backend/gis-report-service ./backend/gis-report-service
COPY frontend ./frontend

WORKDIR /app/backend/gis-report-service

RUN go mod download
RUN go build -o /app/gis-service ./cmd


# ---------- Runtime Stage ----------
FROM mcr.microsoft.com/playwright:v1.61.1-jammy

WORKDIR /app

COPY --from=builder /app/gis-service /app/gis-service
COPY --from=builder /app/backend/gis-report-service /app/backend/gis-report-service
COPY --from=builder /app/frontend /app/frontend

WORKDIR /app/frontend

RUN npm install

WORKDIR /app

EXPOSE 8083

CMD ["/app/gis-service"]