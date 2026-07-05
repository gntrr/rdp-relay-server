# Build stage
FROM golang:1.26.4-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o relay-server .

# Run stage — image kecil, cuma binary yang di-copy
FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/relay-server .
EXPOSE 8080
CMD ["./relay-server"]
