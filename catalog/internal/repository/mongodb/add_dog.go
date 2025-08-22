package mongodb

import (
	"context"
	"errors"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"log"
	"noSQL/catalog/internal/domains/catalog/model"
	"noSQL/catalog/internal/repository/mongodb/converters"
)

func (s *Storage) AddDog(ctx context.Context, dog model.Dog) error {
	engine := s.QueryEngineProvider.GetQueryEngine(ctx)
	filter := bson.D{{Key: "name", Value: dog.Name}}
	// check if dog already exists
	var findRes model.Dog
	err := engine.FindOne(ctx, filter, &options.FindOneOptions{}).Decode(&findRes)
	if errors.Is(err, mongo.ErrNoDocuments) {
		// dog doesn't exist
		bsonDog, err := converters.ToBsonD(dog)
		if err != nil {
			return err
		}
		insertRes, err := engine.InsertOne(ctx, bsonDog)
		if err != nil {
			return err
		}
		log.Println("Inserted a single document with ID:", insertRes.InsertedID)
		return nil
	} else if err != nil {
		return err
	}
	// dog already exists - TODO: add warning
	log.Println("Document already exists")
	return nil
}
