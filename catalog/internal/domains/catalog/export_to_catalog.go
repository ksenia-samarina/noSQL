package catalog

import (
	"context"
)

func (d *Domain) ExportToCatalog(ctx context.Context) error {
	err := d.storage.ExportDogs(ctx)
	if err != nil {
		return err
	}
	return nil
}
