package main

import (
	"github.com/FilipeOliveira65/lookana/internal/database"
	"github.com/FilipeOliveira65/lookana/internal/handlers"
	"github.com/rs/cors"

	// "github.com/rs/cors"

	"log"
	"net/http"
)

func main() {
	mux := http.NewServeMux()
	db, err := database.Connect()
	if err != nil {
		log.Fatal("Error while trying to connect to the database.")
	}

	mux.HandleFunc("/create-service", func(w http.ResponseWriter, r *http.Request) {
		handlers.CreateService(db, w, r)
	})
	mux.HandleFunc("/get-services", func(w http.ResponseWriter, r *http.Request) {
		handlers.GetServicesList(db, w, r)
	})
	// mux.HandleFunc("/check-service", handlers.PingService)

	c := cors.New(cors.Options{
		AllowedOrigins: []string{
			"http://localhost:4200",
		},
		AllowedMethods: []string{
			http.MethodGet,
			http.MethodPost,
			http.MethodPut,
			http.MethodDelete,
			http.MethodOptions,
		},
		AllowedHeaders: []string{
			"Content-Type",
			"Authorization",
		},
		AllowCredentials: true,
	})

	handler := c.Handler(mux)

	log.Println("Server running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", handler))
}
