package cmd

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"zion-english/frontend"
	"zion-english/internal/auth"
	"zion-english/internal/calendar"
	"zion-english/internal/constants"
	"zion-english/internal/database/queries"
	"zion-english/internal/logs"
	"zion-english/internal/meetings"
	"zion-english/internal/notifications"
	"zion-english/internal/onboarding"
	"zion-english/internal/processor"
	"zion-english/internal/securityqa"
	"zion-english/internal/teachers"
	"zion-english/internal/utils"

	"go.uber.org/zap"
)

func teacherFilterParams(q, status, docsStatus, resumeStatus string, connectionZoom, connectionGoogle bool, connectionFilter, profilePictureFilter string) queries.CountTeachersFilteredParams {
	qNull := sql.NullString{String: q, Valid: q != ""}
	zoomFlag := int64(0)
	if connectionZoom {
		zoomFlag = 1
	}
	googleFlag := int64(0)
	if connectionGoogle {
		googleFlag = 1
	}
	return queries.CountTeachersFilteredParams{
		Column1:  q,
		Column2:  qNull,
		Column3:  qNull,
		Column4:  status,
		Column5:  status,
		Column6:  status,
		Column7:  status,
		Status:   status,
		Column9:  docsStatus,
		Column10: docsStatus,
		Column11: docsStatus,
		Column12: docsStatus,
		Column13: docsStatus,
		Column14: docsStatus,
		Status_2: docsStatus,
		Column16: resumeStatus,
		Column17: resumeStatus,
		Column18: resumeStatus,
		Column19: resumeStatus,
		Status_3: resumeStatus,
		Column21: zoomFlag,
		Column22: googleFlag,
		Column23: zoomFlag,
		Column24: googleFlag,
		Column25: connectionFilter,
		Column26: connectionFilter,
		Column27: connectionFilter,
		Column28: connectionFilter,
		Column29: profilePictureFilter,
		Column30: profilePictureFilter,
	}
}

func teacherDashboardCount(ctx context.Context, connectionFilter, docsStatus, resumeStatus, profilePictureFilter string) int64 {
	count, err := dbRO.GetQueries().CountTeachersFiltered(ctx, teacherFilterParams("", "", docsStatus, resumeStatus, false, false, connectionFilter, profilePictureFilter))
	if err != nil {
		return 0
	}
	return count
}

func parseConnectionCheckboxFilter(r *http.Request, name string) bool {
	return r.FormValue(name) == "1"
}

func parseTeacherDocsStatusFilter(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	if value == frontend.TeacherDocsFilterStatusNone || value == frontend.TeacherDocsFilterStatusMissingValid {
		return value
	}
	if constants.ValidTeacherDocumentStatus(value) {
		return value
	}
	return ""
}

func loadTeacherRoles(ctx context.Context, teacherID int64) ([]constants.TeacherRole, error) {
	rows, err := dbRO.GetQueries().GetTeacherRolesByTeacherID(ctx, teacherID)
	if err != nil {
		return nil, err
	}
	return teachers.StringsToRoles(rows), nil
}

func teacherHasAdminRole(roles []constants.TeacherRole) bool {
	return slices.Contains(roles, constants.TeacherRoleAdmin)
}

func teacherHasPendingAdminRoleGrant(ctx context.Context, teacherID int64) bool {
	_, err := dbRO.GetQueries().GetPendingTeacherAdminRoleRequestByTargetTeacherID(ctx, teacherID)
	return err == nil
}

func availableRoleOptions(assigned []constants.TeacherRole) []constants.TeacherRole {
	assignedSet := make(map[constants.TeacherRole]struct{}, len(assigned))
	for _, role := range assigned {
		assignedSet[role] = struct{}{}
	}
	options := make([]constants.TeacherRole, 0, len(constants.AllTeacherRoles()))
	for _, role := range constants.AllTeacherRoles() {
		if _, ok := assignedSet[role]; !ok {
			options = append(options, role)
		}
	}
	return options
}

func syncTeacherRoles(ctx context.Context, q *queries.Queries, teacherID int64, roles []constants.TeacherRole) error {
	if err := q.DeleteTeacherRolesByTeacherID(ctx, teacherID); err != nil {
		return err
	}
	for _, role := range roles {
		if err := q.InsertTeacherRole(ctx, queries.InsertTeacherRoleParams{
			TeacherID: teacherID,
			Role:      string(role),
		}); err != nil {
			return err
		}
	}
	return nil
}

func handleTeachersPath(w http.ResponseWriter, r *http.Request) {
	if id, ok := extractPathID(r, "teachers", "/hub"); ok {
		handleHubForTeacher(w, r, id)
		return
	}
	if id, ok := extractPathID(r, "teachers", "/edit"); ok {
		handleTeacherEdit(w, r, id)
		return
	}
	if id, ok := extractPathID(r, "teachers", "/final-report"); ok {
		handleTeacherFinalReport(w, r, id)
		return
	}
	if id, ok := extractPathID(r, "teachers", "/security-qa/reset"); ok {
		handleTeacherSecurityQAReset(w, r, id)
		return
	}
	if id, ok := extractPathID(r, "teachers", "/password"); ok {
		handleTeacherPassword(w, r, id)
		return
	}
	if id, ok := extractPathID(r, "teachers", "/view"); ok {
		handleTeacherView(w, r, id)
		return
	}
	HttpError(w, MsgNotFound, http.StatusNotFound)
}

func parseTeacherResignationFields(status, resignedAtRaw, resignedReasonRaw string) (resignedAt, resignedReason sql.NullString, err error) {
	if status != string(constants.TeacherStatusResigned) {
		return sql.NullString{}, sql.NullString{}, nil
	}
	reason := strings.TrimSpace(resignedReasonRaw)
	if reason == "" {
		return sql.NullString{}, sql.NullString{}, ErrTeacherResignationReasonRequired
	}
	dateRaw := strings.TrimSpace(resignedAtRaw)
	if dateRaw == "" {
		return sql.NullString{}, sql.NullString{}, ErrTeacherResignationDateRequired
	}
	normalized := utils.NormalizeDatePHT(dateRaw)
	if _, parseErr := utils.ParseDatePHT(normalized); parseErr != nil {
		return sql.NullString{}, sql.NullString{}, ErrInvalidDateFormat
	}
	return sql.NullString{String: normalized, Valid: true}, sql.NullString{String: reason, Valid: true}, nil
}

func handleTeacherView(w http.ResponseWriter, r *http.Request, teacherID int64) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}

	ctx := r.Context()
	data, err := buildTeacherViewData(ctx, teacherID, auth.GetRole(ctx), "")
	if err != nil {
		if errors.Is(err, ErrTeacherNotFound) {
			HttpError(w, MsgTeacherNotFound, http.StatusNotFound)
			return
		}
		if errors.Is(err, ErrFailedToLoadTeacherRoles) {
			HttpError(w, MsgFailedToLoadTeacherRoles, http.StatusInternalServerError)
			return
		}
		HttpError(w, MsgSomethingWrong, http.StatusInternalServerError)
		return
	}
	renderTeacherViewModal(w, r, data)
}

func buildTeacherViewData(ctx context.Context, teacherID int64, viewerRole auth.Role, initialTab string) (frontend.TeacherViewData, error) {
	row, err := dbRO.GetQueries().GetTeacherProfileByID(ctx, teacherID)
	if err != nil {
		return frontend.TeacherViewData{}, ErrTeacherNotFound
	}

	certifications := ""
	if row.Certifications.Valid {
		certifications = row.Certifications.String
	}
	sex := ""
	if row.Sex.Valid {
		sex = row.Sex.String
	}

	roleStrings, err := loadTeacherRoles(ctx, teacherID)
	if err != nil {
		return frontend.TeacherViewData{}, ErrFailedToLoadTeacherRoles
	}

	teacherName := utils.ComposePersonName(row.FirstName, row.MiddleName, row.LastName)
	zoomConnected, zoomConfigured, zoomVisible, zoomConnectionsAllowed := profileZoomStatus(ctx, teacherID)
	googleCalendarConnected, googleCalendarConfigured, googleCalendarVisible, googleCalendarConnectionsAllowed := profileGoogleCalendarStatus(ctx, teacherID)
	onboardingData := frontend.OnboardingChecklistData{}
	showOnboarding := false
	checklist, err := loadTeacherOnboardingChecklist(ctx, teacherID)
	if err == nil {
		completed, total := onboarding.Summary(checklist)
		showOnboarding = total > 0
		onboardingData = frontend.OnboardingChecklistData{
			Items:          frontend.MapOnboardingItems(checklist),
			CompletedCount: completed,
			TotalCount:     total,
			ShowSummary:    true,
		}
	}
	showResignationTab := row.Status == string(constants.TeacherStatusResigned)
	resignationDate := constants.DisplayNotSet
	resignationReason := constants.DisplayNotSet
	canDownloadFinalReport := false
	showFinalReportDisabledButton := false
	finalReportUnavailableMessage := ""
	finalReportStart := ""
	finalReportEnd := ""
	if showResignationTab {
		if row.ResignedReason.Valid && strings.TrimSpace(row.ResignedReason.String) != "" {
			resignationReason = row.ResignedReason.String
		}
		if !row.ResignedAt.Valid || row.ResignedAt.String == "" {
			finalReportUnavailableMessage = "Set a resignation date on Edit teacher to generate the final report."
		} else {
			if t, parseErr := utils.ParseDatePHT(row.ResignedAt.String); parseErr == nil && t != nil {
				resignationDate = utils.DatePHT(*t)
			} else {
				resignationDate = row.ResignedAt.String
			}
			start, end, rangeErr := utils.FinalReportRangeFromResignationDate(row.ResignedAt.String)
			if rangeErr != nil {
				finalReportUnavailableMessage = "Resignation date could not be mapped to a payroll cutoff period."
				showFinalReportDisabledButton = true
			} else {
				if startT, err := utils.ParseDatePHT(start); err == nil && startT != nil {
					finalReportStart = utils.DatePHT(*startT)
				}
				if endT, err := utils.ParseDatePHT(end); err == nil && endT != nil {
					finalReportEnd = utils.DatePHT(*endT)
				}
				recordCount, countErr := dbRO.GetQueries().CountClassRecordsByTeacherAndDateRange(ctx, queries.CountClassRecordsByTeacherAndDateRangeParams{
					TeacherID: teacherID,
					Date:      start,
					Date_2:    end,
				})
				if countErr != nil {
					finalReportUnavailableMessage = MsgSomethingWrong
					showFinalReportDisabledButton = true
				} else if recordCount == 0 {
					finalReportUnavailableMessage = MsgFinalReportNoRecords
					showFinalReportDisabledButton = true
				} else {
					canDownloadFinalReport = true
				}
			}
		}
	}

	securityQuestion := ""
	hasSecurityAnswer := false
	if sqRow, sqErr := dbRO.GetQueries().GetTeacherSecurityQAByID(ctx, teacherID); sqErr == nil {
		securityQuestion = sqRow.SecurityQuestion
		hasSecurityAnswer = securityqa.Configured(sqRow.SecurityQuestion, sqRow.SecurityAnswerHash)
	}

	return frontend.TeacherViewData{
		ID:                               strconv.FormatInt(teacherID, 10),
		Name:                             teacherName,
		Email:                            row.Email,
		FirstName:                        row.FirstName,
		MiddleName:                       row.MiddleName,
		LastName:                         row.LastName,
		Birthdate:                        row.Birthdate,
		Address:                          row.Address,
		JoiningDate:                      row.JoiningDate,
		MobileNumber:                     row.MobileNumber,
		Certifications:                   certifications,
		AssignedColor:                    row.AssignedColor,
		RatePerClass:                     row.RatePerClass,
		RateDurationMinutes:              row.RateDurationMinutes,
		Currency:                         row.Currency,
		DriveUrl:                         row.DriveUrl,
		Sex:                              sex,
		Status:                           constants.TeacherStatus(row.Status),
		Roles:                            roleStrings,
		Avatar:                           avatarWithTeacherRoles(buildTeacherAvatarProps(row), roleStrings, constants.TeacherStatus(row.Status)),
		ZoomConfigured:                   zoomConfigured,
		ZoomConnected:                    zoomConnected,
		ZoomIntegrationVisible:           zoomVisible,
		ZoomConnectionsAllowed:           zoomConnectionsAllowed,
		GoogleCalendarConfigured:         googleCalendarConfigured,
		GoogleCalendarConnected:          googleCalendarConnected,
		GoogleCalendarIntegrationVisible: googleCalendarVisible,
		GoogleCalendarConnectionsAllowed: googleCalendarConnectionsAllowed,
		Onboarding:                       onboardingData,
		ShowOnboarding:                   showOnboarding,
		ShowResignationTab:               showResignationTab,
		ResignationDate:                  resignationDate,
		ResignationReason:                resignationReason,
		FinalReportStart:                 finalReportStart,
		FinalReportEnd:                   finalReportEnd,
		CanDownloadFinalReport:           canDownloadFinalReport,
		FinalReportUnavailableMessage:    finalReportUnavailableMessage,
		ShowFinalReportDisabledButton:    showFinalReportDisabledButton,
		SecurityQuestion:                 securityQuestion,
		HasSecurityAnswer:                hasSecurityAnswer,
		CanResetSecurityQA:               auth.HasAdminAccess(viewerRole),
		CanChangeTeacherPassword:         auth.HasAdminAccess(viewerRole),
		InitialTab:                       initialTab,
	}, nil
}

func renderTeacherViewModal(w http.ResponseWriter, r *http.Request, data frontend.TeacherViewData) {
	writeHTML(w)
	if err := frontend.TeacherViewModal(data).Render(r.Context(), w); err != nil {
		logs.Log().Error("render teacher view modal", zap.Error(err))
	}
}

func handleTeachers(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}

	ctx := r.Context()
	q := r.URL.Query().Get("q")
	status := r.URL.Query().Get("status")
	docsStatus := parseTeacherDocsStatusFilter(r.URL.Query().Get("docsStatus"))
	resumeStatus := parseTeacherDocsStatusFilter(r.URL.Query().Get("resumeStatus"))
	connectionZoom := parseConnectionCheckboxFilter(r, "connectionZoom")
	connectionGoogle := parseConnectionCheckboxFilter(r, "connectionGoogle")
	connectionFilter := strings.TrimSpace(r.URL.Query().Get("connectionFilter"))
	if connectionFilter != "" && !constants.ValidTeacherConnectionFilter(connectionFilter) {
		connectionFilter = ""
	}
	if connectionFilter != "" {
		connectionZoom = false
		connectionGoogle = false
	}
	profilePictureFilter := strings.TrimSpace(r.URL.Query().Get("profilePictureFilter"))
	if profilePictureFilter != "" && !constants.ValidTeacherProfilePictureFilter(profilePictureFilter) {
		profilePictureFilter = ""
	}
	sort := parseListSort(r, frontend.ListSortKindTeacher)
	page := utils.ParsePageQuery(r)

	filter := teacherFilterParams(q, status, docsStatus, resumeStatus, connectionZoom, connectionGoogle, connectionFilter, profilePictureFilter)
	total, err := dbRO.GetQueries().CountTeachersFiltered(ctx, filter)
	if err != nil {
		HttpError(w, fmt.Sprintf("Failed to count teachers: %v", err), http.StatusInternalServerError)
		return
	}
	page.Total = total

	allTeachers, err := dbRO.GetQueries().GetTeachersFiltered(ctx, queries.GetTeachersFilteredParams{
		Column1:  filter.Column1,
		Column2:  filter.Column2,
		Column3:  filter.Column3,
		Column4:  filter.Column4,
		Column5:  filter.Column5,
		Column6:  filter.Column6,
		Column7:  filter.Column7,
		Status:   filter.Status,
		Column9:  filter.Column9,
		Column10: filter.Column10,
		Column11: filter.Column11,
		Column12: filter.Column12,
		Column13: filter.Column13,
		Column14: filter.Column14,
		Status_2: filter.Status_2,
		Column16: filter.Column16,
		Column17: filter.Column17,
		Column18: filter.Column18,
		Column19: filter.Column19,
		Status_3: filter.Status_3,
		Column21: filter.Column21,
		Column22: filter.Column22,
		Column23: filter.Column23,
		Column24: filter.Column24,
		Column25: filter.Column25,
		Column26: filter.Column26,
		Column27: filter.Column27,
		Column28: filter.Column28,
		Column29: filter.Column29,
		Column30: filter.Column30,
		Limit:    total,
		Offset:   0,
	})
	if err != nil {
		HttpError(w, fmt.Sprintf("Failed to fetch teachers: %v", err), http.StatusInternalServerError)
		return
	}
	if isDefaultListSort(sort, frontend.ListSortKindTeacher) {
		sortTeacherRowsDefault(allTeachers)
	} else {
		sortTeacherRows(allTeachers, sort)
	}
	teachers := paginateSlice(allTeachers, page)

	teacherIDs := make([]int64, len(teachers))
	for i, t := range teachers {
		teacherIDs[i] = t.ID
	}

	docsStatusByTeacher := make(map[int64]string)
	resumeStatusByTeacher := make(map[int64]string)
	rolesByTeacher := make(map[int64][]constants.TeacherRole)
	zoomConnectedByTeacher := make(map[int64]bool)
	googleConnectedByTeacher := make(map[int64]bool)
	if len(teacherIDs) > 0 {
		docRows, err := dbRO.GetQueries().GetLatestTeacherDocumentStatusesByTeacherIDs(ctx, queries.GetLatestTeacherDocumentStatusesByTeacherIDsParams{
			Type:       string(constants.TeacherDocumentTypeDocument),
			TeacherIds: teacherIDs,
		})
		if err != nil {
			HttpError(w, fmt.Sprintf("Failed to fetch teacher document status: %v", err), http.StatusInternalServerError)
			return
		}
		for _, row := range docRows {
			if _, ok := docsStatusByTeacher[row.TeacherID]; !ok {
				docsStatusByTeacher[row.TeacherID] = row.Status
			}
		}

		resumeRows, err := dbRO.GetQueries().GetLatestTeacherDocumentStatusesByTeacherIDs(ctx, queries.GetLatestTeacherDocumentStatusesByTeacherIDsParams{
			Type:       string(constants.TeacherDocumentTypeResume),
			TeacherIds: teacherIDs,
		})
		if err != nil {
			HttpError(w, fmt.Sprintf("Failed to fetch teacher resume status: %v", err), http.StatusInternalServerError)
			return
		}
		for _, row := range resumeRows {
			if _, ok := resumeStatusByTeacher[row.TeacherID]; !ok {
				resumeStatusByTeacher[row.TeacherID] = row.Status
			}
		}

		roleRows, err := dbRO.GetQueries().GetTeacherRolesByTeacherIDs(ctx, teacherIDs)
		if err != nil {
			HttpError(w, fmt.Sprintf("Failed to fetch teacher roles: %v", err), http.StatusInternalServerError)
			return
		}
		for _, row := range roleRows {
			rolesByTeacher[row.TeacherID] = append(rolesByTeacher[row.TeacherID], constants.TeacherRole(row.Role))
		}

		serviceRows, err := dbRO.GetQueries().GetTeacherMeetingServicesByTeacherIDs(ctx, teacherIDs)
		if err != nil {
			HttpError(w, fmt.Sprintf("Failed to fetch teacher connections: %v", err), http.StatusInternalServerError)
			return
		}
		for _, row := range serviceRows {
			switch row.Service {
			case meetings.ServiceZoom:
				zoomConnectedByTeacher[row.TeacherID] = true
			case calendar.ServiceGoogleCalendar:
				googleConnectedByTeacher[row.TeacherID] = true
			}
		}
	}

	viewTeachers := make([]frontend.TeacherItem, len(teachers))
	for i, t := range teachers {
		teacherName := utils.ComposePersonName(t.FirstName, t.MiddleName, t.LastName)
		viewTeachers[i] = frontend.TeacherItem{
			ID:                      strconv.FormatInt(t.ID, 10),
			Name:                    teacherName,
			Birthdate:               t.Birthdate,
			Address:                 t.Address,
			JoiningDate:             t.JoiningDate,
			MobileNumber:            t.MobileNumber,
			Email:                   t.Email,
			Certifications:          t.Certifications.String,
			AssignedColor:           t.AssignedColor,
			RatePerClass:            t.RatePerClass,
			Currency:                t.Currency,
			DriveUrl:                t.DriveUrl,
			Sex:                     t.Sex.String,
			Status:                  constants.TeacherStatus(t.Status),
			DocsStatus:              constants.TeacherDocumentStatus(docsStatusByTeacher[t.ID]),
			ResumeStatus:            constants.TeacherDocumentStatus(resumeStatusByTeacher[t.ID]),
			Roles:                   rolesByTeacher[t.ID],
			ZoomConnected:           zoomConnectedByTeacher[t.ID],
			GoogleCalendarConnected: googleConnectedByTeacher[t.ID],
			Deleted:                 t.Deleted != 0,
			CreatedAt:               utils.FormatNullDateTimeSecondsPHT(t.CreatedAt),
			Avatar: avatarWithTeacherRoles(buildTeacherListAvatarProps(
				t.ID, t.FirstName, t.MiddleName, t.LastName, t.AssignedColor, t.ProfilePicture,
			), rolesByTeacher[t.ID], constants.TeacherStatus(t.Status)),
		}
	}

	params := listQueryParamsWithSort(r, frontend.ListSortKindTeacher)
	writeHTML(w)
	frontend.Teachers(frontend.TeacherData{
		Teachers:               viewTeachers,
		Query:                  q,
		Status:                 constants.TeacherFilterStatus(status),
		DocsStatusFilter:       docsStatus,
		ResumeStatusFilter:     resumeStatus,
		ConnectionZoomFilter:   connectionZoom,
		ConnectionGoogleFilter: connectionGoogle,
		ConnectionFilter:       connectionFilter,
		ProfilePictureFilter:   profilePictureFilter,
		SortBy:                 sort.By,
		SortOrder:              string(sort.Order),
		PageNumber:             page.Number,
		PageTotalPages:         page.TotalPages(),
		PageTotal:              page.Total,
		PrevURL:                utils.BuildPageURLAt(utils.URL("/teachers"), page.Number-1, page.Size, params),
		NextURL:                utils.BuildPageURLAt(utils.URL("/teachers"), page.Number+1, page.Size, params),
		HasPrev:                page.HasPrev(),
		HasNext:                page.HasNext(),
		FilterPath:             utils.URL("/teachers"),
	}).Render(ctx, w)
}

func handleTeacherEdit(w http.ResponseWriter, r *http.Request, teacherID int64) {
	ctx := r.Context()
	actorRole := auth.GetRole(ctx)

	existing, err := dbRO.GetQueries().GetTeacherFullByID(ctx, teacherID)
	if err != nil {
		HttpError(w, MsgTeacherNotFound, http.StatusNotFound)
		return
	}
	if existing.Deleted != 0 {
		HttpError(w, MsgTeacherNotFound, http.StatusNotFound)
		return
	}

	existingRoles, err := loadTeacherRoles(ctx, teacherID)
	if err != nil {
		HttpError(w, MsgFailedToLoadTeacherRoles, http.StatusInternalServerError)
		return
	}
	targetHasAdmin := teacherHasAdminRole(existingRoles)
	canManageRoles := teachers.CanManageTeacherRoles(string(actorRole), targetHasAdmin)
	canManageStatus := auth.HasAdminAccess(actorRole)

	if r.Method == http.MethodGet {
		template := ""
		if existing.Template.Valid {
			template = existing.Template.String
		}
		resignedAt := ""
		if existing.ResignedAt.Valid {
			resignedAt = existing.ResignedAt.String
		} else if existing.Status == string(constants.TeacherStatusResigned) {
			resignedAt = utils.TodayPHT()
		}
		resignedReason := ""
		if existing.ResignedReason.Valid {
			resignedReason = existing.ResignedReason.String
		}
		securityQuestion := ""
		hasSecurityAnswer := false
		if sqRow, sqErr := dbRO.GetQueries().GetTeacherSecurityQAByID(ctx, teacherID); sqErr == nil {
			securityQuestion = sqRow.SecurityQuestion
			hasSecurityAnswer = securityqa.Configured(sqRow.SecurityQuestion, sqRow.SecurityAnswerHash)
		}
		writeHTML(w)
		frontend.EditTeacher(frontend.EditTeacherData{
			ID:                     strconv.FormatInt(teacherID, 10),
			FirstName:              existing.FirstName,
			MiddleName:             existing.MiddleName,
			LastName:               existing.LastName,
			Birthdate:              existing.Birthdate,
			Address:                existing.Address,
			JoiningDate:            existing.JoiningDate,
			MobileNumber:           existing.MobileNumber,
			Email:                  existing.Email,
			Certifications:         existing.Certifications.String,
			AssignedColor:          existing.AssignedColor,
			RatePerClass:           existing.RatePerClass,
			RateDurationMinutes:    existing.RateDurationMinutes,
			Currency:               existing.Currency,
			DriveUrl:               existing.DriveUrl,
			Sex:                    existing.Sex.String,
			Template:               template,
			CanManageRoles:         canManageRoles,
			CanManageStatus:        canManageStatus,
			Status:                 constants.TeacherStatus(existing.Status),
			ResignedAt:             resignedAt,
			ResignedReason:         resignedReason,
			DefaultResignationDate: utils.TodayPHT(),
			Roles:                  existingRoles,
			RoleOptions:            availableRoleOptions(existingRoles),
			PendingAdminRoleGrant:  teacherHasPendingAdminRoleGrant(ctx, teacherID),
			SecurityQuestion:       securityQuestion,
			HasSecurityAnswer:      hasSecurityAnswer,
		}).Render(ctx, w)
		return
	}

	if !requireMethod(w, r, http.MethodPost) {
		return
	}

	if err := r.ParseForm(); err != nil {
		sendErrorLog(w, fmt.Sprintf("Invalid request: %v", err))
		return
	}

	req, err := parseTeacherForm(r, false)
	if err != nil {
		sendErrorLog(w, err.Error())
		return
	}

	if err := validateTeacherFields(&req); err != nil {
		sendErrorLog(w, err.Error())
		return
	}

	template := strings.TrimSpace(r.FormValue("template"))
	if err := processor.ValidateSheetTemplate(template); err != nil {
		sendErrorLog(w, err.Error())
		return
	}

	mobileCount, err := dbRO.GetQueries().GetTeacherCountByMobileExcludingID(ctx, queries.GetTeacherCountByMobileExcludingIDParams{
		MobileNumber: req.MobileNumber,
		ID:           teacherID,
	})
	if err != nil || mobileCount > 0 {
		sendErrorLog(w, "a teacher with this mobile number already exists")
		return
	}

	emailCount, err := dbRO.GetQueries().GetTeacherCountByEmailExcludingID(ctx, queries.GetTeacherCountByEmailExcludingIDParams{
		Email: req.Email,
		ID:    teacherID,
	})
	if err != nil || emailCount > 0 {
		sendErrorLog(w, "a teacher with this email already exists")
		return
	}

	submittedStatus := existing.Status
	if canManageStatus {
		status := strings.TrimSpace(r.FormValue("status"))
		if !constants.ValidTeacherStatus(status) {
			sendErrorLog(w, "invalid teacher status")
			return
		}
		submittedStatus = status
	}

	var submittedRoles []constants.TeacherRole
	var rolesToSync []constants.TeacherRole
	var pendingAdminGrant bool
	if canManageRoles {
		submittedRoles, err = teachers.ParseTeacherRoles(r.Form["roles"])
		if err != nil {
			sendErrorLog(w, err.Error())
			return
		}
		if err := teachers.ValidateRoleAssignment(string(actorRole), targetHasAdmin, submittedRoles); err != nil {
			sendErrorLog(w, err.Error())
			return
		}
		pendingAdminGrant = teachers.AdminRoleGrantNeedsApproval(string(actorRole), existingRoles, submittedRoles)
		rolesToSync = submittedRoles
		if pendingAdminGrant {
			rolesToSync = teachers.RolesWithoutAdmin(submittedRoles)
		}
	}

	tx, err := dbRW.GetDB().BeginTx(ctx, nil)
	if err != nil {
		sendErrorLog(w, MsgFailedToStartTransaction)
		return
	}
	defer tx.Rollback()

	qtx := dbRW.GetQueries().WithTx(tx)

	err = qtx.UpdateTeacherBySuperuser(ctx, queries.UpdateTeacherBySuperuserParams{
		FirstName:           req.FirstName,
		MiddleName:          req.MiddleName,
		LastName:            req.LastName,
		Birthdate:           req.Birthdate,
		Address:             req.Address,
		JoiningDate:         req.JoiningDate,
		MobileNumber:        req.MobileNumber,
		Email:               req.Email,
		Certifications:      sql.NullString{String: req.Certifications, Valid: req.Certifications != ""},
		AssignedColor:       req.AssignedColor,
		RatePerClass:        req.RatePerClass,
		RateDurationMinutes: req.RateDurationMinutes,
		Currency:            req.Currency,
		DriveUrl:            req.DriveUrl,
		Sex:                 sql.NullString{String: req.Sex, Valid: req.Sex != ""},
		Template:            sql.NullString{String: template, Valid: template != ""},
		ID:                  teacherID,
	})
	if err != nil {
		sendErrorLog(w, err.Error())
		return
	}

	if canManageStatus {
		resignedAt, resignedReason, err := parseTeacherResignationFields(submittedStatus, r.FormValue("resignedAt"), r.FormValue("resignedReason"))
		if err != nil {
			sendErrorLog(w, err.Error())
			return
		}
		if err := qtx.UpdateTeacherStatus(ctx, queries.UpdateTeacherStatusParams{
			Status:         submittedStatus,
			ResignedAt:     resignedAt,
			ResignedReason: resignedReason,
			ID:             teacherID,
		}); err != nil {
			sendErrorLog(w, err.Error())
			return
		}
	}

	if canManageRoles {
		if err := syncTeacherRoles(ctx, qtx, teacherID, rolesToSync); err != nil {
			sendErrorLog(w, err.Error())
			return
		}
		if pendingAdminGrant {
			requester := auth.GetUser(ctx)
			if err := qtx.DeletePendingTeacherAdminRoleRequestByTarget(ctx, teacherID); err != nil {
				sendErrorLog(w, err.Error())
				return
			}
			if err := qtx.InsertTeacherAdminRoleRequest(ctx, queries.InsertTeacherAdminRoleRequestParams{
				TargetTeacherID:      teacherID,
				RequestedByTeacherID: requester.ID,
			}); err != nil {
				sendErrorLog(w, err.Error())
				return
			}
		} else if actorRole == auth.RoleSuperuser && teachers.HasRole(submittedRoles, constants.TeacherRoleAdmin) {
			if err := qtx.DeletePendingTeacherAdminRoleRequestByTarget(ctx, teacherID); err != nil {
				sendErrorLog(w, err.Error())
				return
			}
		} else if actorRole == auth.RoleAdmin && !teachers.HasRole(submittedRoles, constants.TeacherRoleAdmin) {
			if err := qtx.DeletePendingTeacherAdminRoleRequestByTarget(ctx, teacherID); err != nil {
				sendErrorLog(w, err.Error())
				return
			}
		}
	}

	existingSQ, sqErr := qtx.GetTeacherSecurityQAByID(ctx, teacherID)
	if sqErr != nil {
		sendErrorLog(w, MsgTeacherNotFound)
		return
	}
	if err := applyTeacherSecurityQAFromForm(ctx, qtx, teacherID, &req, existingSQ); err != nil {
		sendErrorLog(w, err.Error())
		return
	}

	if err := tx.Commit(); err != nil {
		sendErrorLog(w, err.Error())
		return
	}

	updated, err := dbRO.GetQueries().GetTeacherFullByID(ctx, teacherID)
	if err != nil {
		sendErrorLog(w, err.Error())
		return
	}
	auditMessage := formatTeacherAudit(existing, updated)
	if canManageRoles {
		if roleDiff := teachers.FormatRoleDiff(existingRoles, rolesToSync); roleDiff != "" {
			auditMessage += "; roles: " + roleDiff
		}
		if pendingAdminGrant {
			auditMessage += "; roles: admin grant pending superuser approval"
		}
	}
	insertAuditLogAs(ctx, auth.GetUser(ctx), "teachers", auditMessage)
	teacherName := utils.ComposePersonName(updated.FirstName, updated.MiddleName, updated.LastName)
	notifyTeacher(ctx, teacherID, teacherName, auth.GetUser(ctx), notifications.KindProfileUpdated,
		"Your profile was updated by an administrator", "")

	successMsg := "Teacher updated successfully!"
	if pendingAdminGrant {
		successMsg = MsgAdminRoleGrantPending
	}
	if err := respondFormMutation(w, successMsg, "/teachers"); err != nil {
		sendErrorLog(w, err.Error())
	}
}
