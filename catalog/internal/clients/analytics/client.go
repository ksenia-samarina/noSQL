package analytics

import (
	"noSQL/analytics/pkg/analytics_v1"

	"google.golang.org/grpc"
)

type Client struct {
	client analytics_v1.AnalyticsV1Client
}

func New(conn grpc.ClientConnInterface) *Client {
	return &Client{
		client: analytics_v1.NewAnalyticsV1Client(conn),
	}
}
