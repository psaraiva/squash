# ============================================
# Stage 1: Build (Go + UPX)
# ============================================
FROM golang:1.27-alpine AS builder

RUN apk add --no-cache upx

WORKDIR /build

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build \
    -tags terminal \
    -ldflags="-s -w" \
    -trimpath \
    -o squash-terminal ./cmd/terminal

RUN upx --best --lzma squash-terminal

RUN echo "Terminal binary size:" && ls -lh squash-terminal

# ============================================
# Stage 2: Runtime (Minimal)
# ============================================
FROM alpine:3.19

RUN addgroup -g 1000 squash && \
    adduser -D -u 1000 -G squash squash

WORKDIR /app

COPY --from=builder --chown=squash:squash /build/squash-terminal ./

USER squash

ENV TERM=xterm-256color

ENTRYPOINT ["./squash-terminal"]
