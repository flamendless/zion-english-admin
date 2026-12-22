package securityqa

import (
	"net/http"
	"strings"

	"zion-english/internal/auth"
	"zion-english/internal/constants"
	"zion-english/internal/database"
	"zion-english/internal/utils"
)

func Middleware(db database.Service, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		user := auth.GetUser(ctx)
		if user.Role != auth.RoleTeacher || user.ID <= 0 {
			next.ServeHTTP(w, r)
			return
		}

		pending, err := PendingForTeacher(ctx, db, user.ID)
		if err != nil {
			next.ServeHTTP(w, r)
			return
		}
		ctx = SetPending(ctx, pending)
		r = r.WithContext(ctx)

		if pending && isBlockedMutation(r) {
			http.Error(w, "Complete your security question and answer before continuing.", http.StatusForbidden)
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

func mutationAllowed(path string) bool {
	base := strings.TrimSuffix(utils.BasePath(), "/")
	if base != "" && base != "/" {
		if strings.HasPrefix(path, base) {
			path = strings.TrimPrefix(path, base)
			if path == "" {
				path = "/"
			}
		}
	}
	path = strings.TrimSuffix(path, "/")
	if path == "" {
		path = "/"
	}
	switch path {
	case "/security-qa", "/auth/logout":
		return true
	default:
		return false
	}
}

func TeacherStatusApproved(status string) bool {
	return status == string(constants.TeacherStatusApproved)
}