package models

import (
	"time"
)

type ServiceData struct {
	ID uint 
	Name string
	DNS string
	CreatedAt time.Time
	LastCheckedAt *time.Time
}