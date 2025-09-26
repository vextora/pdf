# Stage 1: Build Go binary
FROM golang:1.24-alpine AS builder

WORKDIR /app

# Copy go.mod & go.sum lalu download dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy semua source
COPY . .

# Build binary
RUN go build -o invoice-app main.go

# Stage 2: Minimal image untuk run
FROM ubuntu:22.04

# Install dependencies
RUN apt-get update && apt-get install -y \
	wkhtmltopdf \
	xfonts-75dpi \
	xfonts-base \
	bash \
	&& rm -rf /var/lib/apt/lists/*

WORKDIR /app

# Copy binary dari builder
COPY --from=builder /app/invoice-app .

# Copy template HTML atau file lain kalau ada
COPY templates ./templates

# Set default command
CMD ["./invoice-app"]