package onboardingenforce

import (
	"context"

	"zion-english/internal/onboarding"
)

type contextKey string

const (
	pendingKey     contextKey = "onboarding_enforce_pending"
	incompleteKey  contextKey = "onboarding_enforce_incomplete"
	onSetupPageKey contextKey = "onboarding_enforce_on_setup_page"
)

func SetPending(ctx context.Context, pending bool, incomplete []onboarding.Item, onSetupPage bool) context.Context {
	ctx = context.WithValue(ctx, pendingKey, pending)
	ctx = context.WithValue(ctx, incompleteKey, incomplete)
	ctx = context.WithValue(ctx, onSetupPageKey, onSetupPage)
	return ctx
}

func ShowBlockingModal(ctx context.Context) bool {
	if !Pending(ctx) {
		return false
	}
	onSetup, _ := ctx.Value(onSetupPageKey).(bool)
	return !onSetup
}

func Pending(ctx context.Context) bool {
	v, _ := ctx.Value(pendingKey).(bool)
	return v
}

func IncompleteItems(ctx context.Context) []onboarding.Item {
	v, _ := ctx.Value(incompleteKey).([]onboarding.Item)
	if v == nil {
		return nil
	}
	return v
}
