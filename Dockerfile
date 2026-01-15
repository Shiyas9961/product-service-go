FROM golang:1.22-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go install github.com/swaggo/swag/cmd/swag@latest

RUN swag init -g cmd/main.go

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o product-service cmd/main.go

FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/product-service .

EXPOSE 8000

CMD ["./product-service"]
