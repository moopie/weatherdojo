# Dockerfile
FROM golang:1.24 as builder

WORKDIR /app
COPY . .

RUN make

ENTRYPOINT ["./build/weatherdojo"]
