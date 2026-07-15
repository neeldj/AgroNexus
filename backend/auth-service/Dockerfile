FROM golang:1.25-alpine AS builder

ENV CGO_ENABLED=1

WORKDIR /app

RUN apk add --no-cache gcc musl-dev linux-headers

COPY backend/shared ./backend/shared
COPY backend/auth-service ./backend/auth-service

WORKDIR /app/backend/auth-service
RUN go mod download
RUN go build -o /app/auth-service ./cmd

FROM alpine:3.20
WORKDIR /app
COPY --from=builder /app/auth-service /app/auth-service
COPY --from=builder /app/backend/auth-service /app/backend/auth-service
RUN apk add --no-cache ca-certificates
EXPOSE 8001
CMD ["/app/auth-service"]
