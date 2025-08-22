package engine

import (
	"context"
	"go.mongodb.org/mongo-driver/mongo"
	"noSQL/catalog/internal/repository/mongodb"
)

type Engine struct {
	collection *mongo.Collection
}

func (e *Engine) GetQueryEngine(ctx context.Context) mongodb.QueryEngine {
	return e
}

func New(collection *mongo.Collection) *Engine {
	return &Engine{
		collection: collection,
	}
}
