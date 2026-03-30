package service

import (
	"context"
	"math/rand"
	"sort"
	"strings"

	"github.com/imart/dogs-api-manager/internal/model"
	"github.com/imart/dogs-api-manager/internal/repository"
)

// BreedService contains business logic for breed operations.
type BreedService struct {
	repo repository.BreedRepository
}

// NewBreedService creates a new breed service.
func NewBreedService(repo repository.BreedRepository) *BreedService {
	return &BreedService{repo: repo}
}

// ListBreeds returns all breeds, optionally filtered and sorted.
func (s *BreedService) ListBreeds(ctx context.Context, opts model.ListOptions) (model.Breeds, error) {
	breeds, err := s.repo.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	// Filter by search term
	if opts.Search != "" {
		search := strings.ToLower(opts.Search)
		filtered := make(model.Breeds)
		for name, subs := range breeds {
			if strings.Contains(name, search) {
				filtered[name] = subs
			}
		}
		breeds = filtered
	}

	// Sorting is handled at the API response level since maps are unordered
	return breeds, nil
}

// GetBreed returns a single breed by name.
func (s *BreedService) GetBreed(ctx context.Context, name string) (model.BreedEntry, error) {
	name = model.NormalizeName(name)
	return s.repo.GetByName(ctx, name)
}

// CreateBreed creates a new breed.
func (s *BreedService) CreateBreed(ctx context.Context, entry model.BreedEntry) (model.BreedEntry, error) {
	entry.Name = model.NormalizeName(entry.Name)
	if err := model.ValidateName(entry.Name); err != nil {
		return model.BreedEntry{}, err
	}

	// Validate and normalize sub-breeds
	for i, sub := range entry.SubBreeds {
		entry.SubBreeds[i] = model.NormalizeName(sub)
		if err := model.ValidateName(entry.SubBreeds[i]); err != nil {
			return model.BreedEntry{}, err
		}
	}

	if err := s.repo.Create(ctx, entry); err != nil {
		return model.BreedEntry{}, err
	}
	return entry, nil
}

// UpdateBreed replaces the sub-breeds for an existing breed.
func (s *BreedService) UpdateBreed(ctx context.Context, name string, subBreeds []string) (model.BreedEntry, error) {
	name = model.NormalizeName(name)

	// Validate sub-breeds
	for i, sub := range subBreeds {
		subBreeds[i] = model.NormalizeName(sub)
		if err := model.ValidateName(subBreeds[i]); err != nil {
			return model.BreedEntry{}, err
		}
	}

	entry := model.BreedEntry{Name: name, SubBreeds: subBreeds}
	if err := s.repo.Update(ctx, entry); err != nil {
		return model.BreedEntry{}, err
	}
	return entry, nil
}

// DeleteBreed removes a breed.
func (s *BreedService) DeleteBreed(ctx context.Context, name string) error {
	name = model.NormalizeName(name)
	return s.repo.Delete(ctx, name)
}

// AddSubBreed adds a sub-breed to an existing breed.
func (s *BreedService) AddSubBreed(ctx context.Context, breed, sub string) (model.BreedEntry, error) {
	breed = model.NormalizeName(breed)
	sub = model.NormalizeName(sub)

	if err := model.ValidateName(sub); err != nil {
		return model.BreedEntry{}, err
	}

	entry, err := s.repo.GetByName(ctx, breed)
	if err != nil {
		return model.BreedEntry{}, err
	}

	// Check for duplicate
	for _, existing := range entry.SubBreeds {
		if existing == sub {
			return model.BreedEntry{}, model.ErrSubBreedExists
		}
	}

	entry.SubBreeds = append(entry.SubBreeds, sub)
	if err := s.repo.Update(ctx, entry); err != nil {
		return model.BreedEntry{}, err
	}
	return entry, nil
}

// DeleteSubBreed removes a sub-breed from a breed.
func (s *BreedService) DeleteSubBreed(ctx context.Context, breed, sub string) error {
	breed = model.NormalizeName(breed)
	sub = model.NormalizeName(sub)

	entry, err := s.repo.GetByName(ctx, breed)
	if err != nil {
		return err
	}

	found := false
	filtered := make([]string, 0, len(entry.SubBreeds))
	for _, existing := range entry.SubBreeds {
		if existing == sub {
			found = true
			continue
		}
		filtered = append(filtered, existing)
	}

	if !found {
		return model.ErrSubBreedNotFound
	}

	entry.SubBreeds = filtered
	return s.repo.Update(ctx, entry)
}

// RandomBreed returns a random breed.
func (s *BreedService) RandomBreed(ctx context.Context) (model.BreedEntry, error) {
	breeds, err := s.repo.GetAll(ctx)
	if err != nil {
		return model.BreedEntry{}, err
	}

	if len(breeds) == 0 {
		return model.BreedEntry{}, model.ErrBreedNotFound
	}

	keys := make([]string, 0, len(breeds))
	for k := range breeds {
		keys = append(keys, k)
	}

	name := keys[rand.Intn(len(keys))]
	return model.BreedEntry{Name: name, SubBreeds: breeds[name]}, nil
}

// Stats returns breed and sub-breed counts.
func (s *BreedService) Stats(ctx context.Context) (model.StatsResponse, error) {
	breeds, err := s.repo.GetAll(ctx)
	if err != nil {
		return model.StatsResponse{}, err
	}

	subCount := 0
	for _, subs := range breeds {
		subCount += len(subs)
	}

	return model.StatsResponse{
		Breeds:    len(breeds),
		SubBreeds: subCount,
	}, nil
}

// SortedBreedNames returns breed names from a Breeds map, sorted.
func SortedBreedNames(breeds model.Breeds, order string) []string {
	names := make([]string, 0, len(breeds))
	for k := range breeds {
		names = append(names, k)
	}

	if order == "desc" {
		sort.Sort(sort.Reverse(sort.StringSlice(names)))
	} else {
		sort.Strings(names)
	}
	return names
}
