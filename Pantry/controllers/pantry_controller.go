package controllers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"hi/Pantry/models"
	"hi/Pantry/services"
)

type PantryController struct {
	service *services.PantryService
}

func NewPantryController(service *services.PantryService) *PantryController {
	return &PantryController{service: service}
}

func (c *PantryController) ListItems(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	writeJSON(w, http.StatusOK, c.service.ListItems())
}

func (c *PantryController) GetItem(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	id, err := parseID(r.URL.Path, "/pantry/")
	if err != nil {
		http.Error(w, "invalid pantry item ID", http.StatusBadRequest)
		return
	}

	item, err := c.service.GetItem(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	writeJSON(w, http.StatusOK, item)
}

func (c *PantryController) CreateItem(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var item models.PantryItem
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	createdItem, err := c.service.CreateItem(item)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	writeJSON(w, http.StatusCreated, createdItem)
}

func (c *PantryController) UpdateItem(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	id, err := parseID(r.URL.Path, "/pantry/")
	if err != nil {
		http.Error(w, "invalid pantry item ID", http.StatusBadRequest)
		return
	}

	var item models.PantryItem
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	updatedItem, err := c.service.UpdateItem(id, item)
	if err != nil {
		status := http.StatusBadRequest
		if strings.Contains(err.Error(), "not found") {
			status = http.StatusNotFound
		}
		http.Error(w, err.Error(), status)
		return
	}

	writeJSON(w, http.StatusOK, updatedItem)
}

func (c *PantryController) DeleteItem(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	id, err := parseID(r.URL.Path, "/pantry/")
	if err != nil {
		http.Error(w, "invalid pantry item ID", http.StatusBadRequest)
		return
	}

	if err := c.service.DeleteItem(id); err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func parseID(path, prefix string) (int, error) {
	idPart := strings.TrimPrefix(path, prefix)
	return strconv.Atoi(idPart)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
