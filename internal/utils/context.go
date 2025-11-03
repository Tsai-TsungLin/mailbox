package utils

import "context"

// HandleContext 確保 context 不為 nil
func HandleContext(ctx context.Context) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return ctx
}
