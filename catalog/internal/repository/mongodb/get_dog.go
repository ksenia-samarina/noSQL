package mongodb

import (
	"context"
	"errors"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"log"
	"noSQL/catalog/internal/domains/catalog/model"
)

func (s *Storage) GetDog(ctx context.Context, dogName string) (*model.Dog, error) {
	engine := s.QueryEngineProvider.GetQueryEngine(ctx)

	filter := bson.D{{Key: "name", Value: dogName}}

	var getRes model.Dog
	err := engine.FindOne(ctx, filter, &options.FindOneOptions{}).Decode(&getRes)
	if errors.Is(err, mongo.ErrNoDocuments) {
		log.Printf("Dog with name %v doesn't exists:\n", dogName)
		return nil, err
	} else if err != nil {
		return nil, err
	}
	return &getRes, nil
}
