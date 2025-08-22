package pedigree

import (
	"context"
	"fmt"
	"noSQL/pedigree/internal/domains/pedigree/model"
)

func (d *Domain) AddDogPedigree(ctx context.Context, dog model.DogData) error {
	// TODO: Add checking dog properties
	err := d.storage.AddDogPedigree(ctx, dog)
	if err != nil {
		return fmt.Errorf("cannot add dog to db: %w", err)
	}
	return nil
}
