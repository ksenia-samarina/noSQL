package engine

import (
	"context"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

func (e *Engine) InsertOne(ctx context.Context, bson bson.D, args ...interface{}) (*mongo.InsertOneResult, error) {
	res, err := e.collection.InsertOne(ctx, bson)
	if err != nil {
		return nil, err
	}
	return res, err
}
