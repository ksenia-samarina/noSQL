package mongodb

import (
	"context"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type QueryEngine interface {
	FindOne(ctx context.Context, filter bson.D, args ...interface{}) *mongo.SingleResult
	InsertOne(ctx context.Context, bson bson.D, args ...interface{}) (*mongo.InsertOneResult, error)
	InsertMany(ctx context.Context, bson []interface{}, args ...interface{}) (*mongo.InsertManyResult, error)
	UpdateOne(ctx context.Context, filter bson.D, update bson.D, args ...interface{}) *mongo.UpdateResult
	DeleteOne(ctx context.Context, filter bson.D, args ...interface{}) *mongo.DeleteResult
	Find(ctx context.Context, filter bson.D, args ...interface{}) (*mongo.Cursor, error)
}

type QueryEngineProvider interface {
	GetQueryEngine(ctx context.Context) QueryEngine
}
