package onboarding

import (
	"context"
	"database/sql"
	"errors"

	"zion-english/internal/constants"
	"zion-english/internal/database"
	"zion-english/internal/database/queries"
	"zion-english/internal/featureflags"
	"zion-english/internal/teachers"
)

// Connector supplies Zoom and Google Calendar fields that depend on app services in cmd.
type Connector interface {
	IntegrationForTeacher(ctx context.Context, teacherID int64, roles []constants.TeacherRole) (zoomConnected, zoomShow, googleConnected, googleShow bool, err error)
}

func LoadInput(ctx context.Context, db database.Service, teacherID int64, conn Connector) (Input, error) {
	row, err := db.GetQueries().GetTeacherProfileByID(ctx, teacherID)
	if err != nil {
		return Input{}, err
	}

	avatarStatus, err := latestDocumentStatus(ctx, db, teacherID, constants.TeacherDocumentTypeAvatar)
	if err != nil {
		return Input{}, err
	}
	docsStatus, err := latestDocumentStatus(ctx, db, teacherID, constants.TeacherDocumentTypeDocument)
	if err != nil {
		return Input{}, err
	}
	resumeStatus, err := latestDocumentStatus(ctx, db, teacherID, constants.TeacherDocumentTypeResume)
	if err != nil {
		return Input{}, err
	}

	roleRows, err := db.GetQueries().GetTeacherRolesByTeacherID(ctx, teacherID)
	if err != nil {
		return Input{}, err
	}
	roles := teachers.StringsToRoles(roleRows)

	introStatus := ""
	introVisible, introUploadAllowed := featureflags.IntroVideoUploadAccess(ctx, db, roles)
	if introVisible {
		introRow, err := db.GetQueries().GetLatestTeacherIntroVideoByTeacherID(ctx, teacherID)
		if err == nil {
			introStatus = introRow.Status
		} else if !errors.Is(err, sql.ErrNoRows) {
			return Input{}, err
		}
	}
	introRequired := introVisible && (introUploadAllowed || introStatus != "")

	trainingTotal, err := db.GetQueries().CountTrainingMaterialsRequiredPublished(ctx)
	if err != nil {
		return Input{}, err
	}
	trainingCompleted, err := db.GetQueries().CountRequiredPublishedTrainingMaterialsCompletedByTeacher(ctx, teacherID)
	if err != nil {
		return Input{}, err
	}

	var zoomConnected, zoomShow, googleConnected, googleShow bool
	if conn != nil {
		zoomConnected, zoomShow, googleConnected, googleShow, err = conn.IntegrationForTeacher(ctx, teacherID, roles)
		if err != nil {
			return Input{}, err
		}
	}

	return Input{
		TeacherStatus:             constants.TeacherStatus(row.Status),
		AvatarStatus:              avatarStatus,
		DocsStatus:                docsStatus,
		ResumeStatus:              resumeStatus,
		IntroVideoStatus:          introStatus,
		IntroVideoRequired:        introRequired,
		TrainingRequiredCompleted: trainingCompleted,
		TrainingRequiredTotal:     trainingTotal,
		ZoomShow:                  zoomShow,
		ZoomConnected:             zoomConnected,
		GoogleShow:                googleShow,
		GoogleConnected:           googleConnected,
	}, nil
}

func latestDocumentStatus(ctx context.Context, db database.Service, teacherID int64, docType constants.TeacherDocumentType) (string, error) {
	rows, err := db.GetQueries().GetLatestTeacherDocumentStatusesByTeacherIDs(ctx, queries.GetLatestTeacherDocumentStatusesByTeacherIDsParams{
		Type:       string(docType),
		TeacherIds: []int64{teacherID},
	})
	if err != nil {
		return "", err
	}
	for _, row := range rows {
		if row.TeacherID == teacherID {
			return row.Status, nil
		}
	}
	return "", nil
}
