package securityqa

import "context"

type contextKey string

const pendingKey contextKey = "security_qa_pending"

func SetPending(ctx context.Context, pending bool) context.Context {
	return context.WithValue(ctx, pendingKey, pending)
}

func Pending(ctx context.Context) bool {
	v, _ := ctx.Value(pendingKey).(bool)
	return v
}