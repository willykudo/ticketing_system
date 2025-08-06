package main

import (
	"log"
	"net/http"
	"ticketing-system/config"
	"ticketing-system/models"
	"ticketing-system/routes"
)

func main() {
	config.ConnectDB()
	config.DB.AutoMigrate(&models.Admin{}, &models.Terminal{})

	r := routes.SetupRoutes()

	log.Println("Server running at :8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}
