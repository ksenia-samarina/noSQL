package pedigree

import (
	"context"
	"noSQL/pedigree/pkg/pedigree_v1"
)

func (c *Client) AddDogsPedigreesCsv(ctx context.Context, fileDogPath string, fileRelPath string, batchSize uint64) error {
	_, err := c.client.AddDogsPedigreesCsv(ctx, &pedigree_v1.AddDogsPedigreesCsvIn{
		FileDogPath: fileDogPath,
		FileRelPath: fileRelPath,
		BatchSize:   batchSize,
	})
	if err != nil {
		return err
	}
	return nil
}
