package clients

import "strings"

type NutritionClient interface {
	GetCaloriesPerUnit(itemName string) (int, string)
}

type MockNutritionClient struct{}

func NewMockNutritionClient() *MockNutritionClient {
	return &MockNutritionClient{}
}

func (c *MockNutritionClient) GetCaloriesPerUnit(itemName string) (int, string) {
	switch strings.ToLower(itemName) {
	case "rice":
		return 360, "mock-nutrition-api"
	case "olive oil":
		return 119, "mock-nutrition-api"
	case "beans":
		return 347, "mock-nutrition-api"
	default:
		return 0, "mock-nutrition-api"
	}
}
