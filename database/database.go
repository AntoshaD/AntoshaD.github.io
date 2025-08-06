package database

import (
	"fmt"
	"log"
	"telegram-bot/config"
	"telegram-bot/models"

	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// DB глобальная переменная для доступа к базе данных
var DB *gorm.DB

// Connect подключается к базе данных и выполняет миграции
func Connect(cfg *config.Config) error {
	var err error
	var dialector gorm.Dialector

	// Выбираем драйвер базы данных
	switch cfg.Database.Type {
	case "postgres":
		dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%d sslmode=disable TimeZone=UTC",
			cfg.Database.Host,
			cfg.Database.User,
			cfg.Database.Password,
			cfg.Database.Name,
			cfg.Database.Port,
		)
		dialector = postgres.Open(dsn)
	case "sqlite":
		dialector = sqlite.Open(cfg.Database.Name + ".db")
	default:
		return fmt.Errorf("неподдерживаемый тип базы данных: %s", cfg.Database.Type)
	}

	// Настраиваем логирование
	var logLevel logger.LogLevel
	if cfg.Environment == "development" {
		logLevel = logger.Info
	} else {
		logLevel = logger.Error
	}

	// Подключаемся к базе данных
	DB, err = gorm.Open(dialector, &gorm.Config{
		Logger: logger.Default.LogMode(logLevel),
	})
	if err != nil {
		return fmt.Errorf("не удалось подключиться к базе данных: %w", err)
	}

	log.Println("✅ Подключение к базе данных установлено")

	// Выполняем миграции
	if err := migrate(); err != nil {
		return fmt.Errorf("ошибка миграции: %w", err)
	}

	return nil
}

// migrate выполняет автоматические миграции для всех моделей
func migrate() error {
	log.Println("🔄 Выполняем миграции...")
	
	err := DB.AutoMigrate(
		&models.User{},
		&models.Message{},
	)
	
	if err != nil {
		return err
	}
	
	log.Println("✅ Миграции выполнены успешно")
	return nil
}

// Close закрывает соединение с базой данных
func Close() error {
	if DB != nil {
		sqlDB, err := DB.DB()
		if err != nil {
			return err
		}
		return sqlDB.Close()
	}
	return nil
}