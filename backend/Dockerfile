# syntax=docker/dockerfile:1

FROM golang:1.26-alpine AS builder
WORKDIR /src

ARG GOPROXY=https://proxy.golang.org,direct
ENV GOPROXY=${GOPROXY}

RUN apk add --no-cache git ca-certificates

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server \
 && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/importmenu ./cmd/importmenu

FROM alpine:3.24
WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata \
 && addgroup -S app \
 && adduser -S app -G app

COPY --from=builder /out/server /app/server
COPY --from=builder /out/importmenu /app/importmenu

USER app
EXPOSE 8080

HEALTHCHECK --interval=15s --timeout=3s --start-period=10s --retries=3 \
  CMD wget -qO- http://127.0.0.1:8080/healthz >/dev/null 2>&1 || exit 1

ENTRYPOINT ["/app/server"]
