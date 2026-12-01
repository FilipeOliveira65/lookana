package database 

import (
	"gorm.io/driver/postgres"
    "gorm.io/gorm" 

	"lookana/api/internal/models"
)

func CreateNewService() (db gorm.DB, name string, dns string) error {
	newService := models.ServiceData{
		ServiceName: name,
		ServiceDns: dns,
	}

	query := db.Create(&newService)

	return query.Error
}	
