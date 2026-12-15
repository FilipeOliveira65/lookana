package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/FilipeOliveira65/lookana/internal/database"
	"github.com/FilipeOliveira65/lookana/internal/models"
	"github.com/FilipeOliveira65/lookana/internal/monitor"
	"gorm.io/gorm"
	// "github.com/FilipeOliveira65/lookana/internal/database"
	// "github.com/FilipeOliveira65/lookana/internal"
)

func CreateService(db *gorm.DB, w http.ResponseWriter, r *http.Request) {
	var newService models.Services

	err := json.NewDecoder(r.Body).Decode(&newService)

	if err != nil {
		http.Error(w, "Invalid JSON.", http.StatusBadRequest)
	}

	fmt.Println(newService)

	err = database.CreateNewService(db, newService)

	if err != nil {
		log.Fatal("Error while trying to register the service into database.")
	}

	fmt.Println("Reached here")
}

func GetServicesList(db *gorm.DB, w http.ResponseWriter, r *http.Request) {
	var servicesList []models.ServiceReturn

	fmt.Println("GetServicesList reached")

	result, err := database.GetAllServices(db)

	fmt.Println("Result from the database reached")

	if err != nil {
		fmt.Println("Error while trying get services into the database")
	}

	servicesList = result

	w.Header().Set("Content-Type", "application/json")

	err = json.NewEncoder(w).Encode(servicesList)

	fmt.Println("result")
}

func PingService(w http.ResponseWriter, r *http.Request) {
	dnsList := []string{
		"google.com", "facebook.com", "spaces.live.com",
	}

	var counter int = 0

	for counter < len(dnsList) {
		var dnsToAnalyse = dnsList[counter]

		var dnsConsultResult = monitor.PingMonitor(dnsToAnalyse)

		fmt.Printf("Service name: %s\nService status: %s\n------------\n", dnsConsultResult.ServiceName, dnsConsultResult.ServiceStatus)

		counter += 1
	}
}
