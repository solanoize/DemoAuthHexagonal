package domain

import (
	"database/sql"
	"time"
)

type User struct {
	ID        uint
	Username  string
	Email     string
	Password  string
	FirstName string
	LastName  string
	IsActive  bool
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt sql.NullTime
}

type UserFilter struct {
	Email    string
	Username string
	IsActive *bool
}
