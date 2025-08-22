package engine

import (
	"context"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

func (e *Engine) Find(ctx context.Context, filter bson.D, args ...interface{}) (*mongo.Cursor, error) {
	return e.collection.Find(ctx, filter)
}
