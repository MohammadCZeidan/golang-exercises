package repositories

import (
	"errors"
	"sync"

	"hi/Pantry/models"
)

type PantryRepository interface {
	List() []models.PantryItem
	GetByID(id int) (models.PantryItem, error)
	Create(item models.PantryItem) models.PantryItem
	Update(id int, item models.PantryItem) (models.PantryItem, error)
	Delete(id int) error
}

type InMemoryPantryRepository struct {
	items  map[int]models.PantryItem
	nextID int
	mu     sync.RWMutex
}

func NewInMemoryPantryRepository() *InMemoryPantryRepository {
	repo := &InMemoryPantryRepository{
		items:  make(map[int]models.PantryItem),
		nextID: 3,
	}

	repo.items[1] = models.PantryItem{ID: 1, Name: "Rice", Category: "grains", Quantity: 2, Unit: "kg"}
	repo.items[2] = models.PantryItem{ID: 2, Name: "Olive Oil", Category: "essentials", Quantity: 1, Unit: "bottle"}

	return repo
}

func (r *InMemoryPantryRepository) List() []models.PantryItem {
	r.mu.RLock()
	defer r.mu.RUnlock()

	items := make([]models.PantryItem, 0, len(r.items))
	for _, item := range r.items {
		items = append(items, item)
	}
	return items
}

func (r *InMemoryPantryRepository) GetByID(id int) (models.PantryItem, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	item, exists := r.items[id]
	if !exists {
		return models.PantryItem{}, errors.New("pantry item not found")
	}
	return item, nil
}

func (r *InMemoryPantryRepository) Create(item models.PantryItem) models.PantryItem {
	r.mu.Lock()
	defer r.mu.Unlock()

	item.ID = r.nextID
	r.items[item.ID] = item
	r.nextID++
	return item
}

func (r *InMemoryPantryRepository) Update(id int, item models.PantryItem) (models.PantryItem, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.items[id]; !exists {
		return models.PantryItem{}, errors.New("pantry item not found")
	}

	item.ID = id
	r.items[id] = item
	return item, nil
}

func (r *InMemoryPantryRepository) Delete(id int) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.items[id]; !exists {
		return errors.New("pantry item not found")
	}

	delete(r.items, id)
	return nil
}
