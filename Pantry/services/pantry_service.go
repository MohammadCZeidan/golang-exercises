package services

import (
	"errors"
	"strings"

	"hi/Pantry/clients"
	"hi/Pantry/models"
	"hi/Pantry/repositories"
)

type PantryService struct {
	repository      repositories.PantryRepository
	nutritionClient clients.NutritionClient
}

func NewPantryService(repository repositories.PantryRepository, nutritionClient clients.NutritionClient) *PantryService {
	return &PantryService{
		repository:      repository,
		nutritionClient: nutritionClient,
	}
}

func (s *PantryService) ListItems() []models.PantrySummary {
	items := s.repository.List()
	summaries := make([]models.PantrySummary, 0, len(items))

	for _, item := range items {
		calories, source := s.nutritionClient.GetCaloriesPerUnit(item.Name)
		summaries = append(summaries, models.PantrySummary{
			PantryItem:      item,
			CaloriesPerUnit: calories,
			Source:          source,
		})
	}

	return summaries
}

func (s *PantryService) GetItem(id int) (models.PantrySummary, error) {
	item, err := s.repository.GetByID(id)
	if err != nil {
		return models.PantrySummary{}, err
	}

	calories, source := s.nutritionClient.GetCaloriesPerUnit(item.Name)
	return models.PantrySummary{
		PantryItem:      item,
		CaloriesPerUnit: calories,
		Source:          source,
	}, nil
}

func (s *PantryService) CreateItem(item models.PantryItem) (models.PantryItem, error) {
	if err := validateItem(item); err != nil {
		return models.PantryItem{}, err
	}

	item.Name = strings.TrimSpace(item.Name)
	item.Category = strings.TrimSpace(item.Category)
	item.Unit = strings.TrimSpace(item.Unit)

	return s.repository.Create(item), nil
}

func (s *PantryService) UpdateItem(id int, item models.PantryItem) (models.PantryItem, error) {
	if err := validateItem(item); err != nil {
		return models.PantryItem{}, err
	}

	item.Name = strings.TrimSpace(item.Name)
	item.Category = strings.TrimSpace(item.Category)
	item.Unit = strings.TrimSpace(item.Unit)

	return s.repository.Update(id, item)
}

func (s *PantryService) DeleteItem(id int) error {
	return s.repository.Delete(id)
}

func validateItem(item models.PantryItem) error {
	if strings.TrimSpace(item.Name) == "" {
		return errors.New("name is required")
	}
	if strings.TrimSpace(item.Category) == "" {
		return errors.New("category is required")
	}
	if item.Quantity <= 0 {
		return errors.New("quantity must be greater than zero")
	}
	if strings.TrimSpace(item.Unit) == "" {
		return errors.New("unit is required")
	}
	return nil
}
