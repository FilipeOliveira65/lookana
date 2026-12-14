package database

import (
	"gorm.io/gorm"

	"github.com/FilipeOliveira65/lookana/internal/models"
)

func CreateNewService(db *gorm.DB, newService models.Services) error {
	newServiceData := models.Services{
		Name: newService.Name,
		Dns:  newService.Dns,
	}

	query := db.Create(&newServiceData)

	return query.Error
}

func GetAllServices(db *gorm.DB) ([]models.ServiceReturn, error) {
	var services []models.ServiceReturn
}
