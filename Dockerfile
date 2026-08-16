# ---- Build stage ----
FROM golang:1.22-alpine AS builder

WORKDIR /app

COPY go.mod ./
RUN go mod download 2>/dev/null || true

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /server ./cmd/server

# ---- Final stage ----
FROM alpine:3.19

RUN apk add --no-cache ca-certificates && \
    addgroup -S app && adduser -S app -G app

WORKDIR /app
COPY --from=builder /server /app/server

RUN mkdir -p /app/data && chown -R app:app /app
USER app

ENV PORT=8080
ENV DATA_FILE=/app/data/urls.json
EXPOSE 8080

ENTRYPOINT ["/app/server"]
