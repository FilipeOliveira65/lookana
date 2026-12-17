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
)

func PingService(dnsToConsult []string) map[string]string {
	dnsCurrentStatus := make(map[string]string)

	var counter int = 0

	for counter < len(dnsToConsult) {
		var dnsToAnalyse = dnsToConsult[counter]

		fmt.Println(dnsToAnalyse)

		var dnsConsultResult = monitor.PingMonitor(dnsToAnalyse)

		dnsCurrentStatus[dnsConsultResult.ServiceName] = dnsConsultResult.ServiceStatus

		fmt.Println(dnsCurrentStatus)

		counter += 1
	}

	return dnsCurrentStatus
}

func CreateService(db *gorm.DB, w http.ResponseWriter, r *http.Request) {
	var newService models.Services
	var receivedDns string

	err := json.NewDecoder(r.Body).Decode(&newService)

	if err != nil {
		http.Error(w, "Invalid JSON.", http.StatusBadRequest)
	}

	receivedDns = newService.Dns

	serviceCurrentStatus := PingService([]string{receivedDns})

	newService.Status = serviceCurrentStatus[newService.Dns]

	err = database.CreateNewService(db, newService)

	if err != nil {
		log.Fatal("Error while trying to register the service into database.")
	}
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
