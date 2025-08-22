package handlers

import (
	"context"
	"fmt"
	"log"
	"noSQL/analytics/pkg/analytics_v1"

	"github.com/golang/protobuf/ptypes/empty"
)

func (as *AnalyticsServer) AddDogsStatistics(ctx context.Context, in *analytics_v1.AddDogsStatisticsIn) (*empty.Empty, error) {
	log.Println("Handle AddDogsStatistics")
	err := as.AnalyticsDomain.AddDogsStatistics(ctx, in.FilePath)
	if err != nil {
		log.Println("Error add dogs statistics:", err)
		return nil, fmt.Errorf("error add dogs statistics: %v", err)
	}
	return nil, nil
}
