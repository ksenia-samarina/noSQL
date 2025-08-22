package catalog

import "context"

func (d *Domain) ExportToAnalytics(ctx context.Context, filePath string) error {
	err := d.analyticsClient.AddDogsStatistics(ctx, filePath)
	if err != nil {
		return err
	}
	return nil
}
