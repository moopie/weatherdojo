# Dockerfile
FROM golang:1.21 as builder

WORKDIR /app
COPY . .

RUN go mod init example.com/app || true
RUN make build

# Minimal image
FROM debian:bullseye-slim
WORKDIR /app
COPY --from=builder /app/main .

ENTRYPOINT ["./main"]
