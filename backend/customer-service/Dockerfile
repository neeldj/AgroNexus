FROM golang:1.25-alpine AS builder

ENV CGO_ENABLED=1

WORKDIR /app

RUN apk add --no-cache gcc musl-dev linux-headers

COPY backend/shared ./backend/shared
COPY backend/customer-service ./backend/customer-service

WORKDIR /app/backend/customer-service
RUN go mod download
RUN go build -o /app/customer-service ./cmd

FROM alpine:3.20
WORKDIR /app
COPY --from=builder /app/customer-service /app/customer-service
COPY --from=builder /app/backend/customer-service /app/backend/customer-service
RUN apk add --no-cache ca-certificates
EXPOSE 8004
CMD ["/app/customer-service"]
