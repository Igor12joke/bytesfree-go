#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
LOG_DIR="$HOME/.bytes-logs"
mkdir -p "$LOG_DIR"

echo "==> Build root: $ROOT_DIR"

build_go_dir() {
  local src_dir="$1"
  local out_bin="$2"

  echo "==> Building $src_dir -> $out_bin"
  if [ -f "$src_dir/go.mod" ]; then
    (cd "$src_dir" && go build -o "$out_bin" .)
  else
    local rel_src="${src_dir#"$ROOT_DIR"/}"
    (cd "$ROOT_DIR" && go build -o "$out_bin" "./$rel_src")
  fi
}

restart_service() {
  local bin_name="$1"
  local bin_path="$ROOT_DIR/$bin_name"
  local log_file="$LOG_DIR/${bin_name}.log"

  if [ ! -x "$bin_path" ]; then
    return 0
  fi

  echo "==> Restarting $bin_name"
  pkill -f "(^|/|[[:space:]])$bin_name([[:space:]]|$)" 2>/dev/null || true
  if [ "$bin_name" = "streamserver" ]; then
    pkill -f "wf-recorder.*-o User" 2>/dev/null || true
  fi
  sleep 0.3

  (cd "$ROOT_DIR" && nohup "$bin_path" >> "$log_file" 2>&1 &)
  sleep 0.5

  if pgrep -f "(^|/|[[:space:]])$bin_name([[:space:]]|$)" >/dev/null 2>&1; then
    echo "==> $bin_name process is running (log: $log_file)"
  else
    echo "WARN: $bin_name did not stay running, check $log_file" >&2
  fi
}

built_any=0

# 1. Собираем все пакеты внутри cmd/* (включая cmd/streamserver и cmd/bytesstream, если есть)
if [ -d "$ROOT_DIR/cmd" ]; then
  while IFS= read -r -d '' main_file; do
    pkg_dir="$(dirname "$main_file")"
    bin_name="$(basename "$pkg_dir")"
    build_go_dir "$pkg_dir" "$ROOT_DIR/$bin_name"
    built_any=1
  done < <(find "$ROOT_DIR/cmd" -mindepth 2 -maxdepth 2 -name 'main.go' -print0)
fi

# 2. Отдельно проверяем директорию bytesstream (если лежит в корне или подпапке, а не в cmd/)
if [ -d "$ROOT_DIR/bytesstream" ] && [ ! -f "$ROOT_DIR/cmd/bytesstream/main.go" ]; then
  if [ -f "$ROOT_DIR/bytesstream/main.go" ]; then
    build_go_dir "$ROOT_DIR/bytesstream" "$ROOT_DIR/bytesstream_bin"
    # Если нужен бинарник ровно с именем bytesstream, кладём в ROOT_DIR/bytesstream при отсутствии одноимённой папки
    if [ ! -e "$ROOT_DIR/bytesstream" ] || [ -f "$ROOT_DIR/bytesstream" ]; then
      build_go_dir "$ROOT_DIR/bytesstream" "$ROOT_DIR/bytesstream"
    else
      build_go_dir "$ROOT_DIR/bytesstream" "$ROOT_DIR/bin/bytesstream"
    fi
    built_any=1
  fi
fi

# 3. Если вообще ничего не собрали, пробуем корень
if [ "$built_any" -eq 0 ] && [ -f "$ROOT_DIR/go.mod" ]; then
  bin_name="$(basename "$ROOT_DIR")"
  build_go_dir "$ROOT_DIR" "$ROOT_DIR/$bin_name"
fi

# 4. Перезапускаем собранные сервисы
restart_service "streamserver"
if [ -x "$ROOT_DIR/bytesstream" ]; then
  restart_service "bytesstream"
elif [ -x "$ROOT_DIR/bin/bytesstream" ]; then
  echo "==> Restarting bin/bytesstream"
  pkill -f "(^|/|[[:space:]])bytesstream([[:space:]]|$)" 2>/dev/null || true
  sleep 0.3
  (cd "$ROOT_DIR" && nohup "$ROOT_DIR/bin/bytesstream" >> "$LOG_DIR/bytesstream.log" 2>&1 &)
  sleep 0.5
fi

if curl -fsS http://127.0.0.1:1488/health >/dev/null 2>&1; then
  echo "==> streamserver :1488/health is OK"
fi

echo "==> Done"
