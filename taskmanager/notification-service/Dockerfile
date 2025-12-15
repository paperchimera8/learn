FROM golang:1.21-alpine AS builder

WORKDIR /app

# Копируем go.mod и go.sum для кэширования зависимостей
COPY go.mod go.sum ./
RUN go mod download

# Копируем весь код
COPY . .

# Собираем бинарник
RUN CGO_ENABLED=0 GOOS=linux go build -o notification-service cmd/main.go

# Финальный образ
FROM alpine:latest

RUN apk --no-cache add ca-certificates wget

WORKDIR /app

# Копируем бинарник из builder
COPY --from=builder /app/notification-service .

# Открываем порты
EXPOSE 8081 50051

# Запуск сервиса
CMD ["./notification-service"]

