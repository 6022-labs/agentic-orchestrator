#!/bin/sh
# Starts the runtime, the gateway, then nginx; exits when any of them dies so the container restarts.
set -eu

cleanup() {
    for PID in "${NGINX_PID:-}" "${GATEWAY_PID:-}" "${RUNTIME_PID:-}"; do
        [ -n "$PID" ] && kill -TERM "$PID" 2>/dev/null || true
    done
    # A child that ignores TERM must not keep the container from restarting.
    (
        sleep 30
        kill -KILL ${NGINX_PID:-} ${GATEWAY_PID:-} ${RUNTIME_PID:-} 2>/dev/null
    ) &
    for PID in "${NGINX_PID:-}" "${GATEWAY_PID:-}" "${RUNTIME_PID:-}"; do
        [ -n "$PID" ] && wait "$PID" 2>/dev/null || true
    done
}
trap 'cleanup; exit 143' TERM INT

# Waits until a URL answers; a host that dies first ends the container.
wait_until_ready() {
    until wget -q -T 5 -O /dev/null "$1" 2>/dev/null; do
        if ! kill -0 "$RUNTIME_PID" 2>/dev/null || { [ -n "${GATEWAY_PID:-}" ] && ! kill -0 "$GATEWAY_PID" 2>/dev/null; }; then
            cleanup
            exit 1
        fi
        sleep 0.2
    done
}

# Each host gets only the secrets it reads: the Slack signing secret belongs to the gateway.
env -u SLACK__SIGNING_SECRET -u JWT__HASH runtime &
RUNTIME_PID=$!

# The gateway dials /internal/* on the runtime, so it starts once the runtime answers.
wait_until_ready "http://127.0.0.1:$RUNTIME_HOST__API_PORT/internal/ready"

# The gateway only sees nginx, so it reads the client IP nginx resolved from PROXY__*.
env -u DATABASE__URL -u SLACK__BOT_TOKEN \
    PROXY__HEADER=X-Real-IP PROXY__TRUSTED_PROXIES=127.0.0.1 gateway &
GATEWAY_PID=$!

REAL_IP_CONF=/etc/nginx/http.d/real_ip.conf
rm -f "$REAL_IP_CONF"
if [ -n "${PROXY__HEADER:-}" ]; then
    for PROXY in $(echo "${PROXY__TRUSTED_PROXIES:-}" | tr ',' ' '); do
        echo "set_real_ip_from $PROXY;" >> "$REAL_IP_CONF"
    done
    echo "real_ip_header $PROXY__HEADER;" >> "$REAL_IP_CONF"
    echo "real_ip_recursive on;" >> "$REAL_IP_CONF"
fi

# nginx opens the public port last, so a waking request never reaches a host that is not ready.
wait_until_ready "http://127.0.0.1:$GATEWAY_HOST__API_PORT/ready"

nginx -g 'daemon off;' &
NGINX_PID=$!

# Polls because busybox ash ignores the PID list of `wait -n`, so an already-dead child never wakes it.
while kill -0 "$RUNTIME_PID" 2>/dev/null \
   && kill -0 "$GATEWAY_PID" 2>/dev/null \
   && kill -0 "$NGINX_PID" 2>/dev/null; do
    sleep 2
done
cleanup
exit 1
