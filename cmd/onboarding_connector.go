package cmd

import (
	"context"

	"zion-english/internal/constants"
	"zion-english/internal/featureflags"
)

type cmdOnboardingConnector struct{}

func (cmdOnboardingConnector) IntegrationForTeacher(ctx context.Context, teacherID int64, roles []constants.TeacherRole) (zoomConnected, zoomShow, googleConnected, googleShow bool, err error) {
	zc, zoomConfigured, _, _ := profileZoomStatus(ctx, teacherID)
	gc, googleConfigured, _, _ := profileGoogleCalendarStatus(ctx, teacherID)
	zoomVisible := featureflags.IsVisibleToTeacherRoles(ctx, dbRO, constants.FeatureFlagIntegrationZoom, roles)
	googleVisible := featureflags.IsVisibleToTeacherRoles(ctx, dbRO, constants.FeatureFlagIntegrationGoogleCalendar, roles)
	zoomShow = zoomConfigured && (zc || zoomVisible)
	googleShow = googleConfigured && (gc || googleVisible)
	return zc, zoomShow, gc, googleShow, nil
}

var onboardingConnector cmdOnboardingConnector
