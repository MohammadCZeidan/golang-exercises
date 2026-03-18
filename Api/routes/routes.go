package routes

import (
	"net/http"

	"hi/Api/controllers"
)

func SetupRoutes(userController *controllers.UserController) {
	http.HandleFunc("/users", userController.GetUsers)
	http.HandleFunc("/users/", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			userController.GetUser(w, r)
		case http.MethodPut:
			userController.UpdateUser(w, r)
		case http.MethodDelete:
			userController.DeleteUser(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})
	http.HandleFunc("/users/create", userController.CreateUser)
}
