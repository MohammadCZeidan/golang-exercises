package main

import (
	"fmt"
	"log"
	"net/http"

	"hi/Pantry/clients"
	"hi/Pantry/controllers"
	"hi/Pantry/repositories"
	"hi/Pantry/routes"
	"hi/Pantry/services"
)

func main() {
	pantryRepository := repositories.NewInMemoryPantryRepository()
	nutritionClient := clients.NewMockNutritionClient()
	pantryService := services.NewPantryService(pantryRepository, nutritionClient)
	pantryController := controllers.NewPantryController(pantryService)

	mux := http.NewServeMux()
	routes.RegisterPantryRoutes(mux, pantryController)

	fmt.Println("Pantry server starting on :8081")
	log.Fatal(http.ListenAndServe(":8081", mux))
}
