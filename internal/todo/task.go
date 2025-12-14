package todo

import (
	"time"
)

type Task struct {
	ID          int
	Description string
	CreatedAt   time.Time
	IsCompleted bool
	IsDeleted   bool
}

type TaskUpdate struct {
	Description string
	IsCompleted bool
	IsDeleted   bool
}
