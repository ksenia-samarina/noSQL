package catalog

import (
	"context"
	"fmt"
	"noSQL/catalog/internal/domains/catalog/model"
)

func (d *Domain) GetDog(ctx context.Context, dogName string) (*model.Dog, error) {
	dog, err := d.storage.GetDog(ctx, dogName)
	if err != nil {
		return nil, fmt.Errorf("cannot get dog from db: %w", err)
	}
	return dog, nil
}
