package models

import (
	"time"
	"gorm.io/gorm"
)

type User struct {
    ID         int64     `json:"id" gorm:"primaryKey"`
    Username   string    `json:"username" gorm:"size:50;uniqueIndex;not null"`
    Password   string    `json:"-" gorm:"not null"`
    Email      string    `json:"email"`
    Phone      string    `json:"phone"`
    Avatar     string    `json:"avatar"`
    Role       string    `json:"role" gorm:"default:'user'"`
    Status     string    `json:"status" gorm:"default:'active'"`
    LastLoginAt *time.Time `json:"last_login_at"`
    CreatedAt  time.Time `json:"created_at"`
    UpdatedAt  time.Time `json:"updated_at"`
    DeletedAt  gorm.DeletedAt `json:"-" gorm:"index"`

	// 关联
	Chatbots     []Chatbot      `json:"chatbots,omitempty" gorm:"foreignKey:CreatedBy"`
	ChatSessions []ChatSession  `json:"chat_sessions,omitempty" gorm:"foreignKey:UserID"`
	ChatMessages []ChatMessage  `json:"chat_messages,omitempty" gorm:"foreignKey:UserID"`
	UsageLogs    []ChatbotUsageLog `json:"usage_logs,omitempty" gorm:"foreignKey:UserID"`
	Statistics   []ChatStatistics `json:"statistics,omitempty" gorm:"foreignKey:UserID"`
}

type Chatbot struct {
    ID           int64     `json:"id" gorm:"primaryKey"`
	Name         string    `json:"name" gorm:"not null"`
	Description  string    `json:"description"`
	Avatar       string    `json:"avatar"`
	Model        string    `json:"model"`
	APIKey       string    `json:"api_key"`
	APIURL       string    `json:"api_url"`
	SystemPrompt string    `json:"system_prompt"`
	Temperature  float64   `json:"temperature" gorm:"default:0.7"`
	MaxTokens    int       `json:"max_tokens" gorm:"default:2000"`
	Status       string    `json:"status" gorm:"default:'active'"`
    CreatedBy    int64     `json:"created_by"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `json:"-" gorm:"index"`

	// 关联
	Creator        User               `json:"creator,omitempty" gorm:"foreignKey:CreatedBy"`
	ChatSessions   []ChatSession      `json:"chat_sessions,omitempty" gorm:"foreignKey:ChatbotID"`
	ChatMessages   []ChatMessage      `json:"chat_messages,omitempty" gorm:"foreignKey:ChatbotID"`
	UsageLogs      []ChatbotUsageLog  `json:"usage_logs,omitempty" gorm:"foreignKey:ChatbotID"`
	Statistics     []ChatStatistics   `json:"statistics,omitempty" gorm:"foreignKey:ChatbotID"`
}

type ChatSession struct {
    ID        int64     `json:"id" gorm:"primaryKey"`
    Title     string    `json:"title" gorm:"not null"`
    UserID    int64     `json:"user_id" gorm:"not null"`
    ChatbotID int64     `json:"chatbot_id" gorm:"not null"`
	Status    string    `json:"status" gorm:"default:'active'"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`

	// 关联
	User        User          `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Chatbot     Chatbot       `json:"chatbot,omitempty" gorm:"foreignKey:ChatbotID"`
	ChatMessages []ChatMessage `json:"chat_messages,omitempty" gorm:"foreignKey:SessionID"`
	UsageLogs   []ChatbotUsageLog `json:"usage_logs,omitempty" gorm:"foreignKey:SessionID"`
}

type ChatMessage struct {
    ID         int64     `json:"id" gorm:"primaryKey"`
    SessionID  int64     `json:"session_id" gorm:"not null"`
    UserID     int64     `json:"user_id" gorm:"not null"`
    ChatbotID  int64     `json:"chatbot_id" gorm:"not null"`
	MessageType string   `json:"message_type" gorm:"not null"` // 'user' or 'bot'
	Content    string    `json:"content" gorm:"type:text;not null"`
	TokensUsed int       `json:"tokens_used" gorm:"default:0"`
	IsRead     bool      `json:"is_read" gorm:"default:false"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `json:"-" gorm:"index"`

	// 关联
	Session     ChatSession       `json:"session,omitempty" gorm:"foreignKey:SessionID"`
	User        User              `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Chatbot     Chatbot           `json:"chatbot,omitempty" gorm:"foreignKey:ChatbotID"`
	UsageLogs   []ChatbotUsageLog `json:"usage_logs,omitempty" gorm:"foreignKey:MessageID"`
}

type ChatbotUsageLog struct {
    ID           int64     `json:"id" gorm:"primaryKey"`
    ChatbotID    int64     `json:"chatbot_id" gorm:"not null"`
    UserID       int64     `json:"user_id" gorm:"not null"`
    SessionID    *int64    `json:"session_id"`
    MessageID    *int64    `json:"message_id"`
	Action       string    `json:"action" gorm:"not null"`
	Request      string    `json:"request" gorm:"type:text"`
	Response     string    `json:"response" gorm:"type:text"`
	TokensUsed   int       `json:"tokens_used" gorm:"default:0"`
	Cost         float64   `json:"cost" gorm:"type:decimal(10,6);default:0"`
	Status       string    `json:"status" gorm:"default:'success'"`
	ErrorMessage string    `json:"error_message" gorm:"type:text"`
	ResponseTime int       `json:"response_time"` // 毫秒
	IPAddress    string    `json:"ip_address"`
	UserAgent    string    `json:"user_agent" gorm:"type:text"`
	CreatedAt    time.Time `json:"created_at"`

	// 关联
	Chatbot  Chatbot    `json:"chatbot,omitempty" gorm:"foreignKey:ChatbotID"`
	User     User       `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Session  *ChatSession `json:"session,omitempty" gorm:"foreignKey:SessionID"`
	Message  *ChatMessage `json:"message,omitempty" gorm:"foreignKey:MessageID"`
}

type ChatStatistics struct {
    ID            int64     `json:"id" gorm:"primaryKey"`
    UserID        *int64    `json:"user_id"`
    ChatbotID     *int64    `json:"chatbot_id"`
	StatDate      time.Time `json:"stat_date" gorm:"type:date;not null"`
	TotalMessages int       `json:"total_messages" gorm:"default:0"`
	UserMessages  int       `json:"user_messages" gorm:"default:0"`
	BotMessages   int       `json:"bot_messages" gorm:"default:0"`
	TotalTokens   int       `json:"total_tokens" gorm:"default:0"`
	TotalCost     float64   `json:"total_cost" gorm:"type:decimal(10,6);default:0"`
	TotalSessions int       `json:"total_sessions" gorm:"default:0"`
	ActiveSessions int      `json:"active_sessions" gorm:"default:0"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`

	// 关联
	User    *User    `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Chatbot *Chatbot `json:"chatbot,omitempty" gorm:"foreignKey:ChatbotID"`
}

type SystemConfig struct {
    ID          int64     `json:"id" gorm:"primaryKey"`
    ConfigKey   string    `json:"config_key" gorm:"size:191;uniqueIndex;not null"`
    ConfigValue string    `json:"config_value" gorm:"type:text"`
    Description string    `json:"description"`
    CreatedAt   time.Time `json:"created_at"`
    UpdatedAt   time.Time `json:"updated_at"`
}