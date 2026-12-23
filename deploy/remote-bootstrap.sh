#!/usr/bin/env bash
# Запускается на сервере из scripts/deploy.sh.
# Ставит всё необходимое на пустой VPS: docker, postgres, nginx, firewall, API.

set -euo pipefail

DEPLOY_PATH="${DEPLOY_PATH:?}"
REMOTE_SERVICE="${REMOTE_SERVICE:-soinvest}"
SKIP_RESTART="${SKIP_RESTART:-0}"

run() {
  if [[ "$(id -u)" -eq 0 ]]; then "$@"
  else sudo "$@"
  fi
}

export DEBIAN_FRONTEND=noninteractive

echo "== база пакетов =="
if command -v apt-get >/dev/null 2>&1; then
  run apt-get update -y
  run apt-get install -y \
    ca-certificates curl openssl xz-utils \
    nginx ufw
else
  echo "Нужен Debian/Ubuntu (apt-get). Другие ОС пока не поддержаны." >&2
  exit 1
fi

echo "== docker =="
if ! command -v docker >/dev/null 2>&1; then
  run apt-get install -y docker.io
  # compose plugin или standalone
  run apt-get install -y docker-compose-v2 2>/dev/null \
    || run apt-get install -y docker-compose 2>/dev/null \
    || true
  run systemctl enable --now docker
fi

# дождаться сокета docker
for i in $(seq 1 30); do
  if docker info >/dev/null 2>&1; then break; fi
  if [[ "$i" -eq 30 ]]; then
    echo "docker не отвечает" >&2
    systemctl status docker --no-pager || true
    exit 1
  fi
  sleep 1
done

if docker compose version >/dev/null 2>&1; then
  DC=(docker compose)
elif command -v docker-compose >/dev/null 2>&1; then
  DC=(docker-compose)
else
  echo "Ставлю docker compose plugin..."
  run apt-get install -y docker-compose-v2 || run apt-get install -y docker-compose
  if docker compose version >/dev/null 2>&1; then
    DC=(docker compose)
  elif command -v docker-compose >/dev/null 2>&1; then
    DC=(docker-compose)
  else
    echo "не удалось установить docker compose" >&2
    exit 1
  fi
fi

echo "== postgres (docker) =="
[[ -f "$DEPLOY_PATH/docker-compose.yml" ]] || { echo "нет $DEPLOY_PATH/docker-compose.yml" >&2; exit 1; }
cd "$DEPLOY_PATH"
"${DC[@]}" -f "$DEPLOY_PATH/docker-compose.yml" up -d
echo "жду готовности postgres..."
for i in $(seq 1 60); do
  if "${DC[@]}" -f "$DEPLOY_PATH/docker-compose.yml" exec -T postgres \
      pg_isready -U soinvest -d soinvest >/dev/null 2>&1; then
    echo "postgres ready"
    break
  fi
  if [[ "$i" -eq 60 ]]; then
    echo "postgres не поднялся" >&2
    "${DC[@]}" -f "$DEPLOY_PATH/docker-compose.yml" ps || true
    "${DC[@]}" -f "$DEPLOY_PATH/docker-compose.yml" logs --tail=80 postgres || true
    exit 1
  fi
  sleep 1
done

echo "== .env =="
JWT_EXISTING=""
DADATA_EXISTING=""
if [[ -f "$DEPLOY_PATH/.env" ]]; then
  JWT_EXISTING=$(grep -E '^JWT_SECRET=' "$DEPLOY_PATH/.env" | head -1 | cut -d= -f2- || true)
  DADATA_EXISTING=$(grep -E '^DADATA_API_KEY=' "$DEPLOY_PATH/.env" | head -1 | cut -d= -f2- || true)
fi
if [[ -z "$JWT_EXISTING" || "$JWT_EXISTING" == "dev-secret-change-me" ]]; then
  JWT_EXISTING=$(openssl rand -hex 32)
fi
# Всегда пишем рабочий prod-.env под локальный docker-postgres
cat >"$DEPLOY_PATH/.env" <<ENV
DATABASE_URL=postgres://soinvest:soinvest@127.0.0.1:5432/soinvest?sslmode=disable
HTTP_ADDR=127.0.0.1:8093
JWT_SECRET=${JWT_EXISTING}
MIGRATIONS_PATH=${DEPLOY_PATH}/migrations
DADATA_API_KEY=${DADATA_EXISTING}
SEED_DEMO_USERS=false
ENV
chmod 600 "$DEPLOY_PATH/.env"
echo "записан $DEPLOY_PATH/.env"

echo "== systemd API =="
if [[ "$SKIP_RESTART" != "1" ]]; then
  [[ -x "$DEPLOY_PATH/bin/soinvest-api" ]] || { echo "нет бинарника $DEPLOY_PATH/bin/soinvest-api" >&2; exit 1; }
  UNIT_DST="/etc/systemd/system/${REMOTE_SERVICE}.service"
  run cp "$DEPLOY_PATH/soinvest.service" "$UNIT_DST"
  run sed -i.bak "s|/opt/soinvest|${DEPLOY_PATH}|g" "$UNIT_DST"
  run systemctl daemon-reload
  run systemctl enable "$REMOTE_SERVICE"
  run systemctl restart "$REMOTE_SERVICE"
  sleep 2
  if ! systemctl is-active --quiet "$REMOTE_SERVICE"; then
    echo "API не запустился:" >&2
    journalctl -u "$REMOTE_SERVICE" -n 60 --no-pager >&2 || true
    exit 1
  fi
  systemctl --no-pager --full status "$REMOTE_SERVICE" | head -n 25
fi

echo "== nginx =="
run rm -f /etc/nginx/sites-enabled/default
if [[ -d /etc/nginx/sites-available ]]; then
  run cp "$DEPLOY_PATH/nginx.soinvest.conf" /etc/nginx/sites-available/soinvest
  run sed -i.bak "s|/opt/soinvest|${DEPLOY_PATH}|g" /etc/nginx/sites-available/soinvest
  run ln -sfn /etc/nginx/sites-available/soinvest /etc/nginx/sites-enabled/soinvest
else
  run mkdir -p /etc/nginx/conf.d
  run cp "$DEPLOY_PATH/nginx.soinvest.conf" /etc/nginx/conf.d/soinvest.conf
  run sed -i.bak "s|/opt/soinvest|${DEPLOY_PATH}|g" /etc/nginx/conf.d/soinvest.conf
fi
run nginx -t
run systemctl enable --now nginx
run systemctl reload nginx

echo "== firewall (ufw) =="
run ufw allow OpenSSH || true
run ufw allow 80/tcp || true
run ufw allow 443/tcp || true
if ! ufw status 2>/dev/null | grep -qi 'Status: active'; then
  run ufw --force enable || true
fi
run ufw status || true

echo "== health =="
ok=0
for i in $(seq 1 15); do
  if curl -fsS http://127.0.0.1:8093/health >/dev/null 2>&1; then
    echo "api :8093 ok"
    ok=1
    break
  fi
  sleep 1
done
if [[ "$ok" -ne 1 ]]; then
  echo "api health fail" >&2
  journalctl -u "$REMOTE_SERVICE" -n 80 --no-pager >&2 || true
  exit 1
fi

curl -fsS http://127.0.0.1/api/health || curl -fsS http://127.0.0.1/health
echo
curl -fsS -o /dev/null -w "frontend HTTP %{http_code}\n" http://127.0.0.1/ || true
echo "bootstrap done — сайт: http://$(hostname -I 2>/dev/null | awk '{print $1}')/"
