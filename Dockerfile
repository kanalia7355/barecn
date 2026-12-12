# syntax=docker/dockerfile:1

FROM oven/bun:1-alpine AS assets
WORKDIR /app
COPY package.json bun.lock ./
RUN bun install --frozen-lockfile
COPY src ./src
COPY demo ./demo
COPY scripts ./scripts
RUN bun run build:css && bun run build:js && bun run build:demo-css && bun scripts/measure.mjs

FROM golang:alpine AS builder
WORKDIR /app
COPY go.mod main.go ./
COPY --from=assets /app/dist ./dist
COPY --from=assets /app/demo/index.html ./demo/index.html
COPY --from=assets /app/demo/demo.min.css ./demo/demo.min.css
COPY --from=assets /app/demo/llms.txt ./demo/llms.txt
COPY --from=assets /app/demo/llms-full.txt ./demo/llms-full.txt
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /server .

FROM alpine:3.21
RUN apk add --no-cache ca-certificates wget
COPY --from=builder /server /usr/local/bin/server
ENV PORT=3000
EXPOSE 3000
HEALTHCHECK --interval=15s --timeout=3s --start-period=5s --retries=3 \
  CMD wget -qO- http://127.0.0.1:3000/api/health || exit 1
ENTRYPOINT ["/usr/local/bin/server"]
