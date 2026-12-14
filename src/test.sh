#!/bin/sh
# Own the whole cluster, never a caller-supplied database.
set -eu
cd "$(dirname "$0")"
export POSTGRES_PASSWORD="$(openssl rand -hex 24)"
test -n "$POSTGRES_PASSWORD"
cid=$(docker run -d --rm -p 127.0.0.1::5432 -e POSTGRES_PASSWORD postgres:16-alpine)
trap 'docker rm -f "$cid" >/dev/null' EXIT
trap 'exit 1' INT TERM

# The image's temporary initialization server only listens on a Unix socket.
tries=0
until docker exec "$cid" pg_isready -q -h 127.0.0.1 -U postgres; do
    tries=$((tries + 1))
    if [ "$tries" -ge 30 ]; then
        echo "PostgreSQL did not start" >&2
        exit 1
    fi
    sleep 1
done
docker exec "$cid" psql -XAt -v ON_ERROR_STOP=1 -U postgres \
    -c 'SHOW server_version' -c 'CREATE ROLE poster'
port=$(docker port "$cid" 5432/tcp)
export WALLET_TEST_PORT="${port#127.0.0.1:}"
go test -race -count=10 "$@" ./...
