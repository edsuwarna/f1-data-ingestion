# syntax=docker/dockerfile:1
FROM golang:1.25-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /ingester ./cmd/ingester

FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=builder /ingester /ingester
COPY --from=builder /app/internal/web/static /static

# Create /data directory owned by nonroot user (65532)
COPY --chown=65532:65532 --from=builder /app/data /data

EXPOSE 8080

ENTRYPOINT ["/ingester"]
