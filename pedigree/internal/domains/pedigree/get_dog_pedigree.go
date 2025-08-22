package pedigree

import (
	"context"
	"fmt"
	"log"
	"noSQL/pedigree/internal/domains/pedigree/model"
)

func (d *Domain) GetDogPedigree(ctx context.Context, dogPedigree string) (*model.DogPedigree, error) {
	dog, err := d.storage.GetDogPedigree(ctx, dogPedigree)
	log.Printf("HEY DOG %v", dog.Relatives)
	if err != nil {
		return nil, fmt.Errorf("cannot get dog from db: %w", err)
	}
	return dog, nil
}
