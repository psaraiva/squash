# Stage 1: Build
FROM tinygo/tinygo:0.45.0 AS builder

USER root
WORKDIR /app
RUN chown tinygo:tinygo /app

USER tinygo

COPY --chown=tinygo:tinygo go.mod go.sum ./
RUN go mod download

COPY --chown=tinygo:tinygo . .

RUN mkdir -p bin/web

RUN cp $(tinygo env TINYGOROOT)/targets/wasm_exec.js bin/web/ && \
    cp cmd/wasm/index.html bin/web/

RUN tinygo build -o bin/web/squash.wasm -target wasm ./cmd/wasm

FROM golang:1.27-alpine

WORKDIR /app

COPY --from=builder /app/bin/web ./bin/web
COPY --from=builder /app/server.go ./

EXPOSE 8080

CMD ["go", "run", "server.go"]
