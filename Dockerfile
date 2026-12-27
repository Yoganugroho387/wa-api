# WA API - HTTP API WhatsApp berbasis whatsmeow.
# Dibuat oleh Yoganugroho387 - https://github.com/Yoganugroho387/wa-api
#
# Multi-stage build: kompilasi Go di stage builder, hasilnya binary statis
# dijalankan di image alpine kecil bersama sertifikat CA & zona waktu.

FROM golang:1.26-alpine AS builder

WORKDIR /src

# Cache dependency lebih dulu.
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/wa-api .

FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app
COPY --from=builder /out/wa-api /app/wa-api

# Data sesi WhatsApp & database SQLite (mount volume agar tidak hilang).
RUN mkdir -p /app/data
VOLUME ["/app/data"]

ENV PORT=8080
ENV DB_PATH=/app/data/wa.db
EXPOSE 8080

ENTRYPOINT ["/app/wa-api"]
