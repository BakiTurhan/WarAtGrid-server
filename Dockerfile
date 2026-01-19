# Build Stage
FROM golang:1.22-alpine AS builder

WORKDIR /app

# Dependencies
COPY go.mod ./
# COPY go.sum ./ # Uncomment after first 'go get'
RUN go mod download

# Build
COPY . .
RUN go build -o server main.go

# Run Stage
FROM alpine:latest
WORKDIR /root/
COPY --from=builder /app/server .
COPY --from=builder /app/config.json . 

# Expose Port
EXPOSE 8080

# Run
CMD ["./server"]
