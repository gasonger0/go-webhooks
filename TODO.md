📌 Дополнительно: использование GetEventForUpdate

Если вам понадобится заблокировать строку для чтения с последующим обновлением (например, в Outbox Poller'е), вы можете использовать GetEventForUpdate внутри транзакции:
```go

tx, _ := pool.Begin(ctx)
defer tx.Rollback(ctx)
q := repository.New(tx)
event, err := q.GetEventForUpdate(ctx, id)
// ... обновляем статус
err = q.UpdateEventStatus(ctx, repository.UpdateEventStatusParams{ID: id, Status: "processing"})
tx.Commit(ctx)
```



webhook-delivery/
├── cmd/
│   ├── ingestor/                     # Точка входа для Сервиса A (HTTP)
│   │   └── main.go                   # Инициализация DI, HTTP-сервера, Outbox-воркера
│   └── dispatcher/                   # Точка входа для Сервиса B (Consumer)
│       └── main.go                   # Инициализация DI, Rabbit-консьюмера, пула воркеров
│
├── internal/                         # Приватный код (не импортируется извне)
│   │
│   ├── domain/                       # 🌐 Слой сущностей (чистое ядро)
│   │   ├── event.go                  # Структура WebhookEvent, статусы, методы валидации
│   │   └── delivery.go               # Структура DeliveryResult (результат доставки)
│   │
│   ├── ingestor/                     # 🟢 Бизнес-логика Сервиса A
│   │   ├── handler/                  # HTTP-обработчики (REST API)
│   │   │   ├── webhook_handler.go    # Приём запроса, валидация, вызов Service
│   │   │   └── dto.go                # Request/Response DTO (вход/выход JSON)
│   │   ├── service/                  # Сценарии использования (Use Cases)
│   │   │   ├── ingest_service.go     # Создание события + транзакция (Outbox)
│   │   │   └── outbox_poller.go      # Фоновый воркер: сканирует outbox → шлёт в Rabbit
│   │   └── repository/               # Работа с БД (только для Сервиса A)
│   │       ├── event_repo.go         # CRUD для webhook_events
│   │       └── outbox_repo.go        # Чтение/обновление записей outbox
│   │
│   ├── dispatcher/                   # 🔵 Бизнес-логика Сервиса B
│   │   ├── consumer/                 # Подписка на RabbitMQ
│   │   │   └── delivery_consumer.go  # Получение сообщений, передача в Service
│   │   ├── service/                  # Сценарии использования
│   │   │   ├── delivery_service.go   # Проверка Inbox, HTTP-запрос, обновление статуса
│   │   │   └── retry_manager.go      # Экспоненциальный бэкофф, лимиты попыток
│   │   └── repository/               # Работа с БД (только для Сервиса B)
│   │       └── inbox_repo.go         # Проверка/вставка записей в inbox (дедупликация)
│   │
│   └── infrastructure/               # 🔧 Инфраструктурные адаптеры (общие для обоих сервисов)
│       ├── config/                   
│       │   └── config.go             # Загрузка .env / yaml через Viper
│       ├── database/                 
│       │   ├── postgres.go           # Инициализация pgxpool (с поддержкой graceful shutdown)
│       │   └── transactions.go       # Хелперы для работы с транзакциями (sql.Tx)
│       ├── queue/                    
│       │   ├── rabbitmq.go           # Подключение, каналы, обменники (Exchange/Topology)
│       │   ├── publisher.go          # Публикация сообщений (с установкой MessageId)
│       │   └── consumer.go           # Настройка подписки (QueueBind, Delivery-канал)
│       ├── httpclient/               
│       │   └── retryable_client.go   # HTTP-клиент с таймаутами, трейсингом, семафором
│       └── metrics/                  
│           └── prometheus.go         # Регистрация счетчиков, гистограмм (через client_golang)
│
├── pkg/                              # 📦 Публичные пакеты (опционально)
│   └── models/                       # Модели для потенциального API-клиента (можно пропустить)
│
├── migrations/                       # 🗃 SQL-миграции (поддерживаются goose/golang-migrate)
│   ├── 001_create_events.down.sql
│   ├── 001_create_events.up.sql
│   ├── 002_create_outbox.down.sql
│   ├── 002_create_outbox.up.sql
│   └── 003_create_inbox.down.sql
│   └── 003_create_inbox.up.sql
│
├── configs/                          # ⚙️ Конфигурационные файлы
│   ├── config.yaml                   # Основной конфиг
│   └── config.local.yaml             # Переопределения для локальной разработки (gitignored)
│
├── deployments/                      # 🐳 Деплой и оркестрация
│   ├── docker-compose.yml            # Поднимает Postgres, RabbitMQ, Prometheus, Grafana
│   ├── Dockerfile.ingestor           # Сборка образа для Сервиса A
│   ├── Dockerfile.dispatcher         # Сборка образа для Сервиса B
│   └── prometheus/                   
│       └── prometheus.yml            # Правила сбора метрик с обоих сервисов
│
├── internal/                         # (уже описан выше)
├── go.mod
├── go.sum
└── Makefile                          # Автоматизация: migrate-up, build, run, test