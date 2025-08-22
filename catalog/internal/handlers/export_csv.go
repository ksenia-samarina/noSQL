package handlers

import (
	"context"
	"google.golang.org/protobuf/types/known/emptypb"
	"log"
)

func (cs *CatalogServer) ExportCsv(ctx context.Context, in *emptypb.Empty) (*emptypb.Empty, error) {
	log.Println("Handle Export Csv")
	err := cs.CatalogDomain.ExportCsv(ctx)
	if err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}
