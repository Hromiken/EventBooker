# Event Booker

Сервис бронирования мероприятий с поддержкой автоматической отмены неоплаченных броней. Подходит для концертов, мастер-классов, лекций и курсов.

Система позволяет:

* Создавать пользователей и мероприятия.
* Бронировать места.
* Подтверждать оплату брони.
* Автоматически удалять неоплаченные брони через заданное время.
* Отправлять уведомления пользователям через Email или Telegram (опционально).

---

## Стек технологий

* **Backend:** Go (Gin, Go modules)
* **Scheduler:** [gocron](https://github.com/go-co-op/gocron) для фонового процесса отмены броней
* **Database:** PostgreSQL
* **Queue:** RabbitMQ
* **Cache:** Redis
* **Логирование:** Zlog
* **Email / Telegram:** уведомления об отмене броней
* **Frontend:** HTML + JS (Fetch API)

---

## Конфигурация

Все параметры хранятся в `config.yaml`:

```yaml
app:
  name: "event-booker"
  version: "1.0.0"

booking:
  default_timeout_minutes: 1
  max_seats: 100

logger:
  log_level: "debug"

database:
  host: "postgres"
  port: 5432
  user: "postgres"
  password: "1234"
  db_name: "booking"
  ssl_mode: "disable"

server:
  addr: ":8099"
  timeout: "5s"
  idle_timeout: "5s"

redis:
  addr: "redis:6379"
  password: ""
  db: 0

email:
  from: "your@yandex.ru"
  host: "smtp.your.ru"
  port: 465
  user_name: "your@yandex.ru"
  password: "16symbolspassword"

telegram:
  bot_token: ""
  chat_id: ""

rabbit:
  host: "rabbitmq"
  port: "5672"

cron:
  duration_success: "10s"
```

> Можно настраивать время жизни броней, максимальное количество мест и другие параметры через конфиг.

---

## Установка и запуск

### 1. Клонирование репозитория

```bash
git clone https://github.com/your-username/event-booker.git
cd event-booker
```

### 2. Настройка базы данных

Создать базу PostgreSQL и таблицы `users`, `events`, `bookings`:

```sql
CREATE TABLE wb.users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email VARCHAR(255) NOT NULL,
    name VARCHAR(255) NOT NULL,
    telegram_id VARCHAR(255)
);

CREATE TABLE wb.events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title VARCHAR(255) NOT NULL,
    description TEXT,
    event_at TIMESTAMP NOT NULL,
    total_seats INT NOT NULL,
    free_seats INT NOT NULL
);

CREATE TABLE wb.bookings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    event_id UUID REFERENCES wb.events(id),
    user_id UUID REFERENCES wb.users(id),
    seats INT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    confirmed BOOLEAN DEFAULT FALSE
);
```

### 3. Настройка переменных окружения

Можно использовать `.env` для хранения чувствительных данных (DB, Email, Telegram, RabbitMQ).

### 4. Запуск backend

```bash
cd backend
go run ./app
```

Backend запустится на `localhost:8099` (по умолчанию).

---

## API

### Пользователи

#### POST `/api/users`

Создать пользователя:

```json
{
  "email": "user@example.com",
  "name": "Имя",
  "telegram_id": "123456"
}
```

**Response:**

```json
{
  "id": "uuid",
  "email": "user@example.com",
  "name": "Имя",
  "telegram_id": "123456"
}
```

---

### Мероприятия

#### POST `/api/events`

Создать мероприятие:

```json
{
  "title": "Мастер-класс по рисованию",
  "description": "Для начинающих",
  "event_at": "2026-01-10T18:00:00Z",
  "total_seats": 50
}
```

#### GET `/api/events/{id}`

Получить информацию о мероприятии и свободных местах.

---

### Бронирования

#### POST `/api/events/{id}/book`

Бронировать места на мероприятие:

```json
{
  "user_id": "uuid",
  "seats": 2
}
```

**Response:**

```json
{
  "booking_id": "uuid"
}
```

#### POST `/api/events/{id}/confirm`

Подтвердить оплату брони:

```json
{
  "booking_id": "uuid"
}
```

---

## Функционал фона

* Брони автоматически отменяются через заданное время (`default_timeout_minutes`).
* Используется планировщик [gocron](https://github.com/go-co-op/gocron).
* Уведомления через Email и Telegram при отмене (опционально).
* Очереди RabbitMQ используются для асинхронных уведомлений.

---

## Веб-интерфейс

* Страница создания мероприятий.
* Просмотр списка мероприятий и свободных мест.
* Бронирование и подтверждение брони.
* Отображение, что неоплаченные брони исчезают после истечения времени.

> Интерфейс простой, ориентирован на тестирование логики сервиса.

---

## Лицензия

MIT License © 2026
