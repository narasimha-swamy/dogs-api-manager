package repository

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/imart/dogs-api-manager/internal/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var seedData = []byte(`{"labrador":[],"poodle":["miniature","standard","toy"]}`)

func setupRepo(t *testing.T) (*JSONRepository, string) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "dogs.json")
	repo, err := NewJSONRepository(path, seedData)
	require.NoError(t, err)
	return repo, path
}

func TestNewJSONRepository_CreatesSeedFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "data", "dogs.json")

	repo, err := NewJSONRepository(path, seedData)
	require.NoError(t, err)

	breeds, err := repo.GetAll(context.Background())
	require.NoError(t, err)
	assert.Len(t, breeds, 2)
	assert.Contains(t, breeds, "labrador")
	assert.Contains(t, breeds, "poodle")
}

func TestNewJSONRepository_LoadsExistingFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "dogs.json")

	existing := []byte(`{"akita":[],"beagle":["mini"]}`)
	require.NoError(t, os.WriteFile(path, existing, 0644))

	repo, err := NewJSONRepository(path, seedData)
	require.NoError(t, err)

	breeds, err := repo.GetAll(context.Background())
	require.NoError(t, err)
	assert.Len(t, breeds, 2)
	assert.Contains(t, breeds, "akita")
	assert.Contains(t, breeds, "beagle")
}

func TestCreate_NewBreed(t *testing.T) {
	repo, path := setupRepo(t)
	ctx := context.Background()

	err := repo.Create(ctx, model.BreedEntry{Name: "husky", SubBreeds: []string{"siberian"}})
	require.NoError(t, err)

	entry, err := repo.GetByName(ctx, "husky")
	require.NoError(t, err)
	assert.Equal(t, "husky", entry.Name)
	assert.Equal(t, []string{"siberian"}, entry.SubBreeds)

	// Verify persisted to disk
	data, _ := os.ReadFile(path)
	var saved model.Breeds
	require.NoError(t, json.Unmarshal(data, &saved))
	assert.Contains(t, saved, "husky")
}

func TestCreate_DuplicateBreed(t *testing.T) {
	repo, _ := setupRepo(t)
	err := repo.Create(context.Background(), model.BreedEntry{Name: "labrador", SubBreeds: []string{}})
	assert.ErrorIs(t, err, model.ErrBreedExists)
}

func TestGetByName_NotFound(t *testing.T) {
	repo, _ := setupRepo(t)
	_, err := repo.GetByName(context.Background(), "nonexistent")
	assert.ErrorIs(t, err, model.ErrBreedNotFound)
}

func TestUpdate_ExistingBreed(t *testing.T) {
	repo, _ := setupRepo(t)
	ctx := context.Background()

	err := repo.Update(ctx, model.BreedEntry{Name: "poodle", SubBreeds: []string{"giant", "teacup"}})
	require.NoError(t, err)

	entry, err := repo.GetByName(ctx, "poodle")
	require.NoError(t, err)
	assert.Equal(t, []string{"giant", "teacup"}, entry.SubBreeds)
}

func TestUpdate_NonexistentBreed(t *testing.T) {
	repo, _ := setupRepo(t)
	err := repo.Update(context.Background(), model.BreedEntry{Name: "nonexistent", SubBreeds: []string{}})
	assert.ErrorIs(t, err, model.ErrBreedNotFound)
}

func TestDelete_ExistingBreed(t *testing.T) {
	repo, _ := setupRepo(t)
	ctx := context.Background()

	err := repo.Delete(ctx, "labrador")
	require.NoError(t, err)

	_, err = repo.GetByName(ctx, "labrador")
	assert.ErrorIs(t, err, model.ErrBreedNotFound)
}

func TestDelete_NonexistentBreed(t *testing.T) {
	repo, _ := setupRepo(t)
	err := repo.Delete(context.Background(), "nonexistent")
	assert.ErrorIs(t, err, model.ErrBreedNotFound)
}

func TestExists(t *testing.T) {
	repo, _ := setupRepo(t)
	ctx := context.Background()

	exists, err := repo.Exists(ctx, "labrador")
	require.NoError(t, err)
	assert.True(t, exists)

	exists, err = repo.Exists(ctx, "nonexistent")
	require.NoError(t, err)
	assert.False(t, exists)
}

func TestGetAll_ReturnsDeepCopy(t *testing.T) {
	repo, _ := setupRepo(t)
	ctx := context.Background()

	breeds, _ := repo.GetAll(ctx)
	breeds["labrador"] = append(breeds["labrador"], "mutated")

	// Original should be unchanged
	entry, _ := repo.GetByName(ctx, "labrador")
	assert.Empty(t, entry.SubBreeds)
}

func TestConcurrentAccess(t *testing.T) {
	repo, _ := setupRepo(t)
	ctx := context.Background()

	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			_, _ = repo.GetAll(ctx)
		}()
		go func(n int) {
			defer wg.Done()
			name := "breed" + string(rune('a'+n%26))
			_ = repo.Create(ctx, model.BreedEntry{Name: name, SubBreeds: []string{}})
		}(i)
	}
	wg.Wait()
}
