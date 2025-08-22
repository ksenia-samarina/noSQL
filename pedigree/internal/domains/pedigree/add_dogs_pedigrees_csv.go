package pedigree

import (
	"context"
	"fmt"
)

func (d *Domain) AddDogsPedigreesCsv(ctx context.Context, fileDogPath string, fileRelPath string, batchSize uint64) error {
	err := d.storage.AddDogsPedigreesCsv(ctx, fileDogPath, fileRelPath, batchSize)
	if err != nil {
		return fmt.Errorf("cannot add dogs to db: %w", err)
	}
	return nil
}
