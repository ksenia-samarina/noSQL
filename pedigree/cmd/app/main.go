package main

import (
	"context"
	"fmt"
	"github.com/neo4j/neo4j-go-driver/v4/neo4j"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
	"log"
	"net"
	"noSQL/pedigree/internal/config"
	"noSQL/pedigree/internal/domains/pedigree"
	"noSQL/pedigree/internal/handlers"
	neo4jdb "noSQL/pedigree/internal/repository/neo4j"
	engine2 "noSQL/pedigree/internal/repository/neo4j/engine"
	"noSQL/pedigree/pkg/pedigree_v1"
)

func main() {
	// context
	_, cancel := context.WithCancel(context.Background())
	defer cancel()

	// config
	cfg, err := config.Init()
	if err != nil {
		log.Fatal(err)
	}

	// storage
	// connect to Neo4j
	driver, err := neo4j.NewDriver(cfg.Uri, neo4j.BasicAuth(cfg.Username, cfg.Password, ""))
	if err != nil {
		log.Fatal(err)
	}
	defer func(driver neo4j.Driver) {
		err := driver.Close()
		if err != nil {
			log.Fatal(err)
		}
	}(driver)

	session := driver.NewSession(neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
	defer func(session neo4j.Session) {
		err := session.Close()
		if err != nil {
			log.Fatal(err)
		}
	}(session)

	engine := engine2.New(session)
	storage := neo4jdb.New(engine)

	// domain
	catalogDomain := pedigree.New(storage)

	lis, err := net.Listen("tcp", fmt.Sprintf(":%s", cfg.Port))
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	// register handlers
	// server
	server := grpc.NewServer(grpc.ChainUnaryInterceptor())

	// register handlers
	reflection.Register(server)
	pedigree_v1.RegisterPedigreeV1Server(server, handlers.New(catalogDomain))

	log.Printf("server listening at %v", lis.Addr())

	if err = server.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}

	// TODO graceful shutdown
}
