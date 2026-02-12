# ============================================
# Stage 1: Build WASM (TinyGo + LLVM)
# ============================================
FROM tinygo/tinygo:0.33.0 AS wasm-builder

USER root
WORKDIR /build

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN mkdir -p bin/web && \
    cp $(tinygo env TINYGOROOT)/targets/wasm_exec.js bin/web/ && \
    cp cmd/wasm/index.html bin/web/ && \
    tinygo build -tags wasm -o bin/web/squash.wasm -target wasm ./cmd/wasm

# ============================================
# Stage 2: Build Server (Go + UPX)
# ============================================
FROM golang:1.23-alpine AS server-builder

RUN apk add --no-cache upx

WORKDIR /build
COPY server.go ./

# Usar Go padrão com otimizações
RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-s -w" \
    -trimpath \
    -o server server.go

RUN upx --best --lzma server

RUN echo "Server compressed size:" && ls -lh server

# ============================================
# Stage 3: Runtime (Alpine)
# ============================================
FROM alpine:3.19

RUN apk --no-cache add ca-certificates && \
    addgroup -g 1000 squash && \
    adduser -D -u 1000 -G squash squash

WORKDIR /app

COPY --from=wasm-builder --chown=squash:squash /build/bin/web ./bin/web
COPY --from=server-builder --chown=squash:squash /build/server ./

USER squash

EXPOSE 8080

CMD ["./server"]