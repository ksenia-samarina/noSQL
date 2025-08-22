package pedigree

import (
	"context"
	"fmt"
	"noSQL/pedigree/internal/domains/pedigree/model"
)

func (d *Domain) AddDogsPedigrees(ctx context.Context, dogs []model.DogData) error {
	// TODO: Add checking dog properties
	err := d.storage.AddDogsPedigrees(ctx, dogs)
	if err != nil {
		return fmt.Errorf("cannot add dogs to db: %w", err)
	}
	return nil
}
