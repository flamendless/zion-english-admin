package cmd

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
	"zion-english/frontend"
	"zion-english/internal/auth"
	"zion-english/internal/constants"
	"zion-english/internal/database/queries"
	"zion-english/internal/utils"
)

func handleMyEarnings(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}

	ctx := r.Context()
	teacherID := auth.GetUser(ctx).ID
	rows, emptyMsg, err := loadEarningsCutoffRows(ctx, teacherID)
	if err != nil {
		HttpError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	writeHTML(w)
	if err := frontend.MyEarnings(rows, emptyMsg).Render(ctx, w); err != nil {
		HttpError(w, err.Error(), http.StatusInternalServerError)
	}
}

func handleTeachersEarnings(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}

	writeHTML(w)
	if err := frontend.TeachersEarnings().Render(r.Context(), w); err != nil {
		HttpError(w, err.Error(), http.StatusInternalServerError)
	}
}

func handleTeachersEarningsPartial(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}

	ctx := r.Context()
	page := utils.ParsePageQuery(r)
	teacherIDStr := strings.TrimSpace(r.URL.Query().Get("teacherId"))

	var allRows []frontend.EarningsCutoffRow
	var emptyMsg string
	var err error

	if teacherIDStr == "" {
		allRows, err = loadAllTeachersEarningsRows(ctx)
		if err != nil {
			HttpError(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if len(allRows) == 0 {
			emptyMsg = "No class records yet."
		}
	} else {
		teacherID, parseErr := strconv.ParseInt(teacherIDStr, 10, 64)
		if parseErr != nil || teacherID <= 0 {
			HttpError(w, ErrInvalidTeacherID.Error(), http.StatusBadRequest)
			return
		}
		profile, loadErr := dbRO.GetQueries().GetTeacherProfileByID(ctx, teacherID)
		if loadErr != nil {
			if errors.Is(loadErr, sql.ErrNoRows) {
				HttpError(w, MsgTeacherNotFound, http.StatusNotFound)
				return
			}
			HttpError(w, "Failed to load teacher", http.StatusInternalServerError)
			return
		}
		cutoffRows, msg, loadErr := loadEarningsCutoffRows(ctx, teacherID)
		if loadErr != nil {
			HttpError(w, loadErr.Error(), http.StatusInternalServerError)
			return
		}
		emptyMsg = msg
		name := utils.ComposePersonName(profile.FirstName, profile.MiddleName, profile.LastName)
		rolesMap, _ := loadRolesByTeacherIDs(ctx, []int64{teacherID})
		avatar := avatarWithTeacherRoles(
			buildTeacherListAvatarProps(teacherID, profile.FirstName, profile.MiddleName, profile.LastName, profile.AssignedColor, profile.ProfilePicture),
			rolesMap[teacherID],
			constants.TeacherStatus(profile.Status),
		)
		tid := strconv.FormatInt(teacherID, 10)
		for i := range cutoffRows {
			cutoffRows[i].TeacherID = tid
			cutoffRows[i].TeacherName = name
			cutoffRows[i].TeacherAvatar = avatar
		}
		allRows = cutoffRows
	}

	page.Total = int64(len(allRows))
	rows := paginateSlice(allRows, page)

	partialsURL := utils.URL("/teachers-earnings/partials/rows")
	pagination := frontend.BuildPaginationData(page.Number, page.Size, page.Total)
	renderHTMLComponent(ctx, w, "render teachers earnings partial", frontend.TeachersEarningsPartial(
		rows, emptyMsg, pagination, partialsURL, "#teachersEarningsFilters", "#teachersEarningsTableBody",
	))
}

func loadAllTeachersEarningsRows(ctx context.Context) ([]frontend.EarningsCutoffRow, error) {
	teachers, err := dbRO.GetQueries().GetAllTeachers(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to load teachers")
	}
	teacherIDs := make([]int64, 0, len(teachers))
	for _, t := range teachers {
		teacherIDs = append(teacherIDs, t.ID)
	}
	rolesMap, err := loadRolesByTeacherIDs(ctx, teacherIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to load teacher roles")
	}

	var all []frontend.EarningsCutoffRow
	for _, t := range teachers {
		cutoffRows, _, rowErr := loadEarningsCutoffRows(ctx, t.ID)
		if rowErr != nil {
			return nil, rowErr
		}
		if len(cutoffRows) == 0 {
			continue
		}
		name := utils.ComposePersonName(t.FirstName, t.MiddleName, t.LastName)
		avatar := avatarWithTeacherRoles(
			buildTeacherListAvatarProps(t.ID, t.FirstName, t.MiddleName, t.LastName, t.AssignedColor, sql.NullString{}),
			rolesMap[t.ID],
			constants.TeacherStatus(t.Status),
		)
		tid := strconv.FormatInt(t.ID, 10)
		for i := range cutoffRows {
			cutoffRows[i].TeacherID = tid
			cutoffRows[i].TeacherName = name
			cutoffRows[i].TeacherAvatar = avatar
		}
		all = append(all, cutoffRows...)
	}
	sort.Slice(all, func(i, j int) bool {
		if c := strings.Compare(all[i].TeacherName, all[j].TeacherName); c != 0 {
			return c < 0
		}
		if c := strings.Compare(all[i].MonthLabel, all[j].MonthLabel); c != 0 {
			return c > 0
		}
		return all[i].CutoffKind.SortOrder() < all[j].CutoffKind.SortOrder()
	})
	return all, nil
}

func loadEarningsCutoffRows(ctx context.Context, teacherID int64) ([]frontend.EarningsCutoffRow, string, error) {
	minRaw, err := dbRO.GetQueries().GetMinClassRecordDateForTeacher(ctx, teacherID)
	if err != nil {
		return nil, "", err
	}
	minDate, ok := sqlMinClassRecordDate(minRaw)
	if !ok {
		return nil, "No class records yet.", nil
	}

	rows := buildCutoffEarningsRows(ctx, teacherID, minDate)
	if len(rows) == 0 {
		return nil, "No class records yet.", nil
	}
	return rows, "", nil
}

func sqlMinClassRecordDate(v interface{}) (string, bool) {
	if v == nil {
		return "", false
	}
	switch t := v.(type) {
	case string:
		return strings.TrimSpace(t), t != ""
	case []byte:
		s := strings.TrimSpace(string(t))
		return s, s != ""
	default:
		s := strings.TrimSpace(fmt.Sprint(v))
		return s, s != "" && s != "<nil>"
	}
}

func buildCutoffEarningsRows(ctx context.Context, teacherID int64, minDate string) []frontend.EarningsCutoffRow {
	minT, err := time.ParseInLocation(constants.DateLayout, minDate, constants.LocationPHT)
	if err != nil {
		return nil
	}
	now := time.Now().In(constants.LocationPHT)
	endYear, endMonth := now.Year(), now.Month()
	startYear, startMonth := minT.Year(), minT.Month()

	var rows []frontend.EarningsCutoffRow
	y, m := endYear, endMonth
	for {
		firstPreset, secondPreset := utils.CutoffRangeForMonth(y, m)
		monthLabel := time.Date(y, m, 1, 0, 0, 0, 0, constants.LocationPHT).Format("January 2006")

		rows = append(rows, earningsRowForPreset(ctx, teacherID, monthLabel, frontend.EarningsCutoffKindSecond, secondPreset))
		rows = append(rows, earningsRowForPreset(ctx, teacherID, monthLabel, frontend.EarningsCutoffKindFirst, firstPreset))

		if y == startYear && m == startMonth {
			break
		}
		m--
		if m < time.January {
			m = time.December
			y--
		}
	}
	return rows
}

func earningsRowForPreset(ctx context.Context, teacherID int64, monthLabel string, kind frontend.EarningsCutoffKind, preset string) frontend.EarningsCutoffRow {
	startDate, endDate := utils.CutoffDatesFromPreset(preset)
	row := frontend.EarningsCutoffRow{
		MonthLabel:  monthLabel,
		CutoffKind:  kind,
		PeriodLabel: formatReportCutoffLabel(startDate, endDate),
		Earnings:    fetchCutoffTotalsByPreset(ctx, preset, teacherID),
		Conducted:   conductedClassCount(ctx, teacherID, startDate, endDate),
	}
	return row
}

func conductedClassCount(ctx context.Context, teacherID int64, startDate, endDate string) int64 {
	statusRows, err := dbRO.GetQueries().CountClassRecordsByStatusAndDateRange(ctx, queries.CountClassRecordsByStatusAndDateRangeParams{
		Date:      startDate,
		Date_2:    endDate,
		Column3:   teacherID,
		TeacherID: teacherID,
	})
	if err != nil {
		return 0
	}
	for _, row := range statusRows {
		if row.Status == string(constants.ClassStatusConducted) {
			return row.Count
		}
	}
	return 0
}
