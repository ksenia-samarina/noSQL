package pedigree

import (
	"context"
	"noSQL/pedigree/internal/domains/pedigree/model"
)

type Storage interface {
	AddDogPedigree(ctx context.Context, dog model.DogData) error
	AddDogsPedigrees(ctx context.Context, dogs []model.DogData) error
	AddDogsPedigreesCsv(ctx context.Context, fileDogPath string, fileRelPath string, batchSize uint64) error
	GetDogPedigree(ctx context.Context, dogName string) (*model.DogPedigree, error)
}
