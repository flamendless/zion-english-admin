package frontend

import (
	"context"

	"zion-english/internal/auth"
	"zion-english/internal/utils"
)

func TeacherProfileViewURL(ctx context.Context, teacherID string) string {
	if teacherID == "" || !auth.HasAdminAccess(auth.GetRole(ctx)) {
		return ""
	}
	return utils.URL("/teachers/" + teacherID + "/view")
}