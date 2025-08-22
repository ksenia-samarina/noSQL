package handlers

import (
	"context"
	"google.golang.org/protobuf/types/known/emptypb"
	"log"
)

func (cs *CatalogServer) GenerateCsv(ctx context.Context, in *emptypb.Empty) (*emptypb.Empty, error) {
	log.Println("Handle Generate Csv")
	err := cs.CatalogDomain.GenerateCsv(ctx)
	if err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}
