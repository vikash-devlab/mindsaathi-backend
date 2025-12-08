package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Preferences struct {
	Language  string   `bson:"language" json:"language"`
	Topics    []string `bson:"topics" json:"topics"`
	Mood      string   `bson:"mood" json:"mood"`
	Companion string   `bson:"companion,omitempty" json:"companion,omitempty"`
}

type User struct {
	ID         primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Phone      string             `bson:"phone,omitempty" json:"phone,omitempty"`
	Email      string             `bson:"email,omitempty" json:"email,omitempty"`
	CountryID  string             `bson:"country_id,omitempty" json:"country_id,omitempty"` // Default: "+91" for India
	Preferences Preferences       `bson:"preferences" json:"preferences"`
	CreatedAt  time.Time          `bson:"created_at" json:"created_at"`
	LastLogin  time.Time          `bson:"last_login" json:"last_login"`
}

type ChatMessage struct {
	Role string    `bson:"role" json:"role"`
	Text string    `bson:"text" json:"text"`
	TS   time.Time `bson:"ts" json:"ts"`
}

type ChatSession struct {
	ID        string        `bson:"_id,omitempty" json:"id"`
	UserID    string        `bson:"user_id" json:"user_id"`
	Mood      string        `bson:"mood,omitempty" json:"mood,omitempty"` // "happy", "sad", "anxious", "stressed", "calm"
	Messages  []ChatMessage `bson:"messages" json:"messages"`
	IsFlagged bool          `bson:"is_flagged" json:"is_flagged"`
	Feedback  string        `bson:"feedback,omitempty" json:"feedback,omitempty"` // "better", "same", "worse"
	CreatedAt time.Time     `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time     `bson:"updated_at" json:"updated_at"`
}

type SessionFeedback struct {
	Mood string `json:"mood" binding:"required"` // "better", "same", "worse"
}

