package clickhouse

import (
	"context"
)

type Contract interface {
	GetAvgDogAge(ctx context.Context) (uint64, error)
	GetAvgDogHeight(ctx context.Context) (uint64, error)
	GetAvgDogWeight(ctx context.Context) (uint64, error)
}
