#!/bin/sh
# UGOS Pro 应用启停脚本
# 手动管理: bin/app.sh {start|stop|restart|status}
# 应用中心由 project.yaml 的 start_cmd 直接启动 bin/frpc-server

APP_ID="com.personal.oshima.frpc"
PORT=15443

log() {
  echo "[app.sh] $(date '+%Y-%m-%d %H:%M:%S') $*"
}

resolve_script_path() {
  case "$0" in
    /*) echo "$0" ;;
    *)
      if [ -f "$(pwd)/$0" ]; then
        echo "$(CDPATH= cd "$(dirname "$(pwd)/$0")" && pwd)/$(basename "$0")"
        return
      fi
      if [ -f "$(pwd)/../bin/$(basename "$0")" ]; then
        echo "$(CDPATH= cd "$(pwd)/../bin" && pwd)/$(basename "$0")"
        return
      fi
      if [ -f "/var/packages/$APP_ID/bin/$(basename "$0")" ]; then
        echo "/var/packages/$APP_ID/bin/$(basename "$0")"
        return
      fi
      echo "$(pwd)/$0"
      ;;
  esac
}

SCRIPT_PATH=$(resolve_script_path)
SCRIPT_DIR=$(dirname "$SCRIPT_PATH")
APP_DIR=$(dirname "$SCRIPT_DIR")
SERVER_BIN="$SCRIPT_DIR/frpc-server"
PID_FILE="$APP_DIR/data/app.pid"
LOG_DIR="$APP_DIR/log"

is_pid_alive() {
  pid=$1
  [ -n "$pid" ] && kill -0 "$pid" 2>/dev/null
}

find_server_pid() {
  if [ -f "$PID_FILE" ]; then
    pid=$(cat "$PID_FILE" 2>/dev/null | tr -d '[:space:]')
    if is_pid_alive "$pid"; then
      echo "$pid"
      return 0
    fi
  fi
  pid=$(pgrep -f "$SERVER_BIN" 2>/dev/null | head -1)
  if [ -n "$pid" ] && is_pid_alive "$pid"; then
    echo "$pid"
    return 0
  fi
  return 1
}

stop_service() {
  pid=$(find_server_pid 2>/dev/null) || true
  if [ -z "$pid" ]; then
    log "service not running"
    rm -f "$PID_FILE"
    return 0
  fi

  log "stopping service (pid $pid)"
  kill -TERM "$pid" 2>/dev/null || true

  i=0
  while [ "$i" -lt 10 ]; do
    if ! is_pid_alive "$pid"; then
      log "service stopped"
      rm -f "$PID_FILE"
      return 0
    fi
    sleep 1
    i=$((i + 1))
  done

  log "service did not exit in 10s, sending SIGKILL"
  kill -KILL "$pid" 2>/dev/null || true
  rm -f "$PID_FILE"
}

status_service() {
  pid=$(find_server_pid 2>/dev/null) || true
  if [ -z "$pid" ]; then
    log "service not running"
    exit 1
  fi
  log "service running (pid $pid, port $PORT)"
}

start_service() {
  mkdir -p "$APP_DIR/data" "$LOG_DIR"

  pid=$(find_server_pid 2>/dev/null) || true
  if [ -n "$pid" ]; then
    log "service already running (pid $pid)"
    exit 0
  fi
  rm -f "$PID_FILE"

  if [ ! -f "$SERVER_BIN" ]; then
    log "error: server binary not found: $SERVER_BIN"
    exit 1
  fi
  chmod +x "$SERVER_BIN" "$SCRIPT_DIR/frpc" 2>/dev/null || true

  cd "$APP_DIR/data" || exit 1
  log "starting $SERVER_BIN (port $PORT, cwd=$(pwd))"

  echo $$ >"$PID_FILE"
  exec "$SERVER_BIN" >>"$LOG_DIR/server.log" 2>&1
}

case "${1:-start}" in
  start) start_service ;;
  stop) stop_service ;;
  restart) stop_service; start_service ;;
  status) status_service ;;
  *)
    echo "usage: $0 {start|stop|restart|status}"
    exit 1
    ;;
esac
