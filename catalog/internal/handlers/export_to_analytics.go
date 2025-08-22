package handlers

import (
	"context"
	"log"
	"noSQL/catalog/pkg/catalog_v1"

	"google.golang.org/protobuf/types/known/emptypb"
)

func (cs *CatalogServer) ExportToAnalytics(ctx context.Context, in *catalog_v1.AddDogsStatisticsIn) (*emptypb.Empty, error) {
	log.Println("Handle ExportToAnalytics")
	err := cs.CatalogDomain.ExportToAnalytics(ctx, in.FilePath)
	if err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}
