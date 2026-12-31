# МайнИндекс — релизная версия 1.0

Мониторинг серверов Minecraft (Java + Bedrock) с живым опросом онлайна, графиками, автоматическим объединением зеркал, голосованием игроков, страницей продвижения и SEO-страницами.

## Быстрый старт на своём компьютере

```bash
go build -o ./mcmon ./cmd/mcmon

# 1. Собрать базу серверов из открытых источников (~1 мин, 1 300+ онлайн-серверов)
./mcmon -db ./data/mcmon.db -workers 48 -discover-pages 28 -discover-global=true

# 2. Запустить сайт
./mcmon -addr :8080 -db ./data/mcmon.db -web ./web -admin-token dev
```

Открыть в браузере: `http://localhost:8080`

## Выкладка на VPS (без Cloudflare-прокси для РФ)

Рекомендуемый старт: VPS в Москве/СПб (`2–4 vCPU / 4–8 GB RAM / 40–80 GB NVMe`, ~500–1 200 ₽/мес) + прямой домен + Caddy (автоматический Let's Encrypt HTTPS).

### Вариант 1: Docker Compose
```bash
cp .env.example .env
# Задайте MCMON_BASE_URL, MCMON_ADMIN_TOKEN и MCMON_VOTE_SALT в .env
docker compose up -d --build
docker compose exec mcmon /app/mcmon -db /app/data/mcmon.db -workers 64 -discover-pages 28 -discover-global=true
```

### Вариант 2: systemd + бинарник
- Скопируйте `deploy/mineindex.service` в `/etc/systemd/system/`
- Настройте HTTPS через `deploy/Caddyfile` (или `deploy/nginx.conf`)
- Настройте ежедневный бэкап SQLite:
  ```bash
  chmod +x deploy/backup.sh
  # crontab -e:
  30 3 * * * /opt/mineindex/deploy/backup.sh
  ```

## Админ-команды (защищены `MCMON_ADMIN_TOKEN`)

```bash
# Посмотреть заявки на продвижение
curl -H "X-Admin-Token: $TOKEN" https://mineindex.ru/api/boost-requests

# Выдать продвижение серверу (score > 0 поднимает карточку и подсвечивает)
curl -X POST -H "X-Admin-Token: $TOKEN" -H "Content-Type: application/json" \
  -d '{"slug":"funtime","score":100}' https://mineindex.ru/api/admin/boost

# Запустить дополнительный сбор из открытых источников
curl -X POST -H "X-Admin-Token: $TOKEN" "https://mineindex.ru/api/indexer/discover?pages=28&global=1"
```

## Чек-лист перед открытием трафика
- [ ] Домен привязан A-записью напрямую к IP VPS (без оранжевого облака Cloudflare для РФ)
- [ ] В `.env` заданы случайные `MCMON_ADMIN_TOKEN` и `MCMON_VOTE_SALT`
- [ ] Проверен HTTPS и `GET /healthz` → `{"ok":true}`
- [ ] Добавлен сайт в Яндекс Вебмастер и Google Search Console, указан `/sitemap.xml`
- [ ] Включён ежедневный `deploy/backup.sh` в cron
- [ ] На странице `/promote` указаны ваши реальные тарифы
