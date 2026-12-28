FROM node:26-alpine AS web-builder

WORKDIR /web

COPY web/package.json web/package-lock.json ./
RUN npm ci

COPY web/ ./

# Inlined at build time; the API base URL stays relative because nginx in this image routes /api.
ARG VITE_GATEWAY_API_BASE_URL=/api
ARG VITE_APP_KIT_PROJECT_ID=6e030f5fb755b144ec2cb0d10f2572ae
ARG VITE_SCANNER_BASE_URL=https://amoy.polygonscan.com
ARG VITE_ENVIRONMENT=production
ARG VITE_DOCS_BASE_URL=https://docs.agentic.6022.io
ENV VITE_GATEWAY_API_BASE_URL=$VITE_GATEWAY_API_BASE_URL \
    VITE_APP_KIT_PROJECT_ID=$VITE_APP_KIT_PROJECT_ID \
    VITE_SCANNER_BASE_URL=$VITE_SCANNER_BASE_URL \
    VITE_ENVIRONMENT=$VITE_ENVIRONMENT \
    VITE_DOCS_BASE_URL=$VITE_DOCS_BASE_URL

RUN npm run build

FROM golang:1.27-alpine AS builder

WORKDIR /usr/local/go/src/github.com/6022-labs/agentic-orchestrator

COPY ./go.mod ./
COPY ./go.sum ./

RUN go mod download

COPY ./ ./

# Build both binaries with the same flags (statically linked).
RUN CGO_ENABLED=0 go build -installsuffix 'static' -o /gateway ./src/gateway_host \
 && CGO_ENABLED=0 go build -installsuffix 'static' -o /runtime ./src/runtime_host

FROM alpine:3.24 AS final

# tini is PID 1 and forwards signals so SIGTERM reaches the children.
RUN apk add --no-cache tini ca-certificates nginx

COPY --from=builder /gateway /usr/local/bin/gateway
COPY --from=builder /runtime /usr/local/bin/runtime
COPY --from=builder /usr/local/go/src/github.com/6022-labs/agentic-orchestrator/src/runtime_db/migrations/*.sql /migrations/
COPY --from=web-builder /web/dist /web
COPY nginx.conf /etc/nginx/http.d/default.conf

# Client IP for the rate limiter: nginx resolves it from the edge in front, trusting loopback, private and shared ranges.
ENV PROXY__HEADER=X-Forwarded-For \
    PROXY__TRUSTED_PROXIES=127.0.0.1,10.0.0.0/8,172.16.0.0/12,192.168.0.0/16,100.64.0.0/10,fc00::/7

# Both hosts bind the loopback interface: only nginx is reachable from outside.
ENV GATEWAY_HOST__API_PORT=3000 \
    GATEWAY_HOST__BODY_LIMIT_BYTES=4194304 \
    GATEWAY_HOST__LISTEN_ADDRESS=127.0.0.1 \
    RUNTIME_HOST__API_PORT=5001 \
    RUNTIME_HOST__BODY_LIMIT_BYTES=4194304 \
    RUNTIME_HOST__LISTEN_ADDRESS=127.0.0.1 \
    RUNTIME_CLIENT__BASE_URL=http://127.0.0.1:5001 \
    MIGRATIONS__FOLDER_PATH=/migrations

COPY --chmod=755 docker-entrypoint.sh /usr/local/bin/docker-entrypoint.sh

EXPOSE 5000

ENTRYPOINT ["/sbin/tini", "--", "/usr/local/bin/docker-entrypoint.sh"]
