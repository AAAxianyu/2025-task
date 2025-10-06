package models

import (
	"time"

	"gorm.io/gorm"
)

// User 用户模型
type User struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	Username  string         `json:"username" gorm:"uniqueIndex;not null"`
	Email     string         `json:"email" gorm:"uniqueIndex;not null"`
	Password  string         `json:"-" gorm:"not null"`
	Role      string         `json:"role" gorm:"default:'user'"`
	Level     int            `json:"level" gorm:"default:1"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`

	// 关联
	Conversations []Conversation `json:"conversations,omitempty"`
	Teams         []TeamMember   `json:"teams,omitempty"`
	Tags          []Tag          `json:"tags,omitempty"`
	Favorites     []Favorite     `json:"favorites,omitempty"`
	Documents     []Document     `json:"documents,omitempty"`
}

// Team 团队模型
type Team struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	Name      string         `json:"name" gorm:"not null"`
	OwnerID   uint           `json:"owner_id" gorm:"not null"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`

	// 关联
	Owner     User         `json:"owner,omitempty" gorm:"foreignKey:OwnerID"`
	Members   []TeamMember `json:"members,omitempty"`
	Documents []Document   `json:"documents,omitempty"`
}

// TeamMember 团队成员模型
type TeamMember struct {
	ID     uint   `json:"id" gorm:"primaryKey"`
	TeamID uint   `json:"team_id" gorm:"not null"`
	UserID uint   `json:"user_id" gorm:"not null"`
	Role   string `json:"role" gorm:"default:'member'"`

	// 关联
	Team Team `json:"team,omitempty" gorm:"foreignKey:TeamID"`
	User User `json:"user,omitempty" gorm:"foreignKey:UserID"`
}

// Conversation 对话模型
type Conversation struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	UserID    uint           `json:"user_id" gorm:"not null"`
	TeamID    *uint          `json:"team_id,omitempty"`
	Title     string         `json:"title"`
	Model     string         `json:"model" gorm:"default:'doubao-pro-4k'"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`

	// 关联
	User     User      `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Team     *Team     `json:"team,omitempty" gorm:"foreignKey:TeamID"`
	Messages []Message `json:"messages,omitempty"`
}

// Message 消息模型
type Message struct {
	ID             uint           `json:"id" gorm:"primaryKey"`
	ConversationID uint           `json:"conversation_id" gorm:"not null"`
	Role           string         `json:"role" gorm:"not null"` // user, assistant, system
	Content        string         `json:"content" gorm:"type:text"`
	TokenCount     int            `json:"token_count" gorm:"default:0"`
	Model          string         `json:"model"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `json:"-" gorm:"index"`

	// 关联
	Conversation Conversation `json:"conversation,omitempty" gorm:"foreignKey:ConversationID"`
	Tags         []Tag        `json:"tags,omitempty" gorm:"many2many:message_tags"`
	Favorites    []Favorite   `json:"favorites,omitempty"`
}

// Tag 标签模型
type Tag struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	UserID    uint           `json:"user_id" gorm:"not null"`
	Name      string         `json:"name" gorm:"not null"`
	Color     string         `json:"color" gorm:"default:'#1890ff'"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`

	// 关联
	User     User      `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Messages []Message `json:"messages,omitempty" gorm:"many2many:message_tags"`
}

// MessageTag 消息标签关联模型
type MessageTag struct {
	MessageID uint `json:"message_id" gorm:"primaryKey"`
	TagID     uint `json:"tag_id" gorm:"primaryKey"`
}

// Favorite 收藏模型
type Favorite struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	UserID    uint           `json:"user_id" gorm:"not null"`
	MessageID uint           `json:"message_id" gorm:"not null"`
	CreatedAt time.Time      `json:"created_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`

	// 关联
	User    User    `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Message Message `json:"message,omitempty" gorm:"foreignKey:MessageID"`
}

// Document 文档模型
type Document struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	UserID    uint           `json:"user_id" gorm:"not null"`
	TeamID    *uint          `json:"team_id,omitempty"`
	Title     string         `json:"title" gorm:"not null"`
	FileURL   string         `json:"file_url" gorm:"not null"`
	FileType  string         `json:"file_type" gorm:"not null"`
	FileSize  int64          `json:"file_size"`
	Status    string         `json:"status" gorm:"default:'processing'"` // processing, completed, failed
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`

	// 关联
	User    User             `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Team    *Team            `json:"team,omitempty" gorm:"foreignKey:TeamID"`
	Vectors []DocumentVector `json:"vectors,omitempty"`
}

// DocumentVector 文档向量模型
type DocumentVector struct {
	ID         uint      `json:"id" gorm:"primaryKey"`
	DocumentID uint      `json:"document_id" gorm:"not null"`
	Vector     []float32 `json:"vector" gorm:"type:float8[]"` // 使用float数组存储向量
	Chunk      string    `json:"chunk" gorm:"type:text"`
	ChunkIndex int       `json:"chunk_index"`

	// 关联
	Document Document `json:"document,omitempty" gorm:"foreignKey:DocumentID"`
}

// PromptTemplate 提示词模板模型
type PromptTemplate struct {
	ID          uint           `json:"id" gorm:"primaryKey"`
	Name        string         `json:"name" gorm:"not null"`
	Description string         `json:"description"`
	Content     string         `json:"content" gorm:"type:text"`
	Category    string         `json:"category"`
	IsPublic    bool           `json:"is_public" gorm:"default:false"`
	UserID      *uint          `json:"user_id,omitempty"`
	UsageCount  int            `json:"usage_count" gorm:"default:0"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`

	// 关联
	User *User `json:"user,omitempty" gorm:"foreignKey:UserID"`
}

// UsageLog 使用日志模型
type UsageLog struct {
	ID             uint      `json:"id" gorm:"primaryKey"`
	UserID         uint      `json:"user_id" gorm:"not null"`
	ConversationID *uint     `json:"conversation_id,omitempty"`
	Model          string    `json:"model" gorm:"not null"`
	InputTokens    int       `json:"input_tokens"`
	OutputTokens   int       `json:"output_tokens"`
	TotalTokens    int       `json:"total_tokens"`
	Cost           float64   `json:"cost"`
	Duration       int       `json:"duration"` // 毫秒
	Status         string    `json:"status"`   // success, error
	ErrorMessage   string    `json:"error_message"`
	CreatedAt      time.Time `json:"created_at"`

	// 关联
	User         User          `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Conversation *Conversation `json:"conversation,omitempty" gorm:"foreignKey:ConversationID"`
}
