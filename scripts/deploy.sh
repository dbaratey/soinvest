#!/usr/bin/env bash
# Деплой SoInvest на удалённый хост по SSH.
#
#   cp deploy.env.example deploy.env
#   ./scripts/deploy.sh
#
# Поднимает Postgres (docker), API (systemd), nginx (статика + /api),
# открывает порт 80. На сервере rsync не обязателен.

set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

if [[ -f "$ROOT/deploy.env" ]]; then
  # shellcheck disable=SC1091
  source "$ROOT/deploy.env"
fi

DEPLOY_HOST="${DEPLOY_HOST:?Задайте DEPLOY_HOST (например user@host) в deploy.env}"
DEPLOY_PATH="${DEPLOY_PATH:-/opt/soinvest}"
DEPLOY_ARCH="${DEPLOY_ARCH:-amd64}"
REMOTE_SERVICE="${REMOTE_SERVICE:-soinvest}"
SKIP_FRONTEND="${SKIP_FRONTEND:-0}"
SKIP_BACKEND="${SKIP_BACKEND:-0}"
SKIP_RESTART="${SKIP_RESTART:-0}"
SKIP_BOOTSTRAP="${SKIP_BOOTSTRAP:-0}"
HEALTH_URL="${HEALTH_URL:-}"

BUILD_DIR="$ROOT/.deploy-build"
mkdir -p "$BUILD_DIR"

# Короткий ControlPath обязателен: на macOS $TMPDIR очень длинный,
# а лимит Unix socket ~104 байта (с учётом временного суффикса SSH).
SSH_CONTROL="/tmp/si-%C"
SSH_OPTS=(
  -o StrictHostKeyChecking=accept-new
  -o ControlMaster=auto
  -o ControlPath="$SSH_CONTROL"
  -o ControlPersist=10m
)
if [[ -n "${SSH_IDENTITY:-}" ]]; then
  SSH_OPTS+=(-i "$SSH_IDENTITY")
fi

log() { printf '==> %s\n' "$*"; }
die() { printf 'error: %s\n' "$*" >&2; exit 1; }

cleanup() {
  ssh -O exit "${SSH_OPTS[@]}" "$DEPLOY_HOST" 2>/dev/null || true
}
trap cleanup EXIT

remote() {
  ssh "${SSH_OPTS[@]}" "$DEPLOY_HOST" "$@"
}

upload() {
  local src="$1" dest="$2"
  if [[ -d "$src" ]]; then
    remote "rm -rf '${dest}' && mkdir -p '${dest}'"
    tar -C "${src%/}" -czf - . | remote "tar -xzf - -C '${dest}'"
  elif [[ -f "$src" ]]; then
    remote "mkdir -p \"\$(dirname '${dest}')\""
    ssh "${SSH_OPTS[@]}" "$DEPLOY_HOST" "cat > '${dest}'" <"$src"
  else
    die "нет источника для загрузки: $src"
  fi
}

log "Открываю SSH-сессию к ${DEPLOY_HOST} (пароль спросит один раз)"
remote "mkdir -p '${DEPLOY_PATH}/bin' '${DEPLOY_PATH}/migrations' '${DEPLOY_PATH}/frontend'"

USE_RSYNC=0
if command -v rsync >/dev/null && remote "command -v rsync >/dev/null 2>&1"; then
  USE_RSYNC=1
  log "Удалённый rsync найден"
else
  log "Загрузка через tar/ssh"
fi

upload_to() {
  local src="$1" dest="$2"
  if [[ "$USE_RSYNC" == "1" ]]; then
    local RSYNC_SSH="ssh ${SSH_OPTS[*]}"
    if [[ -d "$src" ]]; then
      remote "mkdir -p '${dest}'"
      rsync -az --delete -e "$RSYNC_SSH" "${src%/}/" "${DEPLOY_HOST}:${dest}/"
    else
      remote "mkdir -p \"\$(dirname '${dest}')\""
      rsync -az -e "$RSYNC_SSH" "$src" "${DEPLOY_HOST}:${dest}"
    fi
  else
    upload "$src" "$dest"
  fi
}

# --- backend ---
if [[ "$SKIP_BACKEND" != "1" ]]; then
  log "Сборка API (linux/${DEPLOY_ARCH})"
  command -v go >/dev/null || die "нужен go"
  (
    cd "$ROOT/backend"
    CGO_ENABLED=0 GOOS=linux GOARCH="$DEPLOY_ARCH" \
      go build -trimpath -ldflags='-s -w' -o "$BUILD_DIR/soinvest-api" ./cmd/api
  )
  log "Загрузка бинарника и миграций"
  upload_to "$BUILD_DIR/soinvest-api" "${DEPLOY_PATH}/bin/soinvest-api"
  remote "chmod +x '${DEPLOY_PATH}/bin/soinvest-api'"
  upload_to "$ROOT/backend/migrations/" "${DEPLOY_PATH}/migrations/"
fi

# --- frontend ---
if [[ "$SKIP_FRONTEND" != "1" ]]; then
  log "Сборка frontend (VITE_API_BASE=/api)"
  command -v npm >/dev/null || die "нужен npm"
  (
    cd "$ROOT/frontend"
    if [[ ! -d node_modules ]]; then
      npm ci
    fi
    VITE_API_BASE=/api npm run build
  )
  log "Загрузка статики"
  upload_to "$ROOT/frontend/dist/" "${DEPLOY_PATH}/frontend/"
fi

log "Загрузка systemd / nginx / docker-compose / bootstrap"
upload_to "$ROOT/deploy/soinvest.service" "${DEPLOY_PATH}/soinvest.service"
upload_to "$ROOT/deploy/nginx.soinvest.conf" "${DEPLOY_PATH}/nginx.soinvest.conf"
upload_to "$ROOT/deploy/docker-compose.yml" "${DEPLOY_PATH}/docker-compose.yml"
upload_to "$ROOT/deploy/remote-bootstrap.sh" "${DEPLOY_PATH}/remote-bootstrap.sh"
remote "chmod +x '${DEPLOY_PATH}/remote-bootstrap.sh'"

# --- bootstrap: пустой VPS → docker+postgres+nginx+firewall+api ---
if [[ "$SKIP_BOOTSTRAP" != "1" ]]; then
  log "Полная установка на сервере (это может занять несколько минут)"
  remote "DEPLOY_PATH='${DEPLOY_PATH}' REMOTE_SERVICE='${REMOTE_SERVICE}' SKIP_RESTART='${SKIP_RESTART}' bash '${DEPLOY_PATH}/remote-bootstrap.sh'"
elif [[ "$SKIP_RESTART" != "1" && "$SKIP_BACKEND" != "1" ]]; then
  # При SKIP_BOOTSTRAP всё равно перезапускаем API — иначе новый бинарник не подхватится
  log "Перезапуск ${REMOTE_SERVICE} (новый бинарник)"
  remote "systemctl restart '${REMOTE_SERVICE}' && sleep 1 && systemctl --no-pager --full status '${REMOTE_SERVICE}' | head -n 15"
  remote "curl -fsS http://127.0.0.1:8093/health"
fi

if [[ -n "$HEALTH_URL" ]]; then
  log "Проверка ${HEALTH_URL}"
  for i in 1 2 3 4 5; do
    if curl -fsS "$HEALTH_URL" >/dev/null; then
      log "health ok"
      break
    fi
    [[ "$i" -eq 5 ]] && die "health check failed: $HEALTH_URL"
    sleep 2
  done
else
  # внешняя проверка по IP из DEPLOY_HOST
  HOST_ONLY="${DEPLOY_HOST##*@}"
  log "Внешняя проверка http://${HOST_ONLY}/health"
  sleep 1
  if curl -fsS -m 5 "http://${HOST_ONLY}/health" >/dev/null 2>&1 || \
     curl -fsS -m 5 "http://${HOST_ONLY}/api/health" >/dev/null 2>&1; then
    log "снаружи доступно: http://${HOST_ONLY}/"
  else
    log "снаружи пока не отвечает — проверь firewall у провайдера (security group)"
  fi
fi

log "Деплой завершён → ${DEPLOY_HOST}:${DEPLOY_PATH}"
log "Открой в браузере: http://${DEPLOY_HOST##*@}/"
