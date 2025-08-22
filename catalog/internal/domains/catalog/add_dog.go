package catalog

import (
	"context"
	"fmt"
	"noSQL/catalog/internal/domains/catalog/model"
)

func (d *Domain) AddDog(ctx context.Context, dog model.Dog) error {
	// TODO: Add checking dog properties
	err := d.storage.AddDog(ctx, dog)
	if err != nil {
		return fmt.Errorf("cannot add dog to db: %w", err)
	}
	return nil
}
