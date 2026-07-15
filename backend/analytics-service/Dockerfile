FROM golang:1.25-alpine AS builder

ENV CGO_ENABLED=1

WORKDIR /app

RUN apk add --no-cache gcc musl-dev linux-headers

COPY backend/shared ./backend/shared
COPY backend/analytics-service ./backend/analytics-service

WORKDIR /app/backend/analytics-service
RUN go mod download
RUN go build -o /app/analytics-service ./cmd

FROM alpine:3.20
WORKDIR /app
COPY --from=builder /app/analytics-service /app/analytics-service
COPY --from=builder /app/backend/analytics-service /app/backend/analytics-service
RUN apk add --no-cache ca-certificates
EXPOSE 8082
CMD ["/app/analytics-service"]
