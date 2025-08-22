package main

import (
	"database/sql"
	"fmt"
	_ "github.com/ClickHouse/clickhouse-go/v2"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
	"log"
	"net"
	"noSQL/analytics/internal/config"
	"noSQL/analytics/internal/domains/analytics"
	"noSQL/analytics/internal/handlers"
	"noSQL/analytics/internal/repository/clickhouse"
	engine2 "noSQL/analytics/internal/repository/clickhouse/engine"
	"noSQL/analytics/pkg/analytics_v1"
)

func main() {
	// config
	cfg, err := config.Init()
	if err != nil {
		log.Fatal(err)
	}

	db, err := sql.Open("clickhouse", cfg.Address)
	if err != nil {
		log.Fatal(err)
	}
	defer func(db *sql.DB) {
		err := db.Close()
		if err != nil {
			log.Fatal(err)
		}
	}(db)

	// Проверяем соединение
	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}

	engine := engine2.New(db)
	storage := clickhouse.New(engine)

	// domain
	catalogDomain := analytics.New(storage)

	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", cfg.Port))
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	// register handlers
	// server
	server := grpc.NewServer(grpc.ChainUnaryInterceptor())

	// register handlers
	reflection.Register(server)
	analytics_v1.RegisterAnalyticsV1Server(server, handlers.New(catalogDomain))

	log.Printf("server listening at %v", lis.Addr())

	if err = server.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}

	// TODO graceful shutdown
}
