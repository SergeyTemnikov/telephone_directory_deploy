FROM golang:1.26-alpine AS builder
WORKDIR /build

# Кэшируем зависимости
COPY telephone_directory_api/go.mod telephone_directory_api/go.sum ./
RUN go mod download

# Копируем исходный код
COPY telephone_directory_api/ .

# Сборка
RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-w -s -extldflags '-static'" \
    -o bin/api ./cmd/api

# 🔹 Финальный образ
FROM alpine:3.19
WORKDIR /app

RUN apk --no-cache add ca-certificates tzdata

# Копируем бинарник
COPY --from=builder /build/bin/api ./bin/api

# 🔹 Копируем конфиги и миграции (пути относительно контекста сборки ./api)
COPY telephone_directory_api/config/ /app/config/
COPY telephone_directory_api/migrations/ /app/migrations/

# Копируем entrypoint
COPY entrypoint.sh /entrypoint.sh
RUN chmod +x /entrypoint.sh /app/bin/api

# Права для непривилегированного пользователя
RUN chown -R 1001:1001 /app

USER 1001:1001
EXPOSE 8080

ENTRYPOINT ["/entrypoint.sh"]
CMD ["/app/bin/api"]