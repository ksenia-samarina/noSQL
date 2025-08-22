package handlers

import (
	"context"
	"fmt"
	"github.com/golang/protobuf/ptypes/empty"
	"log"
	"noSQL/analytics/pkg/analytics_v1"
)

func (as *AnalyticsServer) GetAvgDogAge(ctx context.Context, in *empty.Empty) (*analytics_v1.GetAvgDogAgeOut, error) {
	log.Println("Handle GetAvgDogAge")
	dogAge, err := as.AnalyticsDomain.GetAvgDogAge(ctx)
	if err != nil {
		log.Println("Error count age:", err)
		return nil, fmt.Errorf("error count age: %v", err)
	}
	return &analytics_v1.GetAvgDogAgeOut{Age: dogAge}, nil
}
