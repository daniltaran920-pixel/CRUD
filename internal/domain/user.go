package domain

import "time"

type User struct {
	Id         int64     `json:"id" db:"id"`
	Email      string    `json:"email" db:"email"`
	Name       string    `json:"name" db:"name"`
	Password   string    `json:"-" db:"password"`
	Created_at time.Time `json:"created_at" db:"created_at"`
}
