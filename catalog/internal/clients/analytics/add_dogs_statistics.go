package analytics

import (
	"context"
	"noSQL/analytics/pkg/analytics_v1"
)

func (c *Client) AddDogsStatistics(ctx context.Context, filePath string) error {
	_, err := c.client.AddDogsStatistics(ctx, &analytics_v1.AddDogsStatisticsIn{FilePath: filePath})
	if err != nil {
		return err
	}
	return nil
}
