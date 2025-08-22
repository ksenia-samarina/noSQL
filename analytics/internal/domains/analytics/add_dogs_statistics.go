package analytics

import (
	"context"
	"fmt"
)

func (d *Domain) AddDogsStatistics(ctx context.Context, filePath string) error {
	err := d.storage.AddDogsStatistics(ctx, filePath)
	if err != nil {
		return fmt.Errorf("cannot add dogs statistics: %w", err)
	}
	return nil
}
