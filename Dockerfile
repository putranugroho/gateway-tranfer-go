FROM golang:1.22-alpine AS builder

WORKDIR /app

COPY go.mod ./
COPY . .

RUN go mod tidy
RUN go build -o gateway-transfer-go-service ./cmd

FROM alpine:latest

WORKDIR /app
COPY --from=builder /app/gateway-transfer-go-service .

EXPOSE 8094

CMD ["./gateway-transfer-go-service"]
