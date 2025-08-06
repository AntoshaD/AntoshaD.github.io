package models

import (
	"time"

	"gorm.io/gorm"
)

// User представляет пользователя Telegram бота
type User struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	TelegramID  int64     `gorm:"uniqueIndex;not null" json:"telegram_id"`
	Username    string    `gorm:"index" json:"username"`
	FirstName   string    `json:"first_name"`
	LastName    string    `json:"last_name"`
	LanguageCode string   `json:"language_code"`
	IsBot       bool      `json:"is_bot"`
	IsActive    bool      `gorm:"default:true" json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

// TableName возвращает имя таблицы для модели User
func (User) TableName() string {
	return "users"
}

// Message представляет сообщение от пользователя
type Message struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	UserID     uint      `gorm:"not null;index" json:"user_id"`
	User       User      `gorm:"foreignKey:UserID" json:"user"`
	MessageID  int       `json:"message_id"`
	Text       string    `json:"text"`
	Command    string    `json:"command"`
	CreatedAt  time.Time `json:"created_at"`
}

// TableName возвращает имя таблицы для модели Message
func (Message) TableName() string {
	return "messages"
}