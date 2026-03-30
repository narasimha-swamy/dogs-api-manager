package service

import (
	"context"
	"sync"
	"testing"

	"github.com/imart/dogs-api-manager/internal/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mockRepo is an in-memory implementation of BreedRepository for testing.
type mockRepo struct {
	mu     sync.RWMutex
	breeds model.Breeds
}

func newMockRepo() *mockRepo {
	return &mockRepo{
		breeds: model.Breeds{
			"labrador": {},
			"poodle":   {"miniature", "standard", "toy"},
			"terrier":  {"yorkshire", "irish"},
		},
	}
}

func (m *mockRepo) GetAll(_ context.Context) (model.Breeds, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	c := make(model.Breeds, len(m.breeds))
	for k, v := range m.breeds {
		s := make([]string, len(v))
		copy(s, v)
		c[k] = s
	}
	return c, nil
}

func (m *mockRepo) GetByName(_ context.Context, name string) (model.BreedEntry, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	subs, ok := m.breeds[name]
	if !ok {
		return model.BreedEntry{}, model.ErrBreedNotFound
	}
	s := make([]string, len(subs))
	copy(s, subs)
	return model.BreedEntry{Name: name, SubBreeds: s}, nil
}

func (m *mockRepo) Create(_ context.Context, entry model.BreedEntry) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.breeds[entry.Name]; ok {
		return model.ErrBreedExists
	}
	m.breeds[entry.Name] = entry.SubBreeds
	return nil
}

func (m *mockRepo) Update(_ context.Context, entry model.BreedEntry) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.breeds[entry.Name]; !ok {
		return model.ErrBreedNotFound
	}
	m.breeds[entry.Name] = entry.SubBreeds
	return nil
}

func (m *mockRepo) Delete(_ context.Context, name string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.breeds[name]; !ok {
		return model.ErrBreedNotFound
	}
	delete(m.breeds, name)
	return nil
}

func (m *mockRepo) Exists(_ context.Context, name string) (bool, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	_, ok := m.breeds[name]
	return ok, nil
}

func TestListBreeds_All(t *testing.T) {
	svc := NewBreedService(newMockRepo())
	breeds, err := svc.ListBreeds(context.Background(), model.ListOptions{})
	require.NoError(t, err)
	assert.Len(t, breeds, 3)
}

func TestListBreeds_WithSearch(t *testing.T) {
	svc := NewBreedService(newMockRepo())
	breeds, err := svc.ListBreeds(context.Background(), model.ListOptions{Search: "terr"})
	require.NoError(t, err)
	assert.Len(t, breeds, 1)
	assert.Contains(t, breeds, "terrier")
}

func TestListBreeds_SearchNoMatch(t *testing.T) {
	svc := NewBreedService(newMockRepo())
	breeds, err := svc.ListBreeds(context.Background(), model.ListOptions{Search: "zzz"})
	require.NoError(t, err)
	assert.Empty(t, breeds)
}

func TestCreateBreed_Success(t *testing.T) {
	svc := NewBreedService(newMockRepo())
	entry, err := svc.CreateBreed(context.Background(), model.BreedEntry{Name: "husky", SubBreeds: []string{"siberian"}})
	require.NoError(t, err)
	assert.Equal(t, "husky", entry.Name)
	assert.Equal(t, []string{"siberian"}, entry.SubBreeds)
}

func TestCreateBreed_InvalidName(t *testing.T) {
	svc := NewBreedService(newMockRepo())

	tests := []struct {
		name string
	}{
		{""},
		{"123"},
		{"has spaces"},
		{"with-dash"},
		{"special!"},
	}

	for _, tt := range tests {
		_, err := svc.CreateBreed(context.Background(), model.BreedEntry{Name: tt.name, SubBreeds: []string{}})
		assert.ErrorIs(t, err, model.ErrInvalidName, "name: %q", tt.name)
	}
}

func TestCreateBreed_Duplicate(t *testing.T) {
	svc := NewBreedService(newMockRepo())
	_, err := svc.CreateBreed(context.Background(), model.BreedEntry{Name: "labrador", SubBreeds: []string{}})
	assert.ErrorIs(t, err, model.ErrBreedExists)
}

func TestCreateBreed_NormalizesCasing(t *testing.T) {
	svc := NewBreedService(newMockRepo())
	entry, err := svc.CreateBreed(context.Background(), model.BreedEntry{Name: "  husky  ", SubBreeds: []string{"  Siberian  "}})
	require.NoError(t, err)
	assert.Equal(t, "husky", entry.Name)
	assert.Equal(t, []string{"siberian"}, entry.SubBreeds)
}

func TestUpdateBreed_Success(t *testing.T) {
	svc := NewBreedService(newMockRepo())
	entry, err := svc.UpdateBreed(context.Background(), "poodle", []string{"giant", "teacup"})
	require.NoError(t, err)
	assert.Equal(t, []string{"giant", "teacup"}, entry.SubBreeds)
}

func TestUpdateBreed_NotFound(t *testing.T) {
	svc := NewBreedService(newMockRepo())
	_, err := svc.UpdateBreed(context.Background(), "nonexistent", []string{})
	assert.ErrorIs(t, err, model.ErrBreedNotFound)
}

func TestDeleteBreed_Success(t *testing.T) {
	svc := NewBreedService(newMockRepo())
	err := svc.DeleteBreed(context.Background(), "labrador")
	require.NoError(t, err)

	_, err = svc.GetBreed(context.Background(), "labrador")
	assert.ErrorIs(t, err, model.ErrBreedNotFound)
}

func TestAddSubBreed_Success(t *testing.T) {
	svc := NewBreedService(newMockRepo())
	entry, err := svc.AddSubBreed(context.Background(), "labrador", "chocolate")
	require.NoError(t, err)
	assert.Contains(t, entry.SubBreeds, "chocolate")
}

func TestAddSubBreed_Duplicate(t *testing.T) {
	svc := NewBreedService(newMockRepo())
	_, err := svc.AddSubBreed(context.Background(), "poodle", "miniature")
	assert.ErrorIs(t, err, model.ErrSubBreedExists)
}

func TestAddSubBreed_BreedNotFound(t *testing.T) {
	svc := NewBreedService(newMockRepo())
	_, err := svc.AddSubBreed(context.Background(), "nonexistent", "mini")
	assert.ErrorIs(t, err, model.ErrBreedNotFound)
}

func TestDeleteSubBreed_Success(t *testing.T) {
	svc := NewBreedService(newMockRepo())
	err := svc.DeleteSubBreed(context.Background(), "poodle", "toy")
	require.NoError(t, err)

	entry, _ := svc.GetBreed(context.Background(), "poodle")
	assert.NotContains(t, entry.SubBreeds, "toy")
	assert.Len(t, entry.SubBreeds, 2)
}

func TestDeleteSubBreed_NotFound(t *testing.T) {
	svc := NewBreedService(newMockRepo())
	err := svc.DeleteSubBreed(context.Background(), "poodle", "nonexistent")
	assert.ErrorIs(t, err, model.ErrSubBreedNotFound)
}

func TestRandomBreed(t *testing.T) {
	svc := NewBreedService(newMockRepo())
	entry, err := svc.RandomBreed(context.Background())
	require.NoError(t, err)
	assert.NotEmpty(t, entry.Name)
}

func TestStats(t *testing.T) {
	svc := NewBreedService(newMockRepo())
	stats, err := svc.Stats(context.Background())
	require.NoError(t, err)
	assert.Equal(t, 3, stats.Breeds)
	assert.Equal(t, 5, stats.SubBreeds) // poodle(3) + terrier(2)
}

func TestSortedBreedNames(t *testing.T) {
	breeds := model.Breeds{"zebra": {}, "alpha": {}, "mid": {}}

	asc := SortedBreedNames(breeds, "asc")
	assert.Equal(t, []string{"alpha", "mid", "zebra"}, asc)

	desc := SortedBreedNames(breeds, "desc")
	assert.Equal(t, []string{"zebra", "mid", "alpha"}, desc)
}
