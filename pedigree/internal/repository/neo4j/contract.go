package neo4jdb

import (
	"context"
	"noSQL/pedigree/internal/domains/pedigree/model"
)

type Contract interface {
	AddDogPedigree(ctx context.Context, dogData model.DogData) error
	AddDogsPedigrees(ctx context.Context, dogsData []model.DogData) error
	GetDogPedigree(ctx context.Context, dogPedigree string) (*model.DogPedigree, error)
	AddDogsPedigreesCsv(ctx context.Context, fileDogPath string, fileRelPath string, batchSize uint64) error
}
