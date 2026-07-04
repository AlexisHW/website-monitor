# Website Monitor

Система мониторинга доступности веб-сайтов с Telegram уведомлениями.

## Особенности

- ✅ Добавление/редактирование/удаление сайтов для мониторинга
- ⚙️ Настройка интервала проверки для каждого сайта
- 📊 Статистика доступности (день, неделя, месяц, год)
- 🚨 Уведомления в Telegram при недоступности
- 📋 История инцидентов с длительностью
- 🎨 Легкий и отзывчивый интерфейс

## Установка

### 1. Клонировать репозиторий

```bash
git clone https://github.com/alexishw/website-monitor.git
cd website-monitor
```

### 2. Настроить переменные окружения
Создайте файл `.env` в корне проекта:
```
DATABASE_PATH=./monitor.db
TELEGRAM_TOKEN=your-telegram-bot-token
TELEGRAM_CHAT_ID=your-telegram-chat-id
PORT=8080
```

### 3. Запустить с Docker
`docker-compose up -d`

Или запустить вручную:

```
# Backend
cd backend
go mod download
go run main.go
```

```
# Frontend (в отдельной вкладке)
cd frontend
python3 -m http.server 8081
```

## API Endpoints
```
GET /api/hosts - Получить список всех сайтов
POST /api/hosts - Добавить новый сайт
PUT /api/hosts/:id - Обновить сайт
DELETE /api/hosts/:id - Удалить сайт
GET /api/hosts/:id/stats - Получить статистику сайта
GET /api/hosts/:id/incidents - Получить инциденты сайта
```

## Примеры запросов
```
# Добавить сайт
curl -X POST http://localhost:8080/api/hosts \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Google",
    "url": "https://google.com",
    "check_interval": 60,
    "is_active": true
  }'

# Получить статистику
curl http://localhost:8080/api/hosts/1/stats

# Получить инциденты
curl http://localhost:8080/api/hosts/1/incidents
```

## Структура проекта
```
website-monitor/
├── backend/              # Go backend
│   ├── main.go          # Точка входа
│   ├── config/          # Конфигурация
│   ├── database/        # Работа с БД
│   ├── handlers/        # HTTP handlers
│   ├── services/        # Бизнес-логика
│   └── telegram/        # Telegram bot
├── frontend/            # Frontend
│   ├── index.html       # Главная страница
│   ├── css/             # Стили
│   └── js/              # JavaScript
├── docker-compose.yml   # Docker конфигурация
└── README.md            # Документация
```