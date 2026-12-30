package cmd

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"zion-english/frontend"
	"zion-english/internal/auth"
	"zion-english/internal/constants"
	"zion-english/internal/database/queries"
	"zion-english/internal/logs"
	"zion-english/internal/teacheractivity"
	"zion-english/internal/utils"

	"go.uber.org/zap"
)

const (
	teacherActivityMaxBatchSize   = 20
	teacherActivityMaxPagePathLen = 500
	teacherActivityMaxLabelLen    = 200
	teacherActivityMaxTargetLen   = 500
	teacherActivityMaxMetadataLen = 1024
)

type teacherActivityEventPayload struct {
	EventType   string          `json:"event_type"`
	PagePath    string          `json:"page_path"`
	ElementKind string          `json:"element_kind"`
	Label       string          `json:"label"`
	TargetPath  string          `json:"target_path"`
	Metadata    json.RawMessage `json:"metadata"`
}

type teacherActivityBatchRequest struct {
	Events []teacherActivityEventPayload `json:"events"`
}

type teacherActivityFilters struct {
	teacherID int64
	eventType string
	pagePathQ string
	startDate string
	endDate   string
}

func handlePostTeacherActivityEvents(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodPost) {
		return
	}
	ctx := r.Context()
	if !auth.IsTeacherScoped(auth.GetRole(ctx)) {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	user := auth.GetUser(ctx)
	if user.ID <= 0 {
		http.Error(w, MsgForbidden, http.StatusForbidden)
		return
	}

	var req teacherActivityBatchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}
	if len(req.Events) == 0 {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if len(req.Events) > teacherActivityMaxBatchSize {
		http.Error(w, teacheractivity.ErrBatchTooLarge.Error(), http.StatusBadRequest)
		return
	}

	for _, ev := range req.Events {
		params, err := validateTeacherActivityEvent(ev)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		params.TeacherID = user.ID
		if err := dbRW.GetQueries().InsertTeacherActivityEvent(ctx, params); err != nil {
			logs.Log().Error("insert teacher activity event", zap.Error(err))
			http.Error(w, MsgSomethingWrong, http.StatusInternalServerError)
			return
		}
	}
	w.WriteHeader(http.StatusNoContent)
}

func validateTeacherActivityEvent(ev teacherActivityEventPayload) (queries.InsertTeacherActivityEventParams, error) {
	eventType := strings.TrimSpace(ev.EventType)
	pagePath := strings.TrimSpace(ev.PagePath)
	label := strings.TrimSpace(ev.Label)
	elementKind := strings.TrimSpace(ev.ElementKind)
	targetPath := strings.TrimSpace(ev.TargetPath)

	if !constants.ValidTeacherActivityEventType(eventType) {
		return queries.InsertTeacherActivityEventParams{}, teacheractivity.ErrInvalidEventType
	}
	if !constants.ValidTeacherActivityElementKind(elementKind) {
		return queries.InsertTeacherActivityEventParams{}, teacheractivity.ErrInvalidElementKind
	}
	if pagePath == "" {
		return queries.InsertTeacherActivityEventParams{}, teacheractivity.ErrPagePathRequired
	}
	if label == "" {
		return queries.InsertTeacherActivityEventParams{}, teacheractivity.ErrLabelRequired
	}
	if len(pagePath) > teacherActivityMaxPagePathLen ||
		len(label) > teacherActivityMaxLabelLen ||
		len(targetPath) > teacherActivityMaxTargetLen {
		return queries.InsertTeacherActivityEventParams{}, teacheractivity.ErrFieldTooLong
	}

	var elementKindNull sql.NullString
	if elementKind != "" {
		elementKindNull = sql.NullString{String: elementKind, Valid: true}
	}
	var targetPathNull sql.NullString
	if targetPath != "" {
		targetPathNull = sql.NullString{String: targetPath, Valid: true}
	}
	var metadataNull sql.NullString
	if len(ev.Metadata) > 0 && string(ev.Metadata) != "null" {
		if len(ev.Metadata) > teacherActivityMaxMetadataLen {
			return queries.InsertTeacherActivityEventParams{}, teacheractivity.ErrMetadataTooLarge
		}
		if !json.Valid(ev.Metadata) {
			return queries.InsertTeacherActivityEventParams{}, teacheractivity.ErrMetadataTooLarge
		}
		metadataNull = sql.NullString{String: string(ev.Metadata), Valid: true}
	}

	return queries.InsertTeacherActivityEventParams{
		EventType:   eventType,
		PagePath:    pagePath,
		ElementKind: elementKindNull,
		Label:       label,
		TargetPath:  targetPathNull,
		Metadata:    metadataNull,
	}, nil
}

func handleTeacherActivity(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}
	ctx := r.Context()
	page := utils.ParsePageQuery(r)
	filters, err := parseTeacherActivityFilters(r)
	if err != nil {
		HttpError(w, err.Error(), http.StatusBadRequest)
		return
	}

	filterParams := teacherActivityFilterParams(filters)
	total, err := dbRO.GetQueries().CountTeacherActivityEventsFiltered(ctx, filterParams.count)
	if err != nil {
		HttpError(w, "Failed to count teacher activity events", http.StatusInternalServerError)
		return
	}
	page.Total = total

	summary, err := dbRO.GetQueries().SummaryTeacherActivityEventsFiltered(ctx, filterParams.summary)
	if err != nil {
		HttpError(w, "Failed to load teacher activity summary", http.StatusInternalServerError)
		return
	}

	listParams := filterParams.list
	listParams.Limit = int64(page.Size)
	listParams.Offset = int64((page.Number - 1) * page.Size)
	rows, err := dbRO.GetQueries().ListTeacherActivityEventsFiltered(ctx, listParams)
	if err != nil {
		HttpError(w, "Failed to load teacher activity events", http.StatusInternalServerError)
		return
	}

	chartRows, err := dbRO.GetQueries().AggregateTeacherActivityEventsByDay(ctx, filterParams.aggregate)
	if err != nil {
		HttpError(w, "Failed to load teacher activity chart data", http.StatusInternalServerError)
		return
	}

	items := make([]frontend.TeacherActivityItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, mapTeacherActivityItem(row))
	}
	chartJSON := buildTeacherActivityChartJSON(chartRows)

	pag := frontend.BuildPaginationData(page.Number, page.Size, page.Total)
	prevURL := ""
	nextURL := ""
	if pag.HasPrev {
		prevURL = teacherActivityPageURL(pag.PrevPage, filters)
	}
	if pag.HasNext {
		nextURL = teacherActivityPageURL(pag.NextPage, filters)
	}

	writeHTML(w)
	if err := frontend.TeacherActivity(frontend.TeacherActivityData{
		Items:            items,
		TeacherID:        filters.teacherID,
		EventType:        constants.TeacherActivityEventType(filters.eventType),
		PagePathQuery:    filters.pagePathQ,
		StartDate:        filters.startDate,
		EndDate:          filters.endDate,
		TotalEvents:      summary.TotalEvents,
		DistinctTeachers: summary.DistinctTeachers,
		PageViews:        sqlAggregateInt64(summary.PageViews),
		Clicks:           sqlAggregateInt64(summary.Clicks),
		ChartDataJSON:    chartJSON,
		Pagination:       pag,
		PrevURL:          prevURL,
		NextURL:          nextURL,
		FilterURL:        utils.URL("/teacher-activity"),
	}).Render(ctx, w); err != nil {
		HttpError(w, err.Error(), http.StatusInternalServerError)
	}
}

type teacherActivityQueryBundle struct {
	count     queries.CountTeacherActivityEventsFilteredParams
	summary   queries.SummaryTeacherActivityEventsFilteredParams
	list      queries.ListTeacherActivityEventsFilteredParams
	aggregate queries.AggregateTeacherActivityEventsByDayParams
}

func teacherActivityFilterParams(f teacherActivityFilters) teacherActivityQueryBundle {
	endBound := f.endDate
	if endBound != "" {
		endBound = endBound + " 23:59:59"
	}
	shared := struct {
		teacherID int64
		eventType string
		pagePathQ string
		startDate string
		endBound  string
	}{
		teacherID: f.teacherID,
		eventType: f.eventType,
		pagePathQ: f.pagePathQ,
		startDate: f.startDate,
		endBound:  endBound,
	}
	pagePathLike := sql.NullString{String: shared.pagePathQ, Valid: true}
	count := queries.CountTeacherActivityEventsFilteredParams{
		Column1:     shared.teacherID,
		TeacherID:   shared.teacherID,
		Column3:     shared.eventType,
		EventType:   shared.eventType,
		Column5:     shared.pagePathQ,
		Column6:     pagePathLike,
		Column7:     shared.startDate,
		CreatedAt:   shared.startDate,
		Column9:     shared.endBound,
		CreatedAt_2: shared.endBound,
	}
	summary := queries.SummaryTeacherActivityEventsFilteredParams{
		Column1:     count.Column1,
		TeacherID:   count.TeacherID,
		Column3:     count.Column3,
		EventType:   count.EventType,
		Column5:     count.Column5,
		Column6:     count.Column6,
		Column7:     count.Column7,
		CreatedAt:   count.CreatedAt,
		Column9:     count.Column9,
		CreatedAt_2: count.CreatedAt_2,
	}
	list := queries.ListTeacherActivityEventsFilteredParams{
		Column1:     count.Column1,
		TeacherID:   count.TeacherID,
		Column3:     count.Column3,
		EventType:   count.EventType,
		Column5:     count.Column5,
		Column6:     count.Column6,
		Column7:     count.Column7,
		CreatedAt:   count.CreatedAt,
		Column9:     count.Column9,
		CreatedAt_2: count.CreatedAt_2,
	}
	aggregate := queries.AggregateTeacherActivityEventsByDayParams{
		Column1:     count.Column1,
		TeacherID:   count.TeacherID,
		Column3:     count.Column3,
		EventType:   count.EventType,
		Column5:     count.Column5,
		Column6:     count.Column6,
		Column7:     count.Column7,
		CreatedAt:   count.CreatedAt,
		Column9:     count.Column9,
		CreatedAt_2: count.CreatedAt_2,
	}
	return teacherActivityQueryBundle{count: count, summary: summary, list: list, aggregate: aggregate}
}

func parseTeacherActivityFilters(r *http.Request) (teacherActivityFilters, error) {
	teacherID, err := parseOptionalTeacherFilterID(r.URL.Query().Get("teacherId"))
	if err != nil {
		return teacherActivityFilters{}, err
	}
	return teacherActivityFilters{
		teacherID: teacherID,
		eventType: strings.TrimSpace(r.URL.Query().Get("eventType")),
		pagePathQ: strings.TrimSpace(r.URL.Query().Get("pagePath")),
		startDate: utils.NormalizeDatePHT(r.URL.Query().Get("startDate")),
		endDate:   utils.NormalizeDatePHT(r.URL.Query().Get("endDate")),
	}, nil
}

func mapTeacherActivityItem(row queries.ListTeacherActivityEventsFilteredRow) frontend.TeacherActivityItem {
	eventType := constants.TeacherActivityEventType(row.EventType)
	var elementKind constants.TeacherActivityElementKind
	if row.ElementKind.Valid {
		elementKind = constants.TeacherActivityElementKind(row.ElementKind.String)
	}
	target := constants.DisplayNotSet
	if row.TargetPath.Valid && strings.TrimSpace(row.TargetPath.String) != "" {
		target = row.TargetPath.String
	}
	return frontend.TeacherActivityItem{
		ID:             strconv.FormatInt(row.ID, 10),
		TeacherID:      strconv.FormatInt(row.TeacherID, 10),
		TeacherName:    utils.ComposePersonName(row.TeacherFirstName, row.TeacherMiddleName, row.TeacherLastName),
		TeacherAvatar:  buildTeacherListAvatarProps(row.TeacherID, row.TeacherFirstName, row.TeacherMiddleName, row.TeacherLastName, row.TeacherAssignedColor, row.TeacherProfilePicture),
		EventType:      eventType,
		PagePath:       row.PagePath,
		ElementKind:    elementKind,
		Label:          row.Label,
		TargetPath:     target,
		CreatedAtLabel: formatTeacherActivityTimestamp(row.CreatedAt),
	}
}

func formatTeacherActivityTimestamp(raw string) string {
	return formatPaymentTimestamp(raw)
}

func teacherActivityPageURL(page int, f teacherActivityFilters) string {
	q := fmt.Sprintf("page=%d", page)
	if f.teacherID > 0 {
		q += fmt.Sprintf("&teacherId=%d", f.teacherID)
	}
	if f.eventType != "" {
		q += "&eventType=" + f.eventType
	}
	if f.pagePathQ != "" {
		q += "&pagePath=" + f.pagePathQ
	}
	if f.startDate != "" {
		q += "&startDate=" + f.startDate
	}
	if f.endDate != "" {
		q += "&endDate=" + f.endDate
	}
	return utils.URL("/teacher-activity?" + q)
}

type teacherActivityChartDay struct {
	Day       string `json:"day"`
	PageViews int64  `json:"page_views"`
	Clicks    int64  `json:"clicks"`
}

func buildTeacherActivityChartJSON(rows []queries.AggregateTeacherActivityEventsByDayRow) string {
	byDay := make(map[string]*teacherActivityChartDay)
	ordered := make([]string, 0)
	for _, row := range rows {
		if !row.DayLabel.Valid || strings.TrimSpace(row.DayLabel.String) == "" {
			continue
		}
		day := row.DayLabel.String
		pt, ok := byDay[day]
		if !ok {
			pt = &teacherActivityChartDay{Day: day}
			byDay[day] = pt
			ordered = append(ordered, day)
		}
		switch constants.TeacherActivityEventType(row.EventType) {
		case constants.TeacherActivityEventTypePageView:
			pt.PageViews = row.EventCount
		case constants.TeacherActivityEventTypeClick:
			pt.Clicks = row.EventCount
		}
	}
	points := make([]teacherActivityChartDay, 0, len(ordered))
	for _, day := range ordered {
		points = append(points, *byDay[day])
	}
	b, err := json.Marshal(points)
	if err != nil {
		return "[]"
	}
	return string(b)
}
