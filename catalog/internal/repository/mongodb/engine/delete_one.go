package engine

import (
	"context"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

func (e *Engine) DeleteOne(ctx context.Context, filter bson.D, args ...interface{}) *mongo.DeleteResult {
	return nil
}
