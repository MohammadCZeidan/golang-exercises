package models

import (
	"errors"
	"sync"
)

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Age  int    `json:"age"`
}

type UserModel struct {
	users  map[int]User
	mu     sync.RWMutex
	nextID int
}

func NewUserModel() *UserModel {
	model := &UserModel{
		users:  make(map[int]User),
		nextID: 3,
	}
	// Add initial users
	model.users[1] = User{ID: 1, Name: "Alice", Age: 25}
	model.users[2] = User{ID: 2, Name: "Bob", Age: 30}
	return model
}

func (m *UserModel) GetAll() []User {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var users []User
	for _, user := range m.users {
		users = append(users, user)
	}
	return users
}

func (m *UserModel) GetByID(id int) (User, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	user, exists := m.users[id]
	if !exists {
		return User{}, errors.New("user not found")
	}
	return user, nil
}

func (m *UserModel) Create(user User) User {
	m.mu.Lock()
	defer m.mu.Unlock()
	user.ID = m.nextID
	m.users[m.nextID] = user
	m.nextID++
	return user
}

func (m *UserModel) Update(id int, updatedUser User) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.users[id]; !exists {
		return errors.New("user not found")
	}
	updatedUser.ID = id
	m.users[id] = updatedUser
	return nil
}

func (m *UserModel) Delete(id int) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.users[id]; !exists {
		return errors.New("user not found")
	}
	delete(m.users, id)
	return nil
}
