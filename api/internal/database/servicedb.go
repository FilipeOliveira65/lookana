package database 

import (
    "gorm.io/gorm" 

	"github.com/FilipeOliveira65/lookana/internal/models"
)

func CreateNewService (db *gorm.DB, newService models.NewService) error {
	newServiceData := models.ServiceData{
		ServiceName: newService.ServiceName,
		ServiceDns: newService.ServiceDns,
	}

	query := db.Create(&newServiceData)

	return query.Error
}	
