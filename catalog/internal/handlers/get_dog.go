package handlers

import (
	"context"
	"fmt"
	"log"
	"noSQL/catalog/internal/handlers/converters"
	"noSQL/catalog/pkg/catalog_v1"
)

func (cs *CatalogServer) GetDog(ctx context.Context, in *catalog_v1.GetDogIn) (*catalog_v1.GetDogOut, error) {
	log.Println("Handle Get Dog")
	dog, err := cs.CatalogDomain.GetDog(ctx, in.GetName())
	if err != nil {
		log.Println("Error get from pedigree:", err)
		return nil, fmt.Errorf("error get from pedigree: %v", err)
	}
	modelDog, err := converters.FromModelDog(dog)
	if err != nil {
		log.Println("Error converting model dog to pedigree:", err)
	}
	return modelDog, nil
}
