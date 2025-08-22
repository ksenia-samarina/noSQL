package engine

import (
	"context"
	"go.mongodb.org/mongo-driver/mongo"
)

func (e *Engine) InsertMany(ctx context.Context, bson []interface{}, args ...interface{}) (*mongo.InsertManyResult, error) {
	res, err := e.collection.InsertMany(ctx, bson)
	if err != nil {
		return nil, err
	}
	return res, err
}
