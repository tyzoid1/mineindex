#!/usr/bin/env bash
set -euo pipefail

# Безопасная установка МайнИндекс на Ubuntu VPS с существующим Nginx.
# Не трогает другие сайты: отдельный пользователь, порт 127.0.0.1:8088, лимит 512 MB RAM / 75% CPU.
# Использование:
#   sudo bash deploy/install.sh mineindex.ru
#   (или без аргумента — поднимется только на 127.0.0.1:8088, без правки Nginx)

DOMAIN="${1:-}"
INSTALL_DIR="/opt/mineindex"
SRC_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
PORT="8088"

if [[ "$(id -u)" -ne 0 ]]; then
  echo "Запустите с sudo: sudo bash deploy/install.sh <ваш-домен>"
  exit 1
fi

echo "==> Создаём пользователя и каталог ${INSTALL_DIR}..."
if ! id mineindex >/dev/null 2>&1; then
  useradd --system --home-dir "${INSTALL_DIR}" --shell /usr/sbin/nologin mineindex
fi
mkdir -p "${INSTALL_DIR}/data" "${INSTALL_DIR}/backups" "${INSTALL_DIR}/deploy"

echo "==> Копируем бинарник, статику и скрипты..."
install -m 0755 "${SRC_DIR}/mcmon" "${INSTALL_DIR}/mcmon.new"
mv -f "${INSTALL_DIR}/mcmon.new" "${INSTALL_DIR}/mcmon"
rm -rf "${INSTALL_DIR}/web"
cp -r "${SRC_DIR}/web" "${INSTALL_DIR}/web"
install -m 0755 "${SRC_DIR}/deploy/backup.sh" "${INSTALL_DIR}/deploy/backup.sh"

# Копируем стартовую базу только если её ещё нет (обновления не затирают живые данные!)
if [[ ! -f "${INSTALL_DIR}/data/mcmon.db" && -f "${SRC_DIR}/data/mcmon.db" ]]; then
  echo "==> Копируем готовую стартовую базу серверов..."
  cp "${SRC_DIR}/data/mcmon.db" "${INSTALL_DIR}/data/mcmon.db"
fi

# Создаём .env один раз со случайными секретами
if [[ ! -f "${INSTALL_DIR}/.env" ]]; then
  ADMIN_TOK="$(openssl rand -hex 24)"
  VOTE_SALT="$(openssl rand -hex 16)"
  BASE_URL="http://127.0.0.1:${PORT}"
  if [[ -n "${DOMAIN}" ]]; then
    BASE_URL="https://${DOMAIN}"
  fi
  cat > "${INSTALL_DIR}/.env" <<EOF
MCMON_ADDR=127.0.0.1:${PORT}
MCMON_DB=${INSTALL_DIR}/data/mcmon.db
MCMON_WEB=${INSTALL_DIR}/web
MCMON_BASE_URL=${BASE_URL}
MCMON_ADMIN_TOKEN=${ADMIN_TOK}
MCMON_VOTE_SALT=${VOTE_SALT}
EOF
  chmod 0600 "${INSTALL_DIR}/.env"
  echo "==> Создан ${INSTALL_DIR}/.env (MCMON_ADMIN_TOKEN сохранён внутри файла)"
fi

chown -R mineindex:mineindex "${INSTALL_DIR}"

echo "==> Устанавливаем systemd-сервис с лимитами (512M RAM, 75% CPU)..."
cat > /etc/systemd/system/mineindex.service <<EOF
[Unit]
Description=МайнИндекс — мониторинг серверов Minecraft
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
User=mineindex
Group=mineindex
WorkingDirectory=${INSTALL_DIR}
EnvironmentFile=${INSTALL_DIR}/.env
ExecStart=${INSTALL_DIR}/mcmon -workers 32
Restart=always
RestartSec=5
MemoryMax=512M
CPUQuota=75%
LimitNOFILE=16384
NoNewPrivileges=true
ProtectSystem=strict
ReadWritePaths=${INSTALL_DIR}/data

[Install]
WantedBy=multi-user.target
EOF

systemctl daemon-reload
systemctl enable mineindex
systemctl restart mineindex
sleep 2

if curl -fsS "http://127.0.0.1:${PORT}/healthz" >/dev/null; then
  echo "==> Сервис успешно запущен на 127.0.0.1:${PORT}!"
else
  echo "Внимание: проверьте логи командой: journalctl -u mineindex -n 40"
  exit 1
fi

# Отдельный конфиг Nginx (существующие сайты не затрагиваются)
if [[ -n "${DOMAIN}" ]]; then
  if [[ -f /etc/nginx/sites-available/mineindex.conf ]] && grep -q "ssl_certificate" /etc/nginx/sites-available/mineindex.conf; then
    echo "==> Найден готовый HTTPS-конфиг Nginx для ${DOMAIN} — не перезаписываем."
  else
    echo "==> Создаём отдельный конфиг Nginx для ${DOMAIN}..."
    cat > /etc/nginx/sites-available/mineindex.conf <<EOF
server {
    listen 80;
    listen [::]:80;
    server_name ${DOMAIN};

    gzip on;
    gzip_types text/plain text/css application/json application/javascript application/xml image/svg+xml;
    gzip_min_length 512;

    location /static/ {
        proxy_pass http://127.0.0.1:${PORT};
        expires 7d;
        add_header Cache-Control "public, max-age=604800";
    }

    location / {
        proxy_pass http://127.0.0.1:${PORT};
        proxy_http_version 1.1;
        proxy_set_header Host \$host;
        proxy_set_header X-Real-IP \$remote_addr;
        proxy_set_header X-Forwarded-For \$proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto \$scheme;
        proxy_read_timeout 60s;
    }
}
EOF
    ln -sf /etc/nginx/sites-available/mineindex.conf /etc/nginx/sites-enabled/mineindex.conf
    nginx -t
    systemctl reload nginx
    echo "==> Nginx перезагружен. Для HTTPS выполните:"
    echo "    sudo certbot --nginx -d ${DOMAIN}"
  fi
else
  echo "==> Домен не указан — Nginx не менялся. Приложение слушает 127.0.0.1:${PORT}."
fi

echo "==> Готово! Статус: systemctl status mineindex"
echo "==> Проверка: curl -s http://127.0.0.1:${PORT}/healthz"
