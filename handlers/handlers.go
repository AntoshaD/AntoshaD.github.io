package handlers

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"telegram-bot/database"
	"telegram-bot/models"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

// BotHandlers содержит все обработчики для бота
type BotHandlers struct {
	bot *tgbotapi.BotAPI
}

// NewBotHandlers создает новый экземпляр обработчиков
func NewBotHandlers(bot *tgbotapi.BotAPI) *BotHandlers {
	return &BotHandlers{bot: bot}
}

// HandleUpdate обрабатывает входящие обновления
func (h *BotHandlers) HandleUpdate(update tgbotapi.Update) {
	if update.Message == nil {
		return
	}

	// Сохраняем пользователя в базу данных
	user := h.saveUser(update.Message.From)
	
	// Сохраняем сообщение
	h.saveMessage(user.ID, update.Message)

	// Обрабатываем команды
	if update.Message.IsCommand() {
		h.handleCommand(update.Message)
	} else {
		h.handleMessage(update.Message)
	}
}

// handleCommand обрабатывает команды бота
func (h *BotHandlers) handleCommand(message *tgbotapi.Message) {
	switch message.Command() {
	case "start":
		h.handleStart(message)
	case "help":
		h.handleHelp(message)
	case "info":
		h.handleInfo(message)
	case "stats":
		h.handleStats(message)
	default:
		h.sendMessage(message.Chat.ID, "❌ Неизвестная команда. Используйте /help для просмотра доступных команд.")
	}
}

// handleStart обрабатывает команду /start
func (h *BotHandlers) handleStart(message *tgbotapi.Message) {
	userName := message.From.FirstName
	if userName == "" {
		userName = "друг"
	}

	text := fmt.Sprintf(`🎉 Привет, %s!

Добро пожаловать в наш Telegram бот!

🤖 Что я умею:
• Отвечать на ваши сообщения
• Показывать статистику
• Сохранять данные в базу

📋 Доступные команды:
/help - Показать помощь
/info - Информация о боте
/stats - Ваша статистика

Просто напишите мне что-нибудь! 💬`, userName)

	h.sendMessage(message.Chat.ID, text)
}

// handleHelp обрабатывает команду /help
func (h *BotHandlers) handleHelp(message *tgbotapi.Message) {
	text := `📋 Доступные команды:

/start - Начать работу с ботом
/help - Показать это сообщение
/info - Информация о боте и системе
/stats - Ваша статистика использования

💡 Вы также можете просто писать мне сообщения, и я буду отвечать!

🔧 Этот бот создан на Go с использованием:
• go-telegram-bot-api
• GORM (база данных)
• Готов к масштабированию!`

	h.sendMessage(message.Chat.ID, text)
}

// handleInfo обрабатывает команду /info
func (h *BotHandlers) handleInfo(message *tgbotapi.Message) {
	// Получаем статистику из базы данных
	var userCount int64
	var messageCount int64
	
	database.DB.Model(&models.User{}).Count(&userCount)
	database.DB.Model(&models.Message{}).Count(&messageCount)

	text := fmt.Sprintf(`ℹ️ Информация о боте:

🤖 Версия: 1.0.0
💾 База данных: Подключена
👥 Всего пользователей: %d
💬 Всего сообщений: %d
⏰ Время запуска: %s

🛠️ Технологии:
• Язык: Go
• Фреймворк: go-telegram-bot-api
• База данных: GORM
• Архитектура: Готова к API

🚀 Возможности расширения:
• REST API для мобильного приложения
• Веб-интерфейс
• Интеграция с внешними сервисами`, 
		userCount, 
		messageCount, 
		time.Now().Format("15:04:05 02.01.2006"))

	h.sendMessage(message.Chat.ID, text)
}

// handleStats обрабатывает команду /stats
func (h *BotHandlers) handleStats(message *tgbotapi.Message) {
	// Получаем статистику пользователя
	var user models.User
	result := database.DB.Where("telegram_id = ?", message.From.ID).First(&user)
	if result.Error != nil {
		h.sendMessage(message.Chat.ID, "❌ Ошибка получения статистики")
		return
	}

	var messageCount int64
	database.DB.Model(&models.Message{}).Where("user_id = ?", user.ID).Count(&messageCount)

	text := fmt.Sprintf(`📊 Ваша статистика:

👤 Имя: %s %s
🆔 Telegram ID: %d
📝 Отправлено сообщений: %d
📅 Дата регистрации: %s
🌐 Язык: %s

🎯 Спасибо за использование бота!`,
		user.FirstName,
		user.LastName,
		user.TelegramID,
		messageCount,
		user.CreatedAt.Format("02.01.2006 15:04"),
		user.LanguageCode)

	h.sendMessage(message.Chat.ID, text)
}

// handleMessage обрабатывает обычные сообщения
func (h *BotHandlers) handleMessage(message *tgbotapi.Message) {
	text := strings.ToLower(message.Text)
	
	var response string
	
	switch {
	case strings.Contains(text, "привет") || strings.Contains(text, "hello"):
		response = "👋 Привет! Как дела?"
	case strings.Contains(text, "как дела"):
		response = "🤖 У меня всё отлично! А у вас?"
	case strings.Contains(text, "спасибо"):
		response = "😊 Пожалуйста! Всегда рад помочь!"
	case strings.Contains(text, "пока") || strings.Contains(text, "bye"):
		response = "👋 До свидания! Возвращайтесь скорее!"
	default:
		response = fmt.Sprintf("💬 Вы написали: \"%s\"\n\n🤔 Я пока простой бот, но скоро научусь большему!", message.Text)
	}
	
	h.sendMessage(message.Chat.ID, response)
}

// saveUser сохраняет или обновляет пользователя в базе данных
func (h *BotHandlers) saveUser(from *tgbotapi.User) *models.User {
	var user models.User
	
	result := database.DB.Where("telegram_id = ?", from.ID).First(&user)
	
	if result.Error != nil {
		// Создаем нового пользователя
		user = models.User{
			TelegramID:   from.ID,
			Username:     from.UserName,
			FirstName:    from.FirstName,
			LastName:     from.LastName,
			LanguageCode: from.LanguageCode,
			IsBot:        from.IsBot,
			IsActive:     true,
		}
		
		if err := database.DB.Create(&user).Error; err != nil {
			log.Printf("Ошибка создания пользователя: %v", err)
		} else {
			log.Printf("👤 Новый пользователь: %s (%d)", user.FirstName, user.TelegramID)
		}
	} else {
		// Обновляем существующего пользователя
		user.Username = from.UserName
		user.FirstName = from.FirstName
		user.LastName = from.LastName
		user.LanguageCode = from.LanguageCode
		user.IsActive = true
		
		database.DB.Save(&user)
	}
	
	return &user
}

// saveMessage сохраняет сообщение в базу данных
func (h *BotHandlers) saveMessage(userID uint, message *tgbotapi.Message) {
	msg := models.Message{
		UserID:    userID,
		MessageID: message.MessageID,
		Text:      message.Text,
		Command:   message.Command(),
	}
	
	if err := database.DB.Create(&msg).Error; err != nil {
		log.Printf("Ошибка сохранения сообщения: %v", err)
	}
}

// sendMessage отправляет сообщение пользователю
func (h *BotHandlers) sendMessage(chatID int64, text string) {
	msg := tgbotapi.NewMessage(chatID, text)
	msg.ParseMode = tgbotapi.ModeHTML
	
	if _, err := h.bot.Send(msg); err != nil {
		log.Printf("Ошибка отправки сообщения: %v", err)
	}
}