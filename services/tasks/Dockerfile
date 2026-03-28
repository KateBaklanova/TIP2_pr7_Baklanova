# Stage 1: Builder
FROM golang:1.25-alpine AS builder

WORKDIR /app

# копируем корневой go.mod и go.sum
COPY go.mod go.sum ./
RUN go mod download

# копируем весь код
COPY . .

# бинарник для tasks
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/tasks ./services/tasks/cmd/tasks

FROM alpine:latest

WORKDIR /app

COPY --from=builder /bin/tasks /app/tasks
COPY --from=builder /app/services/tasks/templates /app/templates

EXPOSE 8082

CMD ["/app/tasks"]