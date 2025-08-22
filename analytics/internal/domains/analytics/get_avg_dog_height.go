package analytics

import (
	"context"
	"fmt"
)

func (d *Domain) GetAvgDogHeight(ctx context.Context) (uint64, error) {
	dogHeight, err := d.storage.GetAvgDogHeight(ctx)
	if err != nil {
		return 0, fmt.Errorf("cannot count avg dog height: %w", err)
	}
	return uint64(dogHeight), nil
}
