package catalog

import (
	"context"
	"noSQL/catalog/internal/domains/catalog/model"
)

type PedigreeClient interface {
	AddDogsPedigreesCsv(ctx context.Context, fileDogPath string, fileRelPath string, batchSize uint64) error
}

type AnalyticsClient interface {
	AddDogsStatistics(ctx context.Context, filePath string) error
}

type Storage interface {
	AddDog(ctx context.Context, dog model.Dog) error
	GetDog(ctx context.Context, dogName string) (*model.Dog, error)
	ExportCsv(ctx context.Context, dogsChan chan [][]string, dogsRelChan chan [][]string) error
	ExportDogs(ctx context.Context) error
}
