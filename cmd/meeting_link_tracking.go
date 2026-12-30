package cmd

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"zion-english/frontend"
	"zion-english/internal/auth"
	"zion-english/internal/constants"
	"zion-english/internal/database/queries"
	"zion-english/internal/logs"
	"zion-english/internal/meetinglinktrack"
	"zion-english/internal/utils"

	"go.uber.org/zap"
)

type meetingLinkEventRequest struct {
	ScheduledClassID int64  `json:"scheduled_class_id"`
	Provider         string `json:"provider"`
	Action           string `json:"action"`
}

type meetingLinkEventFilters struct {
	teacherID int64
	provider  string
	action    string
	startDate string
	endDate   string
}

func handlePostMeetingLinkEvent(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodPost) {
		return
	}
	var req meetingLinkEventRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}
	if req.ScheduledClassID <= 0 {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}
	provider := strings.TrimSpace(req.Provider)
	action := strings.TrimSpace(req.Action)
	if !constants.ValidMeetingLinkProvider(provider) {
		http.Error(w, meetinglinktrack.ErrInvalidProvider.Error(), http.StatusBadRequest)
		return
	}
	if !constants.ValidMeetingLinkAction(action) {
		http.Error(w, meetinglinktrack.ErrInvalidAction.Error(), http.StatusBadRequest)
		return
	}
	if provider == string(constants.MeetingLinkProviderGoogleCalendar) && action == string(constants.MeetingLinkActionClick) {
		http.Error(w, meetinglinktrack.ErrGoogleCalendarClick.Error(), http.StatusBadRequest)
		return
	}

	ctx := r.Context()
	row, err := dbRO.GetQueries().GetScheduledClassByID(ctx, req.ScheduledClassID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, MsgNotFound, http.StatusNotFound)
			return
		}
		logs.Log().Error("load scheduled class for meeting link event", zap.Error(err))
		http.Error(w, MsgSomethingWrong, http.StatusInternalServerError)
		return
	}
	if !canRecordMeetingLinkEvent(ctx, row.TeacherID) {
		http.Error(w, MsgForbidden, http.StatusForbidden)
		return
	}

	if err := dbRW.GetQueries().InsertTeacherMeetingLinkEvent(ctx, queries.InsertTeacherMeetingLinkEventParams{
		TeacherID:        row.TeacherID,
		ScheduledClassID: req.ScheduledClassID,
		Provider:         provider,
		Action:           action,
	}); err != nil {
		logs.Log().Error("insert meeting link event", zap.Error(err))
		http.Error(w, MsgSomethingWrong, http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func canRecordMeetingLinkEvent(ctx context.Context, classTeacherID int64) bool {
	role := auth.GetRole(ctx)
	if auth.HasAdminAccess(role) {
		return true
	}
	if !auth.IsTeacherScoped(role) {
		return false
	}
	user := auth.GetUser(ctx)
	return user.ID > 0 && user.ID == classTeacherID
}

func handleMeetingLinkTracking(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}
	ctx := r.Context()
	page := utils.ParsePageQuery(r)
	filters, err := parseMeetingLinkEventFilters(r)
	if err != nil {
		HttpError(w, err.Error(), http.StatusBadRequest)
		return
	}

	countParams, listParams := meetingLinkEventQueryParams(filters, int64(page.Size), int64((page.Number-1)*page.Size))
	total, err := dbRO.GetQueries().CountTeacherMeetingLinkEventsFiltered(ctx, countParams)
	if err != nil {
		HttpError(w, "Failed to count meeting link events", http.StatusInternalServerError)
		return
	}
	page.Total = total
	rows, err := dbRO.GetQueries().ListTeacherMeetingLinkEventsFiltered(ctx, listParams)
	if err != nil {
		HttpError(w, "Failed to load meeting link events", http.StatusInternalServerError)
		return
	}

	items := make([]frontend.MeetingLinkTrackingItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, mapMeetingLinkTrackingItem(row))
	}
	pag := frontend.BuildPaginationData(page.Number, page.Size, page.Total)
	prevURL := ""
	nextURL := ""
	if pag.HasPrev {
		prevURL = meetingLinkTrackingPageURL(pag.PrevPage, filters)
	}
	if pag.HasNext {
		nextURL = meetingLinkTrackingPageURL(pag.NextPage, filters)
	}

	writeHTML(w)
	if err := frontend.MeetingLinkTracking(frontend.MeetingLinkTrackingData{
		Items:      items,
		TeacherID:  filters.teacherID,
		Provider:   constants.MeetingLinkProvider(filters.provider),
		Action:     constants.MeetingLinkAction(filters.action),
		StartDate:  filters.startDate,
		EndDate:    filters.endDate,
		Pagination: pag,
		PrevURL:    prevURL,
		NextURL:    nextURL,
		FilterURL:  utils.URL("/meeting-link-tracking"),
	}).Render(ctx, w); err != nil {
		HttpError(w, err.Error(), http.StatusInternalServerError)
	}
}

func parseMeetingLinkEventFilters(r *http.Request) (meetingLinkEventFilters, error) {
	teacherID, err := parseOptionalTeacherFilterID(r.URL.Query().Get("teacherId"))
	if err != nil {
		return meetingLinkEventFilters{}, err
	}
	return meetingLinkEventFilters{
		teacherID: teacherID,
		provider:  strings.TrimSpace(r.URL.Query().Get("provider")),
		action:    strings.TrimSpace(r.URL.Query().Get("action")),
		startDate: utils.NormalizeDatePHT(r.URL.Query().Get("startDate")),
		endDate:   utils.NormalizeDatePHT(r.URL.Query().Get("endDate")),
	}, nil
}

func meetingLinkEventQueryParams(f meetingLinkEventFilters, limit, offset int64) (queries.CountTeacherMeetingLinkEventsFilteredParams, queries.ListTeacherMeetingLinkEventsFilteredParams) {
	endBound := f.endDate
	if endBound != "" {
		endBound = endBound + " 23:59:59"
	}
	count := queries.CountTeacherMeetingLinkEventsFilteredParams{
		Column1:     f.teacherID,
		TeacherID:   f.teacherID,
		Column3:     f.provider,
		Provider:    f.provider,
		Column5:     f.action,
		Action:      f.action,
		Column7:     f.startDate,
		ClickedAt:   f.startDate,
		Column9:     f.endDate,
		ClickedAt_2: endBound,
	}
	list := queries.ListTeacherMeetingLinkEventsFilteredParams{
		Column1:     count.Column1,
		TeacherID:   count.TeacherID,
		Column3:     count.Column3,
		Provider:    count.Provider,
		Column5:     count.Column5,
		Action:      count.Action,
		Column7:     count.Column7,
		ClickedAt:   count.ClickedAt,
		Column9:     count.Column9,
		ClickedAt_2: count.ClickedAt_2,
		Limit:       limit,
		Offset:      offset,
	}
	return count, list
}

func mapMeetingLinkTrackingItem(row queries.ListTeacherMeetingLinkEventsFilteredRow) frontend.MeetingLinkTrackingItem {
	provider := constants.MeetingLinkProvider(row.Provider)
	action := constants.MeetingLinkAction(row.Action)
	classWhen := row.ScheduledDate
	if norm := utils.NormalizeDatePHT(row.ScheduledDate); norm != "" {
		classWhen = norm
	}
	if row.StartTime.Valid && strings.TrimSpace(row.StartTime.String) != "" {
		classWhen = classWhen + " " + strings.TrimSpace(row.StartTime.String)
	}
	return frontend.MeetingLinkTrackingItem{
		ID:               strconv.FormatInt(row.ID, 10),
		TeacherID:        strconv.FormatInt(row.TeacherID, 10),
		TeacherName:      utils.ComposePersonName(row.TeacherFirstName, row.TeacherMiddleName, row.TeacherLastName),
		TeacherAvatar:    buildTeacherListAvatarProps(row.TeacherID, row.TeacherFirstName, row.TeacherMiddleName, row.TeacherLastName, row.TeacherAssignedColor, row.TeacherProfilePicture),
		StudentName:      row.StudentName,
		StudentNumber:    meetingLinkStudentNumber(row.StudentNumber),
		ScheduledClassID: strconv.FormatInt(row.ScheduledClassID, 10),
		ClassWhenLabel:   classWhen,
		Provider:         provider,
		Action:           action,
		ClickedAtLabel:   formatMeetingLinkTimestamp(row.ClickedAt),
	}
}

func formatMeetingLinkTimestamp(raw string) string {
	return formatPaymentTimestamp(raw)
}

func meetingLinkStudentNumber(v sql.NullString) string {
	if v.Valid {
		return v.String
	}
	return ""
}

func meetingLinkTrackingPageURL(page int, f meetingLinkEventFilters) string {
	q := fmt.Sprintf("page=%d", page)
	if f.teacherID > 0 {
		q += fmt.Sprintf("&teacherId=%d", f.teacherID)
	}
	if f.provider != "" {
		q += "&provider=" + f.provider
	}
	if f.action != "" {
		q += "&action=" + f.action
	}
	if f.startDate != "" {
		q += "&startDate=" + f.startDate
	}
	if f.endDate != "" {
		q += "&endDate=" + f.endDate
	}
	return utils.URL("/meeting-link-tracking?" + q)
}
