package models

import (
	"time"

	"go.laravel.com/model"
)

type Photo struct {
	model.Model

	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	SHA256    string    `json:"sha256" db:"sha256"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
