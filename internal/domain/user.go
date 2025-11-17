package domain

import "github.com/google/uuid"

type User struct {
	UserID   uuid.UUID
	Username string
	TeamID   uuid.UUID
	IsActive bool
}
