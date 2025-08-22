package engine

import (
	"context"

	"github.com/neo4j/neo4j-go-driver/v4/neo4j"
)

func (e *Engine) GetSession(ctx context.Context) (neo4j.Session, error) {
	return e.session, nil
}
