package engine

import (
	"context"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

func (e *Engine) FindOne(ctx context.Context, filter bson.D, args ...interface{}) *mongo.SingleResult {
	return e.collection.FindOne(ctx, filter)
}
