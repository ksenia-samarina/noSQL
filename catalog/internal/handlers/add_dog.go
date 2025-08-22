package handlers

import (
	"context"
	"fmt"
	"google.golang.org/protobuf/types/known/emptypb"
	"log"
	"noSQL/catalog/internal/handlers/converters"
	"noSQL/catalog/pkg/catalog_v1"
)

func (cs *CatalogServer) AddDog(ctx context.Context, in *catalog_v1.AddDogIn) (*emptypb.Empty, error) {
	log.Println("Handle Add Dog")
	dog, err := converters.ToModelDog(in)
	if err != nil {
		return nil, err
	}
	err = cs.CatalogDomain.AddDog(ctx, dog)
	if err != nil {
		log.Println("Error add to pedigree:", err)
		return nil, fmt.Errorf("error add to pedigree: %v", err)
	}
	return &emptypb.Empty{}, nil
}
