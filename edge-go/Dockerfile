# Build stage
FROM golang:1.25-alpine AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /edge ./cmd/edge

# Runtime stage
FROM alpine:3.21
RUN adduser -D -u 10001 appuser
WORKDIR /app

COPY --from=builder /edge /app/edge
USER appuser

EXPOSE 8080
HEALTHCHECK --interval=10s --timeout=3s --retries=5 \
  CMD wget -qO- http://localhost:8080/health || exit 1

ENTRYPOINT ["/app/edge"]
