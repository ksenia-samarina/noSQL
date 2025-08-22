package handlers

import (
	"context"
	"log"
	"noSQL/pedigree/pkg/pedigree_v1"

	"google.golang.org/protobuf/types/known/emptypb"
)

func (ps *PedigreeServer) AddDogsPedigreesCsv(ctx context.Context, in *pedigree_v1.AddDogsPedigreesCsvIn) (*emptypb.Empty, error) {
	log.Println("Handle Add Dogs Pedigrees Csv")
	err := ps.PedigreeDomain.AddDogsPedigreesCsv(ctx, in.FileDogPath, in.FileRelPath, in.BatchSize)
	if err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}
