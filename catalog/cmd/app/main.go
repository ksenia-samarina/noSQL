package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"noSQL/catalog/internal/clients/analytics"
	"noSQL/catalog/internal/clients/pedigree"
	"noSQL/catalog/internal/config"
	"noSQL/catalog/internal/domains/catalog"
	"noSQL/catalog/internal/handlers"
	"noSQL/catalog/internal/repository/mongodb"
	engine2 "noSQL/catalog/internal/repository/mongodb/engine"
	"noSQL/catalog/pkg/catalog_v1"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/reflection"
)

func main() {
	// context
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// config
	cfg, err := config.Init()
	if err != nil {
		log.Fatal(err)
	}

	// storage
	// connect to MongoDB
	clientOptions := options.Client().ApplyURI("mongodb://mongodb:27017")
	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		if err = client.Disconnect(ctx); err != nil {
			log.Fatal(err)
		}
	}()

	database := client.Database("beaglebase")
	collection := database.Collection("catalog")

	engine := engine2.New(collection)
	storage := mongodb.New(engine)

	// Клиент
	connPedigree, err := grpc.NewClient(
		cfg.ExternalServices.PedigreeUrl,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	pedigreeClient := pedigree.New(connPedigree)

	connAnalytics, err := grpc.NewClient(
		cfg.ExternalServices.AnalyticsUrl,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	analyticsClient := analytics.New(connAnalytics)

	// domain
	catalogDomain := catalog.New(storage, pedigreeClient, analyticsClient)

	lis, err := net.Listen("tcp", fmt.Sprintf(":%s", cfg.Port))
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	// register handlers
	// server
	server := grpc.NewServer(grpc.ChainUnaryInterceptor())

	// register handlers
	reflection.Register(server)
	catalog_v1.RegisterCatalogV1Server(server, handlers.New(catalogDomain))

	log.Printf("server listening at %v", lis.Addr())

	if err = server.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}

	// TODO graceful shutdown
}
