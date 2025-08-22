package engine

import (
	"context"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

func (e *Engine) UpdateOne(ctx context.Context, filter bson.D, update bson.D, args ...interface{}) *mongo.UpdateResult {
	return nil
}
