package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"
	"telegram-bot/config"
	"telegram-bot/database"
	"telegram-bot/handlers"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func main() {
	// Загружаем конфигурацию
	cfg := config.Load()
	log.Printf("🚀 Запуск Telegram бота (окружение: %s)", cfg.Environment)

	// Подключаемся к базе данных
	if err := database.Connect(cfg); err != nil {
		log.Fatalf("❌ Ошибка подключения к базе данных: %v", err)
	}
	defer database.Close()

	// Создаем экземпляр бота
	bot, err := tgbotapi.NewBotAPI(cfg.BotToken)
	if err != nil {
		log.Fatalf("❌ Ошибка создания бота: %v", err)
	}

	// Настраиваем режим отладки для разработки
	if cfg.Environment == "development" {
		bot.Debug = true
	}

	log.Printf("✅ Бот авторизован: @%s", bot.Self.UserName)

	// Создаем обработчики
	botHandlers := handlers.NewBotHandlers(bot)

	// Настраиваем получение обновлений
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := bot.GetUpdatesChan(u)

	// Обрабатываем сигналы для корректного завершения
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	log.Println("🤖 Бот запущен и готов к работе!")
	log.Println("📋 Доступные команды:")
	log.Println("   /start - Приветствие")
	log.Println("   /help - Помощь")
	log.Println("   /info - Информация о боте")
	log.Println("   /stats - Статистика пользователя")
	log.Println("💡 Нажмите Ctrl+C для остановки")

	// Основной цикл обработки сообщений
	for {
		select {
		case update := <-updates:
			// Обрабатываем обновление в отдельной горутине
			go botHandlers.HandleUpdate(update)

		case sig := <-sigChan:
			log.Printf("🛑 Получен сигнал %v, завершаем работу...", sig)
			
			// Останавливаем получение обновлений
			bot.StopReceivingUpdates()
			
			log.Println("✅ Бот остановлен")
			return
		}
	}
}