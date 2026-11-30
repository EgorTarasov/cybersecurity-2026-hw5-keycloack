# Тайник — ДЗ 5: Keycloak, CSRF, CORS, NGINX с mTLS

**Отчёт:** https://docs.google.com/document/d/1f1qNJi5QZ4RAr-Grc10pgZ-o5CKXZRg1752P3yhrgxA/edit?usp=sharing

## Запуск

1. Добавить в `/etc/hosts`:
   ```
   127.0.0.1 tainik.test api.tainik.test auth.tainik.test
   ```
2. ```bash
   docker compose up
   ```
   Если порты 80/443 заняты: `cp .env.example .env` — приложение откроется на 8080/8443.
3. Установить CA и клиентский сертификат (macOS; для Linux и Firefox команда печатает инструкцию):
   ```bash
   docker compose cp nginx:/etc/nginx/certs ./certs
   go run ./cmd/cert install
   ```
   Перезапустить браузер.
4. Открыть https://tainik.test. Консоль Keycloak — https://auth.tainik.test/admin (`admin` / `admin`).

## Тесты

```bash
go test ./internal/...
cd e2e && npm ci && npx playwright test
```
