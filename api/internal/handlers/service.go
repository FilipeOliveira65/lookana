package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"log"

	"github.com/FilipeOliveira65/lookana/internal/database"
	"github.com/FilipeOliveira65/lookana/internal/monitor"
	"github.com/FilipeOliveira65/lookana/internal/models"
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
