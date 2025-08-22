package clickhouse

import (
	"context"
	"database/sql"
	"fmt"
	"log"
)

func (s *Storage) GetAvgDogHeight(ctx context.Context) (uint64, error) {
	engine := s.QueryEngineProvider.GetQueryEngine(ctx)
	rows, err := engine.RunQuery(ctx, `SELECT avg(height) FROM catalog`)
	if err != nil {
		return 0, err
	}
	defer func(rows *sql.Rows) {
		err := rows.Close()
		if err != nil {
			log.Fatal(err)
		}
	}(rows)

	var avgHeight float64
	if rows.Next() {
		if err := rows.Scan(&avgHeight); err != nil {
			return 0, err
		}
	}
	fmt.Printf("GetAvgDogHeight: %v\n", avgHeight)
	return uint64(avgHeight), nil
}
