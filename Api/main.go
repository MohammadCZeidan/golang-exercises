package main

import (
	"fmt"
	"log"
	"net/http"

	"hi/Api/controllers"
	"hi/Api/models"
	"hi/Api/routes"
)

func main() {
	userModel := models.NewUserModel()
	userController := controllers.NewUserController(userModel)
	routes.SetupRoutes(userController)

	fmt.Println("Server starting on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
