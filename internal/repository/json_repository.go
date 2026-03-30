package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"

	"github.com/imart/dogs-api-manager/internal/model"
)

// JSONRepository implements BreedRepository using a JSON file for persistence.
type JSONRepository struct {
	mu       sync.RWMutex
	breeds   model.Breeds
	filePath string
}

// NewJSONRepository creates a repository backed by a JSON file.
// If the file doesn't exist, seedData is used to initialize it.
func NewJSONRepository(filePath string, seedData []byte) (*JSONRepository, error) {
	r := &JSONRepository{
		filePath: filePath,
		breeds:   make(model.Breeds),
	}

	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		// Ensure directory exists
		if err := os.MkdirAll(filepath.Dir(filePath), 0755); err != nil {
			return nil, fmt.Errorf("create data directory: %w", err)
		}
		// Write seed data
		if err := os.WriteFile(filePath, seedData, 0644); err != nil {
			return nil, fmt.Errorf("write seed data: %w", err)
		}
	}

	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("read data file: %w", err)
	}

	if err := json.Unmarshal(data, &r.breeds); err != nil {
		return nil, fmt.Errorf("parse data file: %w", err)
	}

	return r, nil
}

func (r *JSONRepository) GetAll(_ context.Context) (model.Breeds, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	// Return a deep copy to prevent external mutation
	copy := make(model.Breeds, len(r.breeds))
	for k, v := range r.breeds {
		sub := make([]string, len(v))
		for i := range v {
			sub[i] = v[i]
		}
		copy[k] = sub
	}
	return copy, nil
}

func (r *JSONRepository) GetByName(_ context.Context, name string) (model.BreedEntry, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	subs, ok := r.breeds[name]
	if !ok {
		return model.BreedEntry{}, model.ErrBreedNotFound
	}

	subsCopy := make([]string, len(subs))
	copy(subsCopy, subs)

	return model.BreedEntry{Name: name, SubBreeds: subsCopy}, nil
}

func (r *JSONRepository) Create(_ context.Context, entry model.BreedEntry) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.breeds[entry.Name]; ok {
		return model.ErrBreedExists
	}

	subs := make([]string, len(entry.SubBreeds))
	copy(subs, entry.SubBreeds)
	r.breeds[entry.Name] = subs

	return r.persist()
}

func (r *JSONRepository) Update(_ context.Context, entry model.BreedEntry) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.breeds[entry.Name]; !ok {
		return model.ErrBreedNotFound
	}

	subs := make([]string, len(entry.SubBreeds))
	copy(subs, entry.SubBreeds)
	r.breeds[entry.Name] = subs

	return r.persist()
}

func (r *JSONRepository) Delete(_ context.Context, name string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.breeds[name]; !ok {
		return model.ErrBreedNotFound
	}

	delete(r.breeds, name)
	return r.persist()
}

func (r *JSONRepository) Exists(_ context.Context, name string) (bool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	_, ok := r.breeds[name]
	return ok, nil
}

// persist writes the in-memory breeds map to disk atomically.
// Must be called under write lock.
func (r *JSONRepository) persist() error {
	// Sort keys for deterministic output
	keys := make([]string, 0, len(r.breeds))
	for k := range r.breeds {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	ordered := make(model.Breeds, len(r.breeds))
	for _, k := range keys {
		ordered[k] = r.breeds[k]
	}

	data, err := json.MarshalIndent(ordered, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal breeds: %w", err)
	}
	data = append(data, '\n')

	tmpPath := r.filePath + ".tmp"
	if err := os.WriteFile(tmpPath, data, 0644); err != nil {
		return fmt.Errorf("write temp file: %w", err)
	}

	// Atomic rename (on Windows, remove target first)
	_ = os.Remove(r.filePath)
	if err := os.Rename(tmpPath, r.filePath); err != nil {
		// Fallback: direct write
		if err2 := os.WriteFile(r.filePath, data, 0644); err2 != nil {
			return fmt.Errorf("write data file: %w", err2)
		}
	}

	return nil
}
