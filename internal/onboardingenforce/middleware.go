package onboardingenforce

import (
	"net/http"

	"zion-english/internal/auth"
	"zion-english/internal/database"
	"zion-english/internal/onboarding"
)

func Middleware(db database.Service, conn onboarding.Connector, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		user := auth.GetUser(ctx)
		if user.Role != auth.RoleTeacher || user.ID <= 0 {
			next.ServeHTTP(w, r)
			return
		}

		pending, incomplete, err := PendingForTeacher(ctx, db, user.ID, conn)
		if err != nil {
			next.ServeHTTP(w, r)
			return
		}
		onSetupPage := pending && isSetupRequest(r)
		ctx = SetPending(ctx, pending, incomplete, onSetupPage)
		r = r.WithContext(ctx)

		if pending && isBlockedMutation(r) {
			http.Error(w, "Complete required onboarding steps before continuing.", http.StatusForbidden)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func isBlockedMutation(r *http.Request) bool {
	switch r.Method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return false
	default:
	}
	if mutationAllowed(r.URL.Path) {
		return false
	}
	return true
}

func isSetupRequest(r *http.Request) bool {
	switch r.Method {
	case http.MethodGet, http.MethodHead:
	default:
		return false
	}
	return setupPath(r.URL.Path)
}
