package handlers

import (
	"context"
	"fmt"
	"google.golang.org/protobuf/types/known/emptypb"
	"log"
	"noSQL/pedigree/internal/handlers/converters"
	"noSQL/pedigree/pkg/pedigree_v1"
)

func (ps *PedigreeServer) AddDogPedigree(ctx context.Context, in *pedigree_v1.AddDogPedigreeIn) (*emptypb.Empty, error) {
	log.Println("Handle Add Dog Pedigree")
	dog, err := converters.ToModelDogData(in)
	if err != nil {
		return nil, err
	}
	err = ps.PedigreeDomain.AddDogPedigree(ctx, dog)
	if err != nil {
		log.Println("Error add to pedigree:", err)
		return nil, fmt.Errorf("error add to pedigree: %v", err)
	}
	return &emptypb.Empty{}, nil
}
