package catalog

import "context"

func (d *Domain) ExportToPedigree(ctx context.Context, fileDogPath string, fileRelPath string, batchSize uint64) error {
	err := d.pedigreeClient.AddDogsPedigreesCsv(ctx, fileDogPath, fileRelPath, batchSize)
	if err != nil {
		return err
	}
	return nil
}
