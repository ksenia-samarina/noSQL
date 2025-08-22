package pedigree

import (
	"context"
	"noSQL/catalog/internal/domains/catalog/model"
	"noSQL/pedigree/pkg/pedigree_v1"
)

func (c *Client) AddDogsPedigrees(ctx context.Context, dogs []model.Dog) error {
	var dogsIns []*pedigree_v1.AddDogPedigreeIn
	for _, dog := range dogs {
		dogsIns = append(dogsIns, &pedigree_v1.AddDogPedigreeIn{
			Name:     dog.Name,
			Male:     dog.Sex,
			Pedigree: dog.Pedigree,
			FatherId: dog.FatherId,
			MotherId: dog.MotherId,
		})
	}

	_, err := c.client.AddDogsPedigrees(ctx, &pedigree_v1.AddDogsPedigreesIn{Dogs: dogsIns})
	if err != nil {
		return err
	}
	return nil
}
