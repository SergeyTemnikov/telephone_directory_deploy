FROM golang:1.26-alpine AS builder
WORKDIR /build

COPY telephone_directory_api/go.mod telephone_directory_api/go.sum ./
RUN go mod download

COPY telephone_directory_api/ .

RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-w -s -extldflags '-static'" \
    -o bin/api ./cmd/api

FROM alpine:3.19
WORKDIR /app

RUN apk --no-cache add ca-certificates tzdata

COPY --from=builder /build/bin/api ./bin/api

COPY telephone_directory_api/config/ /app/config/
COPY telephone_directory_api/migrations/ /app/migrations/

COPY entrypoint.sh /entrypoint.sh
RUN chmod +x /entrypoint.sh /app/bin/api

RUN chown -R 1001:1001 /app

USER 1001:1001
EXPOSE 8080

ENTRYPOINT ["/entrypoint.sh"]
CMD ["/app/bin/api"]