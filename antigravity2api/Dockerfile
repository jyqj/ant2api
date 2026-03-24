# ============================================================
# Stage 1: Build Go binary
# ============================================================
FROM golang:1.24-alpine AS go-builder

RUN apk add --no-cache git ca-certificates tzdata

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

COPY . .

ARG VERSION=dev
ARG COMMIT=none
ARG BUILD_DATE=unknown

RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-s -w \
      -X main.Version=${VERSION} \
      -X main.Commit=${COMMIT} \
      -X main.BuildDate=${BUILD_DATE}" \
    -o /app/antigravity2api \
    ./cmd/server

# ============================================================
# Stage 2: Build frontend (only if dist is not pre-built)
# ============================================================
FROM node:22-alpine AS frontend-builder

WORKDIR /frontend
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci --prefer-offline

COPY frontend/ .
RUN npm run build

# ============================================================
# Stage 3: Minimal runtime image
# ============================================================
FROM alpine:3.21

RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S app && adduser -S app -G app

WORKDIR /app

# Copy compiled binary
COPY --from=go-builder /app/antigravity2api .

# Copy frontend dist (pre-built single-file)
COPY --from=frontend-builder /frontend/dist ./static/

# Copy example config if present
COPY config.example.yaml ./config.example.yaml

# Create writable directories
RUN mkdir -p auths logs \
    && chown -R app:app /app

# Environment defaults
ENV GIN_MODE=release

# Expose default port
EXPOSE 8080

# Switch to non-root user
USER app

# Health check
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
    CMD wget -qO- http://localhost:8080/ || exit 1

ENTRYPOINT ["./antigravity2api"]
