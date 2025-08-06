package routes

import (
	"net/http"
	"ticketing-system/handlers"
	"ticketing-system/middleware"

	"github.com/gorilla/mux"
)

func SetupRoutes() *mux.Router {
	r := mux.NewRouter()

	// Public Route
	r.HandleFunc("/login", handlers.Login).Methods("POST")

	// Protected Route
	r.Handle("/terminals", middleware.JWTAuth(http.HandlerFunc(handlers.CreateTerminal))).Methods("POST")

	return r
}
