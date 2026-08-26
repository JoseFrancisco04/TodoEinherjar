package model

import "time"

type Todo struct {
	ID        string
	Title     string
	Done      bool
	Content   string
	CreatedAt time.Time
	UpdateAt  time.Time
	UserID       string
}
