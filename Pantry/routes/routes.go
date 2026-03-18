package routes

import (
	"net/http"

	"hi/Pantry/controllers"
)

func RegisterPantryRoutes(mux *http.ServeMux, pantryController *controllers.PantryController) {
	mux.HandleFunc("/pantry", pantryController.ListItems)
	mux.HandleFunc("/pantry/create", pantryController.CreateItem)
	mux.HandleFunc("/pantry/", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			pantryController.GetItem(w, r)
		case http.MethodPut:
			pantryController.UpdateItem(w, r)
		case http.MethodDelete:
			pantryController.DeleteItem(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})
}
