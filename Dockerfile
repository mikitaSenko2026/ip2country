FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o ip2country .

FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/ip2country .
COPY --from=builder /app/data ./data

EXPOSE 8080

CMD ["./ip2country"]
