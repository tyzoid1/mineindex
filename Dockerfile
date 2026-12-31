FROM golang:1.26-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o mcmon ./cmd/mcmon

FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata curl sqlite \
    && addgroup -S mineindex && adduser -S -G mineindex mineindex
WORKDIR /app
COPY --from=builder /app/mcmon /app/mcmon
COPY --from=builder /app/web /app/web
RUN mkdir -p /app/data && chown -R mineindex:mineindex /app
USER mineindex
VOLUME ["/app/data"]
EXPOSE 8080
ENV MCMON_ADDR=:8080 \
    MCMON_DB=/app/data/mcmon.db \
    MCMON_WEB=/app/web
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
  CMD curl -fsS http://127.0.0.1:8080/healthz || exit 1
CMD ["/app/mcmon"]
