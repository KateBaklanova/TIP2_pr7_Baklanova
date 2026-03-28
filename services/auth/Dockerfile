# Stage 1: Builder
FROM golang:1.25-alpine AS builder

WORKDIR /app

# копируем корневой go.mod и go.sum для зависимостей
COPY go.mod go.sum ./
RUN go mod download

# копируем весь код
COPY . .

# бинарник для auth
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/auth ./services/auth/cmd/auth

# минимальный образ для запуска
FROM alpine:latest

WORKDIR /app

# копируем скомпилированный бинарник из builder
COPY --from=builder /bin/auth /app/auth

# открываем порты (информационно)
EXPOSE 8081 50051

# точка входа
CMD ["/app/auth"]