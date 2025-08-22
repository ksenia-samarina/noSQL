package analytics

import (
	"context"
	"fmt"
)

func (d *Domain) GetAvgDogAge(ctx context.Context) (uint64, error) {
	dogAge, err := d.storage.GetAvgDogAge(ctx)
	if err != nil {
		return 0, fmt.Errorf("cannot count avg dog age: %w", err)
	}
	return uint64(dogAge), nil
}
