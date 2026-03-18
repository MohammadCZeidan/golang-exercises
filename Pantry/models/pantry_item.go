package models

type PantryItem struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Category string `json:"category"`
	Quantity int    `json:"quantity"`
	Unit     string `json:"unit"`
}

type PantrySummary struct {
	PantryItem
	CaloriesPerUnit int    `json:"caloriesPerUnit"`
	Source          string `json:"source"`
}
