package handlers

import (
	"context"
	"fmt"
	"github.com/golang/protobuf/ptypes/empty"
	"log"
	"noSQL/analytics/pkg/analytics_v1"
)

func (as *AnalyticsServer) GetAvgDogWeight(ctx context.Context, in *empty.Empty) (*analytics_v1.GetAvgDogWeightOut, error) {
	log.Println("Handle GetAvgDogWeight")
	dogWeight, err := as.AnalyticsDomain.GetAvgDogWeight(ctx)
	if err != nil {
		log.Println("Error count weight:", err)
		return nil, fmt.Errorf("error count weight: %v", err)
	}
	return &analytics_v1.GetAvgDogWeightOut{Weight: dogWeight}, nil
}
