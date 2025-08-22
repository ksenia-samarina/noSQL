package handlers

import (
	"context"
	"fmt"
	"google.golang.org/protobuf/types/known/emptypb"
	"log"
	"noSQL/pedigree/internal/domains/pedigree/model"
	"noSQL/pedigree/internal/handlers/converters"
	"noSQL/pedigree/pkg/pedigree_v1"
)

func (ps *PedigreeServer) AddDogsPedigrees(ctx context.Context, in *pedigree_v1.AddDogsPedigreesIn) (*emptypb.Empty, error) {
	log.Println("Handle Add Dogs Pedigrees")
	//log.Printf("IN: %v", in)
	var modelDogs []model.DogData
	for _, dog := range in.Dogs {
		modelDog, err := converters.ToModelDogData(dog)
		if err != nil {
			return nil, err
		}
		modelDogs = append(modelDogs, modelDog)
	}
	//log.Printf("ModelDogs: %v", modelDogs)
	err := ps.PedigreeDomain.AddDogsPedigrees(ctx, modelDogs)
	if err != nil {
		log.Println("Error add to pedigree:", err)
		return nil, fmt.Errorf("error add to pedigree: %v", err)
	}
	return &emptypb.Empty{}, nil
}
