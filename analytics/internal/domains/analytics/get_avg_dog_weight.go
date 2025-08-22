package analytics

import (
	"context"
	"fmt"
)

func (d *Domain) GetAvgDogWeight(ctx context.Context) (uint64, error) {
	dogWeight, err := d.storage.GetAvgDogWeight(ctx)
	if err != nil {
		return 0, fmt.Errorf("cannot count avg dog weight: %w", err)
	}
	return uint64(dogWeight), nil
}
