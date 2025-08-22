package catalog

import (
	"context"
	"noSQL/catalog/internal/domains/catalog/model"
)

type Contract interface {
	AddDog(ctx context.Context, dog model.Dog) error
	GetDog(ctx context.Context, dogName string) (*model.Dog, error)
	ExportCsv(ctx context.Context) error
	GenerateCsv(ctx context.Context) error
	ExportToCatalog(ctx context.Context) error
	ExportToPedigree(ctx context.Context, fileDogPath string, fileRelPath string, batchSize uint64) error
	ExportToAnalytics(ctx context.Context, filePath string) error
}
