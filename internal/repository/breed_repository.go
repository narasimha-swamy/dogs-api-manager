package repository

import (
	"context"

	"github.com/imart/dogs-api-manager/internal/model"
)

// BreedRepository defines the data access interface for breeds.
type BreedRepository interface {
	GetAll(ctx context.Context) (model.Breeds, error)
	GetByName(ctx context.Context, name string) (model.BreedEntry, error)
	Create(ctx context.Context, entry model.BreedEntry) error
	Update(ctx context.Context, entry model.BreedEntry) error
	Delete(ctx context.Context, name string) error
	Exists(ctx context.Context, name string) (bool, error)
}
