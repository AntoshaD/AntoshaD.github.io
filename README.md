# 🤖 Telegram Bot на Go

Современный Telegram бот, написанный на Go с поддержкой базы данных и готовой архитектурой для масштабирования.

## 🚀 Возможности

- ✅ **Команды бота**: `/start`, `/help`, `/info`, `/stats`
- 💾 **База данных**: Автоматическое сохранение пользователей и сообщений
- 🔧 **Конфигурация**: Гибкая настройка через переменные окружения
- 📊 **Статистика**: Отслеживание активности пользователей
- 🏗️ **Масштабируемость**: Готовая архитектура для добавления API
- 🛡️ **Безопасность**: Корректная обработка ошибок и сигналов

## 🛠️ Технологии

- **Язык**: Go 1.21+
- **Telegram API**: go-telegram-bot-api/v5
- **База данных**: GORM (SQLite/PostgreSQL)
- **Конфигурация**: godotenv
- **HTTP Router**: gorilla/mux (для будущего API)

## 📋 Требования

- Go 1.21 или выше
- Токен Telegram бота (получить у [@BotFather](https://t.me/BotFather))

## ⚡ Быстрый старт

### 1. Клонируйте репозиторий
```bash
git clone <your-repo-url>
cd telegram-bot
```

### 2. Установите зависимости
```bash
go mod download
```

### 3. Настройте конфигурацию
```bash
# Скопируйте пример конфигурации
cp .env.example .env

# Отредактируйте .env файл
nano .env
```

### 4. Получите токен бота
1. Напишите [@BotFather](https://t.me/BotFather) в Telegram
2. Отправьте команду `/newbot`
3. Следуйте инструкциям и получите токен
4. Добавьте токен в файл `.env`:
```
BOT_TOKEN=your_bot_token_here
```

### 5. Запустите бота
```bash
go run main.go
```

## 🔧 Конфигурация

Все настройки задаются через переменные окружения или файл `.env`:

```env
# Обязательные параметры
BOT_TOKEN=your_bot_token_here

# База данных (по умолчанию SQLite)
DB_TYPE=sqlite                    # sqlite или postgres
DB_NAME=telegram_bot              # имя базы/файла

# Для PostgreSQL
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=password

# Сервер (для будущего API)
PORT=8080
HOST=localhost

# Окружение
ENVIRONMENT=development           # development или production
```

## 📁 Структура проекта

```
telegram-bot/
├── main.go                 # Точка входа
├── go.mod                  # Зависимости Go
├── .env.example            # Пример конфигурации
├── config/
│   └── config.go           # Управление конфигурацией
├── database/
│   └── database.go         # Подключение к БД и миграции
├── models/
│   └── user.go             # Модели данных
├── handlers/
│   └── handlers.go         # Обработчики команд бота
└── README.md               # Документация
```

## 🤖 Команды бота

| Команда | Описание |
|---------|----------|
| `/start` | Приветствие и краткая информация |
| `/help` | Список всех команд |
| `/info` | Информация о боте и статистика |
| `/stats` | Персональная статистика пользователя |

## 🗄️ База данных

Бот автоматически создает и мигрирует следующие таблицы:

### Пользователи (`users`)
- ID, Telegram ID, имя, username
- Дата регистрации, язык, статус активности

### Сообщения (`messages`)
- Связь с пользователем, текст сообщения
- Команда (если есть), дата отправки

## 🚀 Расширение функциональности

### Добавление новых команд

1. Добавьте обработчик в `handlers/handlers.go`:
```go
case "mycommand":
    h.handleMyCommand(message)
```

2. Реализуйте функцию:
```go
func (h *BotHandlers) handleMyCommand(message *tgbotapi.Message) {
    h.sendMessage(message.Chat.ID, "Ответ на команду")
}
```

### Добавление новых моделей

1. Создайте структуру в `models/`:
```go
type MyModel struct {
    ID        uint      `gorm:"primaryKey"`
    Name      string    `gorm:"not null"`
    CreatedAt time.Time
}
```

2. Добавьте в миграции (`database/database.go`):
```go
err := DB.AutoMigrate(
    &models.User{},
    &models.Message{},
    &models.MyModel{}, // новая модель
)
```

## 🌐 Подготовка к API

Проект уже содержит заготовки для создания REST API:

1. HTTP роутер (`gorilla/mux`) подключен
2. Конфигурация сервера настроена
3. Модели готовы для JSON сериализации

Для добавления API создайте папку `api/` и добавьте роуты.

## 🐳 Docker (опционально)

Создайте `Dockerfile`:
```dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY . .
RUN go mod download
RUN go build -o bot main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/bot .
CMD ["./bot"]
```

## 🔍 Отладка

### Логи
Бот выводит подробные логи:
- ✅ Успешные операции (зеленые галочки)
- ❌ Ошибки (красные крестики)
- 👤 Новые пользователи
- 💬 Обработанные сообщения

### Режим разработки
Установите `ENVIRONMENT=development` для:
- Подробного логирования SQL запросов
- Отладочного режима Telegram API
- Дополнительной информации в логах

## 🤝 Вклад в проект

1. Форкните репозиторий
2. Создайте ветку для новой функции
3. Внесите изменения и добавьте тесты
4. Отправьте Pull Request

## 📝 Лицензия

MIT License - смотрите файл LICENSE для деталей.

## 🆘 Поддержка

Если у вас есть вопросы или проблемы:

1. Проверьте, что токен бота корректный
2. Убедитесь, что все зависимости установлены
3. Проверьте логи на наличие ошибок
4. Создайте Issue в репозитории

---

**Удачи в разработке! 🚀**