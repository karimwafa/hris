# Multi-stage Dockerfile for Factory Attendance & Payroll Backend (Golang)
FROM golang:1.22-alpine AS builder

WORKDIR /app
RUN apk add --no-cache git ca-certificates tzdata

COPY go.mod go.sum* ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/api ./cmd/api \
 && CGO_ENABLED=0 GOOS=linux go build -o /out/seed-admin ./cmd/seed-admin

FROM alpine:3.20
WORKDIR /app
RUN apk add --no-cache ca-certificates tzdata && mkdir -p /app/uploads

COPY --from=builder /out/api /app/api
COPY --from=builder /out/seed-admin /app/seed-admin
COPY --from=builder /app/migrations /app/migrations

ENV TZ=Asia/Jakarta
EXPOSE 8080

ENTRYPOINT ["/app/api"]
