package storage

import "cortex/internal/models"

// MemoryStore is an in-memory task store for development and testing.
type MemoryStore struct {
	tasks map[string]*models.Task
}

// NewMemoryStore creates a new in-memory store.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		tasks: make(map[string]*models.Task),
	}
}

// Create adds a new task to the store.
func (m *MemoryStore) Create(task *models.Task) error {
	// TODO: implement
	return nil
}

// Get retrieves a task by ID.
func (m *MemoryStore) Get(id string) (*models.Task, error) {
	// TODO: implement
	return nil, nil
}

// Update modifies an existing task.
func (m *MemoryStore) Update(task *models.Task) error {
	// TODO: implement
	return nil
}

// Delete removes a task by ID.
func (m *MemoryStore) Delete(id string) error {
	// TODO: implement
	return nil
}

// List returns all tasks.
func (m *MemoryStore) List() ([]*models.Task, error) {
	// TODO: implement
	return nil, nil
}
