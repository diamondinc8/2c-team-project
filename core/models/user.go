package models

import "time"

type User struct {
	ID             int64
	Username       string
	Email          *string
	HashedPassword *string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}
