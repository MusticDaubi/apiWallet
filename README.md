# Wallet Service (Golang)

Высоконагруженный REST-сервис для управления финансовыми кошельками. Разработан с учетом требований к конкурентной обработке запросов (1000 RPS на один кошелёк) и отказоустойчивости (0 5XX ошибок).

## Особенности и выполненные требования
-  REST API: `POST /api/v1/wallet` и `GET /api/v1/wallets/{id}`
-  Гарантированная консистентность баланса при 1000+ RPS на один ресурс
-  Полное отсутствие `5XX` ошибок: бизнес-ошибки маппятся в `4xx`, инфраструктурные — в `503` с возможностью повторного запроса
-  Запуск всего стека одной командой через `docker-compose`
-  Конфигурация через `config.env`
-  Покрытие тестами: Unit, HTTP, Integration (с проверкой конкурентности)
-  Graceful Shutdown, таймауты, пул соединений

##  Стек технологий
- **Go 1.25** (стандартный `net/http`, `log/slog`, `pgx/v5`)
- **PostgreSQL** (транзакции, `SELECT ... FOR UPDATE`, `CHECK` констрейнты)
- **Docker & Docker Compose**
- **golang-migrate** (управление миграциями БД)
- **testify** (тестирование)

## Архитектура и решение проблемы конкурентности
Приложение построено по чистой архитектуре с разделением на слои: `handler` → `service` → `repository` → `DB`.

**Как решена задача 1000 RPS на один кошелёк:**
1. **Пессимистичная блокировка на уровне БД**: `SELECT ... FOR UPDATE` гарантирует, что только одна транзакция может изменять строку кошелька одновременно.
2. **Короткие транзакции**: Внутри транзакции выполняются только SQL-операции, что минимизирует время удержания блокировки.
3. **Retry-механизм**: При конфликтах вставки (`23505`) или сериализации (`40001`) транзакция безопасно повторяется до 3 раз.
4. **Pgxpool с лимитами**: Настроенный пул соединений предотвращает перегрузку БД.
5. **Проверка на уровне СУБД**: `CHECK (balance >= 0)` страхует от любых программных ошибок.

##  Структура проекта
```text
.
├── cmd/api/main.go              # Точка входа, DI, graceful shutdown
├── internal/
│   ├── config/config.go         # Парсинг config.env
│   ├── model/wallet.go          # Доменные структуры и DTO
│   ├── handler/wallet.go        # HTTP-слой, маппинг ошибок
│   ├── service/wallet.go        # Бизнес-валидация и логика
│   └── repository/wallet.go     # Транзакции, FOR UPDATE, retry
├── migrations/                  # SQL-миграции
├── docker-compose.yml
├── Dockerfile
├── config.env.example           # Шаблон переменных окружения
└── README.md
```

## Быстрый запуск
1. Клонируйте репозиторий и перейдите в директорию проекта:
   ```bash
   git clone ...
   cd apiWallet
2. Подготовьте файл конфигурации:
    ```bash
    cp config.env.example config.env
    ```
3. Запустите приложение и базу данных одной командой:
    ```bash
    docker compose up -d --build
    ```
4. Дождитесь статуса healthy и проверьте работу API:
    ```bash
    # Создание кошелька и депозит
    curl -X POST http://localhost:8080/api/v1/wallet \
    -H "Content-Type: application/json" \
    -d '{"walletId":"f47ac10b-58cc-4372-a567-0e02b2c3d479","operationType":"DEPOSIT","amount":5000}'

    # Проверка баланса
    curl http://localhost:8080/api/v1/wallets/f47ac10b-58cc-4372-a567-0e02b2c3d479
    ```
## Переменные окружения
```bash
APP_PORT=8080
LOG_LEVEL=info

DB_HOST=postgres
DB_PORT=5432
DB_USER=wallet_user
DB_PASS=super_secret_password
DB_NAME=wallet_db
DB_MAX_CONNS=50
DB_MIN_CONNS=10
```

## API Endpoints
**POST /api/v1/wallet**

Выполняет операцию пополнения (DEPOSIT) или списания (WITHDRAW). Кошелёк создаётся автоматически при первом успешном запросе.
**Request:**
```json
{
"walletId": "uuid-string",
"operationType": "DEPOSIT",
"amount": 1000
}
```
**Response: 200 OK**
```json
{
  "walletId": "uuid-string",
  "balance": 1000
}
```
**GET /api/v1/wallets/{WALLET_UUID}**

Возвращает текущий баланс кошелька.

**Response: 200 OK** или **404 Not Found** (если кошелёк не найден)

## Тестирование
Проект покрыт unit-, HTTP- и интеграционными тестами. Интеграционный тест эмулирует конкурентную нагрузку на один кошелёк для проверки отсутствия гонок данных.

```bash
# Все тесты с детектором гонок
go test -race -v ./internal/...

# Только интеграционные тесты (проверка конкурентности под нагрузкой)
go test -tags=integration -race -v ./internal/repository/...

# Отчёт покрытия кода (HTML)
go test -race -coverprofile=coverage.out ./internal/...
go tool cover -html=coverage.out -o coverage.html
```