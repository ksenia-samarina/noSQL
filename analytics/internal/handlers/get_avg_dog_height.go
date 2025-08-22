package handlers

import (
	"context"
	"fmt"
	"github.com/golang/protobuf/ptypes/empty"
	"log"
	"noSQL/analytics/pkg/analytics_v1"
)

func (as *AnalyticsServer) GetAvgDogHeight(ctx context.Context, in *empty.Empty) (*analytics_v1.GetAvgDogHeightOut, error) {
	log.Println("Handle GetAvgDogHeight")
	dogHeight, err := as.AnalyticsDomain.GetAvgDogHeight(ctx)
	if err != nil {
		log.Println("Error count height:", err)
		return nil, fmt.Errorf("error count height: %v", err)
	}
	return &analytics_v1.GetAvgDogHeightOut{Height: dogHeight}, nil
}
