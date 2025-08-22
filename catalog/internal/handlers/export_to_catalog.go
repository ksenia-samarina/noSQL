package handlers

import (
	"context"
	"log"

	"google.golang.org/protobuf/types/known/emptypb"
)

func (cs *CatalogServer) ExportToCatalog(ctx context.Context, in *emptypb.Empty) (*emptypb.Empty, error) {
	log.Println("Handle Export To Catalog")
	err := cs.CatalogDomain.ExportToCatalog(ctx)
	if err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}
