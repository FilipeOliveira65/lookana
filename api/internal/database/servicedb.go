package database

import (
	"fmt"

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

	fmt.Println("GetAllServices reached")

	result := db.Model(&models.Services{}).
		Select("id", "name", "dns", "last_time_offline", "last_checked_at").
		Scan(&services)

	fmt.Println("Rows retrieved:", result.RowsAffected)
	fmt.Println("Database error:", result.Error)
	fmt.Printf("Services: %+v\n", services)

	return services, nil
}
