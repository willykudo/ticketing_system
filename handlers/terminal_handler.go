package handlers

import (
	"encoding/json"
	"net/http"
	"ticketing-system/config"
	"ticketing-system/models"
)

func CreateTerminal(w http.ResponseWriter, r *http.Request) {
	var terminal models.Terminal
	if err := json.NewDecoder(r.Body).Decode(&terminal); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	if err := config.DB.Create(&terminal).Error; err != nil {
		http.Error(w, "Failed to create terminal", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(terminal)
}
