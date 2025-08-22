package handlers

import (
	"context"
	"log"
	"noSQL/catalog/pkg/catalog_v1"

	"google.golang.org/protobuf/types/known/emptypb"
)

func (cs *CatalogServer) ExportToPedigree(ctx context.Context, in *catalog_v1.ExportToPedigreeIn) (*emptypb.Empty, error) {
	log.Println("Handle Export To Pedigree")
	err := cs.CatalogDomain.ExportToPedigree(ctx, in.FileDogPath, in.FileRelPath, in.BatchSize)
	if err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}
