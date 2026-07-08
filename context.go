package main

import (
	"context"
	"fmt"
)

type contextKey struct{}

func clientFromContext(ctx context.Context) (*GoogleClient, error) {
	gc, ok := ctx.Value(contextKey{}).(*GoogleClient)
	if !ok || gc == nil {
		return nil, fmt.Errorf("google client not initialized")
	}
	return gc, nil
}
