package mongodb

import (
	"context"
	"noSQL/catalog/internal/domains/catalog/model"
)

type Contract interface {
	AddDog(ctx context.Context, dog model.Dog) error
	GetDog(ctx context.Context, dogName string) (*model.Dog, error)
	ExportCsv(ctx context.Context, dogsChan chan [][]string, dogsRelChan chan [][]string) error
	ExportDogs(ctx context.Context) error
}
