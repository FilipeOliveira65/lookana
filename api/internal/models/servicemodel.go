package models

import (
	"time"

	"gorm.io/gorm"
)

type Services struct {
	gorm.Model
	Name                   string
	Dns                    string
	Status                 string
	ConsultFrenquencyInMin *uint
	LastTimeOffline        *time.Time
	LastCheckedAt          *time.Time
}

type ServiceReturn struct {
	Name            string     `json:"name"`
	Dns             string     `json:"dns"`
	LastTimeOffline *time.Time `json:"last_time_offline"`
	LastCheckedAt   *time.Time `json:"Last_checked_at"`
}

type NewService struct {
	Name string `json:"name"`
	Dns  string `json:"dns"`
}
