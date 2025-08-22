package handlers

import (
	"noSQL/analytics/internal/domains/analytics"
	"noSQL/analytics/pkg/analytics_v1"
)

type AnalyticsServer struct {
	analytics_v1.UnimplementedAnalyticsV1Server

	AnalyticsDomain analytics.Contract
}

func New(analyticsDomain analytics.Contract) *AnalyticsServer {
	return &AnalyticsServer{
		UnimplementedAnalyticsV1Server: analytics_v1.UnimplementedAnalyticsV1Server{},
		AnalyticsDomain:                analyticsDomain,
	}
}
