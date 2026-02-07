# Stage 1: Build
FROM golang:1.23-alpine AS builder
RUN apk add --no-cache git
WORKDIR /app

# Ignore any potential workspace files
ENV GOWORK=off

# 1. Initialize a fresh module inside the container
RUN go mod init mampu-test-golang || true

# 2. Manually fetch the required dependencies
# This ensures they are in the container's cache no matter what
RUN go get github.com/gin-gonic/gin@v1.9.1
RUN go get github.com/joho/godotenv@v1.5.1
RUN go get gorm.io/driver/postgres@v1.5.2
RUN go get gorm.io/gorm@v1.25.4

# 3. Copy your code
COPY *.go ./

# 4. Final tidy and build
RUN go mod tidy
RUN go build -o main

# Stage 2: Final Run
FROM alpine:latest
WORKDIR /root/
COPY --from=builder /app/main .
EXPOSE 8080
CMD ["./main"]