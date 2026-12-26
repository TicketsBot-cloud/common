package utils

import (
	"context"
	"time"
)

func DefaultContext() context.Context {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*3)
	// Callers only receive the context, so its deadline is what releases it.
	_ = cancel
	return ctx
}
