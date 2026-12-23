package cmd

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
	"zion-english/frontend"
	"zion-english/internal/auth"
	"zion-english/internal/constants"
	"zion-english/internal/database/queries"
	"zion-english/internal/logs"
	"zion-english/internal/notifications"
	"zion-english/internal/payroll"
	"zion-english/internal/utils"

	"go.uber.org/zap"
)

func handlePaymentsPath(w http.ResponseWriter, r *http.Request) {
	if id, ok := extractPathID(r, "payments", "/view"); ok {
		handlePaymentView(w, r, id)
		return
	}
	if id, ok := extractPathID(r, "payments", "/receipt"); ok {
		handlePaymentReceiptForm(w, r, id)
		return
	}
	if id, ok := extractPathID(r, "payments", "/received"); ok {
		handlePaymentReceived(w, r, id)
		return
	}
	if id, ok := extractPathID(r, "payments", "/defer"); ok {
		handlePaymentDefer(w, r, id)
		return
	}
	if id, ok := extractPathID(r, "payments", "/edit"); ok {
		if r.Method == http.MethodGet {
			handlePaymentEditForm(w, r, id)
			return
		}
		if r.Method == http.MethodPost {
			handlePaymentEditSubmit(w, r, id)
			return
		}
		HttpError(w, MsgMethodNotAllowed, http.StatusMethodNotAllowed)
		return
	}
	HttpError(w, MsgNotFound, http.StatusNotFound)
}

func handlePayments(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}
	role := auth.GetRole(r.Context())
	writeHTML(w)
	if err := frontend.Payments(frontend.PaymentsData{
		ShowTeacherColumn: auth.HasAdminAccess(role),
	}).Render(r.Context(), w); err != nil {
		HttpError(w, err.Error(), http.StatusInternalServerError)
	}
}

func handlePaymentsDatePresetPartial(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}
	month := strings.TrimSpace(r.URL.Query().Get("month"))
	groupID := strings.TrimSpace(r.URL.Query().Get("groupId"))
	selectID := strings.TrimSpace(r.URL.Query().Get("selectId"))
	writeHTML(w)
	if groupID != "" && selectID != "" {
		if err := frontend.DatePresetForMonthScoped(month, true, groupID, selectID).Render(r.Context(), w); err != nil {
			HttpError(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}
	if err := frontend.DatePresetForMonth(month, true).Render(r.Context(), w); err != nil {
		HttpError(w, err.Error(), http.StatusInternalServerError)
	}
}

func handlePaymentsPartial(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}

	startDate, endDate, err := parseListDateRange(r)
	if err != nil {
		HttpError(w, err.Error(), http.StatusBadRequest)
		return
	}

	role := auth.GetRole(r.Context())
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if !auth.HasAdminAccess(role) {
		q = ""
	}
	status := strings.TrimSpace(r.URL.Query().Get("status"))
	if status != "" && !constants.ValidPaymentStatus(status) {
		HttpError(w, ErrInvalidStatus.Error(), http.StatusBadRequest)
		return
	}

	page := utils.ParsePageQuery(r)

	scopeTeacherID := paymentsTeacherScope(role, auth.GetUser(r.Context()).ID)
	if auth.HasAdminAccess(role) {
		teacherIDStr := strings.TrimSpace(r.URL.Query().Get("teacherId"))
		if teacherIDStr != "" {
			parsedID, parseErr := strconv.ParseInt(teacherIDStr, 10, 64)
			if parseErr != nil || parsedID <= 0 {
				HttpError(w, ErrInvalidTeacherID.Error(), http.StatusBadRequest)
				return
			}
			scopeTeacherID = parsedID
		}
	}
	allowAdminEdit := auth.HasAdminAccess(role) && scopeTeacherID == 0
	allRows, err := loadPaymentRows(r.Context(), scopeTeacherID, startDate, endDate, q, status, allowAdminEdit)
	if err != nil {
		HttpError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	page.Total = int64(len(allRows))
	rows := paginateSlice(allRows, page)

	emptyMsg := "No payments found."
	if startDate == "" && endDate == "" && q == "" && status == "" {
		emptyMsg = "No payments recorded yet."
	}

	showTeacherColumn := auth.HasAdminAccess(role) && scopeTeacherID == 0
	pagination := frontend.BuildPaginationData(page.Number, page.Size, page.Total)
	partialsURL := utils.URL("/payments/partials/rows")
	includeSelector := "#paymentsFilters"
	targetSelector := "#paymentsTableBody"
	if ts := strings.TrimSpace(r.URL.Query().Get("hxTarget")); ts != "" {
		targetSelector = ts
	}
	if inc := strings.TrimSpace(r.URL.Query().Get("hxInclude")); inc != "" {
		includeSelector = inc
	}

	paginationOOBID := "paginationBottom"
	if id := strings.TrimSpace(r.URL.Query().Get("paginationOOBID")); id != "" {
		paginationOOBID = id
	}
	renderHTMLComponent(r.Context(), w, "render payments partial", frontend.PaymentsPartial(rows, emptyMsg, showTeacherColumn, pagination, partialsURL, includeSelector, targetSelector, paginationOOBID))
}

func paymentsTeacherScope(role auth.Role, userID int64) int64 {
	if auth.IsTeacherScoped(role) {
		return userID
	}
	return 0
}

func loadPaymentRows(ctx context.Context, teacherID int64, startDate, endDate, q, status string, allowAdminEdit bool) ([]frontend.PaymentRowData, error) {
	qNull := sql.NullString{String: q, Valid: q != ""}
	dbRows, err := dbRO.GetQueries().GetTeacherPaymentsFiltered(ctx, queries.GetTeacherPaymentsFilteredParams{
		Column1:     startDate,
		PeriodStart: startDate,
		Column3:     endDate,
		PeriodEnd:   endDate,
		Column5:     q,
		Column6:     qNull,
		Column7:     qNull,
		Column8:     qNull,
		Column9:     status,
		Status:      status,
		Column11:    teacherID,
		TeacherID:   teacherID,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to load payments")
	}

	teacherIDs := make([]int64, 0, len(dbRows))
	for _, row := range dbRows {
		teacherIDs = append(teacherIDs, row.TeacherID)
	}
	uniqueIDs := uniqueTeacherIDs(teacherIDs)
	rolesMap, err := loadRolesByTeacherIDs(ctx, uniqueIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to load teacher roles")
	}
	statusMap, err := loadTeacherStatusesByIDs(ctx, uniqueIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to load teacher statuses")
	}

	rows := make([]frontend.PaymentRowData, 0, len(dbRows))
	for _, row := range dbRows {
		rows = append(rows, mapPaymentRow(row, rolesMap, statusMap, teacherID, allowAdminEdit))
	}
	return rows, nil
}

func formatTeacherIDParam(id sql.NullInt64) string {
	if !id.Valid {
		return ""
	}
	return strconv.FormatInt(id.Int64, 10)
}

func paymentSentByAvatar(row queries.GetTeacherPaymentsFilteredRow) frontend.AvatarProps {
	if !row.SentByTeacherID.Valid {
		if isSuperuserActorName(row.SentByName) {
			return buildSuperuserListAvatarProps()
		}
		return frontend.AvatarProps{}
	}
	first, middle, last := "", "", ""
	if row.SentByFirstName.Valid {
		first = row.SentByFirstName.String
	}
	if row.SentByMiddleName.Valid {
		middle = row.SentByMiddleName.String
	}
	if row.SentByLastName.Valid {
		last = row.SentByLastName.String
	}
	return buildTeacherListAvatarProps(
		row.SentByTeacherID.Int64,
		first, middle, last,
		constants.DefaultTeacherAssignedColor,
		row.SentByProfilePicture,
	)
}

func mapPaymentRow(row queries.GetTeacherPaymentsFilteredRow, rolesMap map[int64][]constants.TeacherRole, statusMap map[int64]constants.TeacherStatus, scopedTeacherID int64, allowAdminEdit bool) frontend.PaymentRowData {
	teacherName := utils.ComposePersonName(row.TeacherFirstName, row.TeacherMiddleName, row.TeacherLastName)
	sentByName := row.SentByName
	if sentByName == "" && row.SentByFirstName.Valid {
		sentByName = utils.ComposePersonName(row.SentByFirstName.String, nullStringValue(row.SentByMiddleName), nullStringValue(row.SentByLastName))
	}
	receivedAt := ""
	if row.ReceivedAt.Valid {
		receivedAt = formatPaymentTimestamp(row.ReceivedAt.String)
	}
	status := constants.PaymentStatus(row.Status)
	return frontend.PaymentRowData{
		ID:          strconv.FormatInt(row.ID, 10),
		TeacherID:   strconv.FormatInt(row.TeacherID, 10),
		TeacherName: teacherName,
		TeacherAvatar: avatarWithTeacherRoles(
			buildTeacherListAvatarProps(row.TeacherID, row.TeacherFirstName, row.TeacherMiddleName, row.TeacherLastName, constants.DefaultTeacherAssignedColor, row.TeacherProfilePicture),
			rolesMap[row.TeacherID],
			teacherStatusFromMap(statusMap, row.TeacherID),
		),
		PeriodStart:        row.PeriodStart,
		PeriodEnd:          row.PeriodEnd,
		PeriodLabel:        formatReportCutoffLabel(row.PeriodStart, row.PeriodEnd),
		PaymentMethod:      constants.PaymentMethod(row.PaymentMethod),
		ReferenceNumber:    row.ReferenceNumber,
		Amount:             row.Amount,
		Currency:           row.Currency,
		Status:             status,
		SentByName:         sentByName,
		SentByTeacherID:    formatTeacherIDParam(row.SentByTeacherID),
		SentByAvatar:       paymentSentByAvatar(row),
		SentAt:             formatPaymentTimestamp(row.SentAt),
		ReceivedAt:         receivedAt,
		CanConfirmReceived: scopedTeacherID > 0 && status == constants.PaymentStatusPending,
		CanEdit:            allowAdminEdit,
	}
}

func loadPaymentRow(ctx context.Context, paymentID int64, scopedTeacherID int64) (frontend.PaymentRowData, error) {
	payment, err := dbRO.GetQueries().GetTeacherPaymentByID(ctx, paymentID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return frontend.PaymentRowData{}, ErrPaymentNotFound
		}
		return frontend.PaymentRowData{}, fmt.Errorf("failed to load payment")
	}
	if scopedTeacherID > 0 && payment.TeacherID != scopedTeacherID {
		return frontend.PaymentRowData{}, ErrForbidden
	}

	profile, err := dbRO.GetQueries().GetTeacherProfileByID(ctx, payment.TeacherID)
	if err != nil {
		return frontend.PaymentRowData{}, fmt.Errorf("failed to load teacher")
	}

	rolesMap, err := loadRolesByTeacherIDs(ctx, []int64{payment.TeacherID})
	if err != nil {
		return frontend.PaymentRowData{}, fmt.Errorf("failed to load teacher roles")
	}

	filteredRow := queries.GetTeacherPaymentsFilteredRow{
		ID:                    payment.ID,
		TeacherID:             payment.TeacherID,
		SentByTeacherID:       payment.SentByTeacherID,
		SentByName:            payment.SentByName,
		PaymentMethod:         payment.PaymentMethod,
		ReferenceNumber:       payment.ReferenceNumber,
		Amount:                payment.Amount,
		Currency:              payment.Currency,
		PeriodStart:           payment.PeriodStart,
		PeriodEnd:             payment.PeriodEnd,
		Status:                payment.Status,
		SentAt:                payment.SentAt,
		ReceivedAt:            payment.ReceivedAt,
		TeacherFirstName:      profile.FirstName,
		TeacherMiddleName:     profile.MiddleName,
		TeacherLastName:       profile.LastName,
		TeacherProfilePicture: profile.ProfilePicture,
	}
	if payment.SentByTeacherID.Valid {
		sender, senderErr := dbRO.GetQueries().GetTeacherProfileByID(ctx, payment.SentByTeacherID.Int64)
		if senderErr == nil {
			filteredRow.SentByFirstName = sql.NullString{String: sender.FirstName, Valid: sender.FirstName != ""}
			filteredRow.SentByMiddleName = sql.NullString{String: sender.MiddleName, Valid: sender.MiddleName != ""}
			filteredRow.SentByLastName = sql.NullString{String: sender.LastName, Valid: sender.LastName != ""}
			filteredRow.SentByProfilePicture = sender.ProfilePicture
		}
	}
	statusMap := map[int64]constants.TeacherStatus{
		payment.TeacherID: constants.TeacherStatus(profile.Status),
	}
	return mapPaymentRow(filteredRow, rolesMap, statusMap, scopedTeacherID, false), nil
}

func teacherHasPaymentForPeriod(ctx context.Context, teacherID int64, startDate, endDate string) (bool, error) {
	hasPayment, err := dbRO.GetQueries().TeacherHasPaymentForPeriod(ctx, queries.TeacherHasPaymentForPeriodParams{
		TeacherID:   teacherID,
		PeriodStart: startDate,
		PeriodEnd:   endDate,
	})
	if err != nil {
		return false, err
	}
	return hasPayment, nil
}

func paymentSentDisabledTooltip(startDate, endDate string) string {
	nextStart, nextEnd, ok := utils.NextCutoffDates(startDate, endDate)
	if !ok {
		return "Payment already sent for this cutoff period."
	}
	return fmt.Sprintf(
		"Payment already sent for this cutoff. Available again on the next cutoff (%s).",
		formatReportCutoffLabel(nextStart, nextEnd),
	)
}

func loadPaymentStatusesForPeriod(ctx context.Context, startDate, endDate string) (map[int64]constants.PaymentStatus, error) {
	if startDate == "" || endDate == "" {
		return map[int64]constants.PaymentStatus{}, nil
	}
	statusRows, err := dbRO.GetQueries().GetTeacherPaymentStatusesForPeriod(ctx, queries.GetTeacherPaymentStatusesForPeriodParams{
		PeriodStart: startDate,
		PeriodEnd:   endDate,
	})
	if err != nil {
		return nil, err
	}
	out := make(map[int64]constants.PaymentStatus, len(statusRows))
	for _, row := range statusRows {
		if _, ok := out[row.TeacherID]; ok {
			continue
		}
		out[row.TeacherID] = constants.PaymentStatus(row.Status)
	}
	return out, nil
}

func handleReportPaymentForm(w http.ResponseWriter, r *http.Request, teacherID int64) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}

	startDate, endDate, err := requireReportDateRange(r)
	if err != nil {
		HttpError(w, err.Error(), http.StatusBadRequest)
		return
	}

	ctx := r.Context()
	if hasPayment, err := teacherHasPaymentForPeriod(ctx, teacherID, startDate, endDate); err != nil {
		sendErrorLog(w, "failed to check payment status")
		return
	} else if hasPayment {
		writeHTML(w)
		w.Header().Set(headerHXTrigger, fmt.Sprintf(`{"showErrorBanner":%q}`, paymentSentDisabledTooltip(startDate, endDate)))
		return
	}

	profile, err := dbRO.GetQueries().GetTeacherProfileByID(ctx, teacherID)
	if err != nil {
		HttpError(w, MsgTeacherNotFound, http.StatusNotFound)
		return
	}

	writeHTML(w)
	teacherName := utils.ComposePersonName(profile.FirstName, profile.MiddleName, profile.LastName)
	frontend.ReportPaymentModal(frontend.ReportPaymentFormData{
		TeacherID:     strconv.FormatInt(teacherID, 10),
		TeacherName:   teacherName,
		TeacherAvatar: buildReportTeacherAvatarProps(teacherID, profile),
		StartDate:     startDate,
		EndDate:       endDate,
		CutoffLabel:   formatReportCutoffLabel(startDate, endDate),
		TotalEarnings: loadTeacherReportEarnings(ctx, teacherID, startDate, endDate),
	}).Render(ctx, w)
}

func handleReportPaymentSubmit(w http.ResponseWriter, r *http.Request, teacherID int64) {
	if !requireMethod(w, r, http.MethodPost) {
		return
	}

	if err := r.ParseForm(); err != nil {
		sendErrorLog(w, "invalid request")
		return
	}

	startDate := strings.TrimSpace(r.FormValue("startDate"))
	endDate := strings.TrimSpace(r.FormValue("endDate"))

	if startDate == "" || endDate == "" {
		renderReportPaymentError(w, r, teacherID, startDate, endDate, ErrMissingDateRange.Error())
		return
	}

	fields, err := parseTeacherPaymentForm(r)
	if err != nil {
		renderReportPaymentError(w, r, teacherID, startDate, endDate, err.Error())
		return
	}

	ctx := r.Context()
	if hasPayment, err := teacherHasPaymentForPeriod(ctx, teacherID, startDate, endDate); err != nil {
		sendErrorLog(w, "failed to check payment status")
		return
	} else if hasPayment {
		renderReportPaymentError(w, r, teacherID, startDate, endDate, paymentSentDisabledTooltip(startDate, endDate))
		return
	}

	profile, err := dbRO.GetQueries().GetTeacherProfileByID(ctx, teacherID)
	if err != nil {
		sendErrorLog(w, MsgTeacherNotFound)
		return
	}

	user := auth.GetUser(ctx)
	if err := dbRW.GetQueries().InsertTeacherPayment(ctx, queries.InsertTeacherPaymentParams{
		TeacherID:       teacherID,
		SentByTeacherID: utils.NullInt64(user.ID),
		SentByName:      user.Name,
		PaymentMethod:   fields.PaymentMethod,
		ReferenceNumber: fields.ReferenceNumber,
		Amount:          fields.Amount,
		Currency:        fields.Currency,
		PeriodStart:     startDate,
		PeriodEnd:       endDate,
	}); err != nil {
		sendErrorLog(w, "failed to send payment")
		return
	}

	paymentID, payErr := dbRW.GetQueries().GetLatestTeacherPaymentIDForPeriod(ctx, queries.GetLatestTeacherPaymentIDForPeriodParams{
		TeacherID:   teacherID,
		PeriodStart: startDate,
		PeriodEnd:   endDate,
	})
	if payErr == nil {
		if err := payroll.OnPaymentSent(ctx, dbRW.GetQueries(), teacherID, startDate, endDate, paymentID, user.ID, user.Name); err != nil {
			logs.Log().Warn("payroll on payment sent", zap.Error(err))
		}
	}

	teacherName := utils.ComposePersonName(profile.FirstName, profile.MiddleName, profile.LastName)
	insertAuditLogAs(ctx, user, "payments", fmt.Sprintf(
		"sent payment to %s (%s %s, ref %s)",
		teacherName,
		utils.FormatCurrency(fields.Amount, fields.Currency),
		fields.Currency,
		fields.ReferenceNumber,
	))
	notifyTeacher(ctx, teacherID, teacherName, user, notifications.KindPaymentSent,
		fmt.Sprintf("Payment of %s was sent to you (ref %s)", utils.FormatCurrency(fields.Amount, fields.Currency), fields.ReferenceNumber), "")

	row, err := loadReportRow(ctx, teacherID, startDate, endDate)
	if err != nil {
		w.Header().Set(headerHXTrigger, `{"showSuccessBanner":"Payment sent"}`)
		windowCloseReportPaymentModal(w)
		return
	}

	writeHTML(w)
	w.Header().Set(headerHXTrigger, `{"showSuccessBanner":"Payment sent"}`)
	if err := frontend.ReportPaymentPostResponse(row, startDate, endDate).Render(ctx, w); err != nil {
		HttpError(w, err.Error(), http.StatusInternalServerError)
	}
}

func renderReportPaymentError(w http.ResponseWriter, r *http.Request, teacherID int64, startDate, endDate, message string) {
	ctx := r.Context()
	profile, err := dbRO.GetQueries().GetTeacherProfileByID(ctx, teacherID)
	if err != nil {
		sendErrorLog(w, MsgTeacherNotFound)
		return
	}
	writeHTML(w)
	teacherName := utils.ComposePersonName(profile.FirstName, profile.MiddleName, profile.LastName)
	frontend.ReportPaymentModal(frontend.ReportPaymentFormData{
		TeacherID:     strconv.FormatInt(teacherID, 10),
		TeacherName:   teacherName,
		TeacherAvatar: buildReportTeacherAvatarProps(teacherID, profile),
		StartDate:     startDate,
		EndDate:       endDate,
		CutoffLabel:   formatReportCutoffLabel(startDate, endDate),
		TotalEarnings: loadTeacherReportEarnings(ctx, teacherID, startDate, endDate),
		Error:         message,
	}).Render(ctx, w)
}

func loadTeacherReportEarnings(ctx context.Context, teacherID int64, startDate, endDate string) []frontend.CurrencyTotal {
	rows, err := dbRO.GetQueries().GetReportTeacherEarnings(ctx, reportEarningsParams("", startDate, endDate, reportRoleFilters{}))
	if err != nil {
		return nil
	}
	earnings := make([]frontend.CurrencyTotal, 0)
	for _, row := range rows {
		if row.TeacherID != teacherID {
			continue
		}
		total := sqlNumericToFloat64(row.TotalRate)
		if total == 0 {
			continue
		}
		earnings = append(earnings, frontend.CurrencyTotal{
			Currency: row.Currency,
			Total:    total,
		})
	}
	return earnings
}

func windowCloseReportPaymentModal(w http.ResponseWriter) {
	writeHTML(w)
	fmt.Fprint(w, `<div id="reportPaymentModalHost" hx-swap-oob="innerHTML"></div>`)
}

func handlePaymentView(w http.ResponseWriter, r *http.Request, paymentID int64) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}

	ctx := r.Context()
	role := auth.GetRole(ctx)
	user := auth.GetUser(ctx)
	row, err := loadPaymentRow(ctx, paymentID, paymentsTeacherScope(role, user.ID))
	if err != nil {
		if errors.Is(err, ErrPaymentNotFound) {
			sendErrorLog(w, ErrPaymentNotFound.Error())
			return
		}
		if errors.Is(err, ErrForbidden) {
			HttpError(w, MsgForbidden, http.StatusForbidden)
			return
		}
		sendErrorLog(w, "failed to load payment")
		return
	}

	writeHTML(w)
	if err := frontend.PaymentViewModal(frontend.PaymentViewData{
		ShowTeacher:     auth.HasAdminAccess(role),
		TeacherName:     row.TeacherName,
		TeacherID:       row.TeacherID,
		TeacherAvatar:   row.TeacherAvatar,
		PeriodLabel:     row.PeriodLabel,
		PaymentMethod:   row.PaymentMethod,
		ReferenceNumber: row.ReferenceNumber,
		Amount:          row.Amount,
		Currency:        row.Currency,
		Status:          row.Status,
		SentByName:      row.SentByName,
		SentByTeacherID: row.SentByTeacherID,
		SentByAvatar:    row.SentByAvatar,
		SentAt:          row.SentAt,
		ReceivedAt:      row.ReceivedAt,
	}).Render(ctx, w); err != nil {
		HttpError(w, err.Error(), http.StatusInternalServerError)
	}
}

func handlePaymentReceiptForm(w http.ResponseWriter, r *http.Request, paymentID int64) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}

	user := auth.GetUser(r.Context())
	if !auth.IsTeacherScoped(user.Role) {
		HttpError(w, MsgForbidden, http.StatusForbidden)
		return
	}

	ctx := r.Context()
	payment, err := dbRO.GetQueries().GetTeacherPaymentByID(ctx, paymentID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			sendErrorLog(w, ErrPaymentNotFound.Error())
			return
		}
		sendErrorLog(w, "failed to load payment")
		return
	}
	if payment.TeacherID != user.ID {
		HttpError(w, MsgForbidden, http.StatusForbidden)
		return
	}
	if payment.Status != string(constants.PaymentStatusPending) {
		sendErrorLog(w, "payment is not pending")
		return
	}

	persistent := payment.ReceiptNudge != 0
	writeHTML(w)
	if err := frontend.PaymentReceiptModal(frontend.PaymentReceiptData{
		PaymentID:       strconv.FormatInt(payment.ID, 10),
		PaymentMethod:   constants.PaymentMethod(payment.PaymentMethod),
		ReferenceNumber: payment.ReferenceNumber,
		Amount:          payment.Amount,
		Currency:        payment.Currency,
		PeriodLabel:     formatReportCutoffLabel(payment.PeriodStart, payment.PeriodEnd),
		SentAt:          formatPaymentTimestamp(payment.SentAt),
		EditReason:      paymentEditReasonString(payment.LastEditReason),
		ShowDeferAction: !persistent,
		Persistent:      persistent,
	}).Render(ctx, w); err != nil {
		HttpError(w, err.Error(), http.StatusInternalServerError)
	}
}

func handlePaymentReceived(w http.ResponseWriter, r *http.Request, paymentID int64) {
	if !requireMethod(w, r, http.MethodPost) {
		return
	}

	ctx := r.Context()
	user := auth.GetUser(ctx)
	if !auth.IsTeacherScoped(user.Role) {
		HttpError(w, MsgForbidden, http.StatusForbidden)
		return
	}

	payment, err := dbRO.GetQueries().GetTeacherPaymentByID(ctx, paymentID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			sendErrorLog(w, ErrPaymentNotFound.Error())
			return
		}
		sendErrorLog(w, "failed to load payment")
		return
	}
	if payment.TeacherID != user.ID {
		HttpError(w, MsgForbidden, http.StatusForbidden)
		return
	}
	if payment.Status != string(constants.PaymentStatusPending) {
		if r.Header.Get(headerHXRequest) != "" {
			sendErrorLog(w, "payment is not pending")
			return
		}
		HttpRedirect(w, r, "/dashboard")
		return
	}

	if err := dbRW.GetQueries().MarkTeacherPaymentReceived(ctx, queries.MarkTeacherPaymentReceivedParams{
		ID:        paymentID,
		TeacherID: user.ID,
	}); err != nil {
		sendErrorLog(w, "failed to confirm payment")
		return
	}

	if err := payroll.OnPaymentReceived(ctx, dbRW.GetQueries(), paymentID, user.ID, user.Name); err != nil {
		logs.Log().Warn("payroll on payment received", zap.Error(err))
	}

	teacherName := user.Name
	if profile, err := dbRO.GetQueries().GetTeacherProfileByID(ctx, user.ID); err == nil {
		teacherName = utils.ComposePersonName(profile.FirstName, profile.MiddleName, profile.LastName)
	}
	amountLabel := utils.FormatCurrency(payment.Amount, payment.Currency)
	notifySuperuser(ctx, user, notifications.KindPaymentReceived,
		fmt.Sprintf("%s marked payment as received (%s, ref %s)", teacherName, amountLabel, payment.ReferenceNumber), "")
	notifyTeacher(ctx, user.ID, teacherName, notifications.SystemUser(), notifications.KindPaymentConfirmed,
		fmt.Sprintf("You confirmed receipt of %s (ref %s)", amountLabel, payment.ReferenceNumber), "")

	if r.Header.Get(headerHXRequest) != "" && r.Header.Get("X-Payment-Source") == "history" {
		row, err := loadPaymentRow(ctx, paymentID, user.ID)
		if err != nil {
			sendErrorLog(w, "failed to load payment row")
			return
		}
		writeHTML(w)
		w.Header().Set(headerHXTrigger, `{"showSuccessBanner":"Payment marked as received"}`)
		if err := frontend.PaymentReceivedPostResponse(row, false).Render(ctx, w); err != nil {
			HttpError(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	if r.Header.Get(headerHXRequest) != "" {
		setHXRedirect(w, "/dashboard")
		return
	}

	HttpRedirect(w, r, "/dashboard")
}

func handlePaymentDefer(w http.ResponseWriter, r *http.Request, paymentID int64) {
	if !requireMethod(w, r, http.MethodPost) {
		return
	}

	ctx := r.Context()
	user := auth.GetUser(ctx)
	if !auth.IsTeacherScoped(user.Role) {
		HttpError(w, MsgForbidden, http.StatusForbidden)
		return
	}

	payment, err := dbRO.GetQueries().GetTeacherPaymentByID(ctx, paymentID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			sendErrorLog(w, ErrPaymentNotFound.Error())
			return
		}
		sendErrorLog(w, "failed to load payment")
		return
	}
	if payment.TeacherID != user.ID {
		HttpError(w, MsgForbidden, http.StatusForbidden)
		return
	}
	if payment.Status != string(constants.PaymentStatusPending) {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if payment.ReceiptNudge != 0 {
		HttpError(w, MsgForbidden, http.StatusForbidden)
		return
	}

	accessID, err := dbRO.GetQueries().GetLatestOpenAccessByTeacherID(ctx, user.ID)
	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			logs.Log().Warn("payment defer access lookup", zap.Error(err))
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}

	if err := dbRW.GetQueries().DeferTeacherPaymentReceipt(ctx, queries.DeferTeacherPaymentReceiptParams{
		DismissedAccessID: utils.NullInt64(accessID),
		ID:                paymentID,
		TeacherID:         user.ID,
	}); err != nil {
		sendErrorLog(w, "failed to defer payment receipt")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func populatePaymentReceipt(ctx context.Context, data *frontend.DashboardData, teacherID int64) {
	accessID, err := dbRO.GetQueries().GetLatestOpenAccessByTeacherID(ctx, teacherID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		logs.Log().Warn("payment receipt access lookup", zap.Error(err))
		return
	}

	payment, err := dbRO.GetQueries().GetPendingPaymentForTeacherReceipt(ctx, queries.GetPendingPaymentForTeacherReceiptParams{
		TeacherID:         teacherID,
		Column2:           accessID,
		DismissedAccessID: utils.NullInt64(accessID),
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return
		}
		logs.Log().Warn("payment receipt lookup", zap.Error(err))
		return
	}

	persistent := payment.ReceiptNudge != 0
	data.ShowPaymentReceipt = true
	data.PaymentReceipt = frontend.PaymentReceiptData{
		PaymentID:       strconv.FormatInt(payment.ID, 10),
		PaymentMethod:   constants.PaymentMethod(payment.PaymentMethod),
		ReferenceNumber: payment.ReferenceNumber,
		Amount:          payment.Amount,
		Currency:        payment.Currency,
		PeriodLabel:     formatReportCutoffLabel(payment.PeriodStart, payment.PeriodEnd),
		SentAt:          formatPaymentTimestamp(payment.SentAt),
		EditReason:      paymentEditReasonString(payment.LastEditReason),
		ShowDeferAction: !persistent,
		Persistent:      persistent,
	}
}

type teacherPaymentFormFields struct {
	PaymentMethod   string
	ReferenceNumber string
	Currency        string
	Amount          float64
}

func parseTeacherPaymentForm(r *http.Request) (teacherPaymentFormFields, error) {
	paymentMethod := strings.TrimSpace(r.FormValue("paymentMethod"))
	referenceNumber := strings.TrimSpace(r.FormValue("referenceNumber"))
	currency := strings.TrimSpace(r.FormValue("currency"))
	amountRaw := strings.TrimSpace(r.FormValue("amount"))

	if !constants.ValidPaymentMethod(paymentMethod) {
		return teacherPaymentFormFields{}, ErrInvalidPaymentMethod
	}
	if referenceNumber == "" {
		return teacherPaymentFormFields{}, ErrReferenceNumberRequired
	}
	if !constants.ValidCurrency(currency) {
		return teacherPaymentFormFields{}, ErrInvalidCurrency
	}
	amount, err := strconv.ParseFloat(amountRaw, 64)
	if err != nil || amount <= 0 {
		return teacherPaymentFormFields{}, ErrInvalidPaymentAmount
	}
	return teacherPaymentFormFields{
		PaymentMethod:   paymentMethod,
		ReferenceNumber: referenceNumber,
		Currency:        currency,
		Amount:          amount,
	}, nil
}

func paymentEditReasonString(reason sql.NullString) string {
	if reason.Valid {
		return strings.TrimSpace(reason.String)
	}
	return ""
}

func handlePaymentEditForm(w http.ResponseWriter, r *http.Request, paymentID int64) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}
	if !auth.HasAdminAccess(auth.GetRole(r.Context())) {
		HttpError(w, MsgForbidden, http.StatusForbidden)
		return
	}

	ctx := r.Context()
	payment, err := dbRO.GetQueries().GetTeacherPaymentByID(ctx, paymentID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			sendErrorLog(w, ErrPaymentNotFound.Error())
			return
		}
		sendErrorLog(w, "failed to load payment")
		return
	}

	profile, err := dbRO.GetQueries().GetTeacherProfileByID(ctx, payment.TeacherID)
	if err != nil {
		sendErrorLog(w, MsgTeacherNotFound)
		return
	}

	writeHTML(w)
	teacherName := utils.ComposePersonName(profile.FirstName, profile.MiddleName, profile.LastName)
	if err := frontend.ReportPaymentModal(buildPaymentEditFormData(payment, teacherName, buildReportTeacherAvatarProps(payment.TeacherID, profile), "")).Render(ctx, w); err != nil {
		HttpError(w, err.Error(), http.StatusInternalServerError)
	}
}

func handlePaymentEditSubmit(w http.ResponseWriter, r *http.Request, paymentID int64) {
	if !requireMethod(w, r, http.MethodPost) {
		return
	}
	if !auth.HasAdminAccess(auth.GetRole(r.Context())) {
		HttpError(w, MsgForbidden, http.StatusForbidden)
		return
	}

	if err := r.ParseForm(); err != nil {
		sendErrorLog(w, "invalid request")
		return
	}

	ctx := r.Context()
	payment, err := dbRO.GetQueries().GetTeacherPaymentByID(ctx, paymentID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			sendErrorLog(w, ErrPaymentNotFound.Error())
			return
		}
		sendErrorLog(w, "failed to load payment")
		return
	}

	profile, err := dbRO.GetQueries().GetTeacherProfileByID(ctx, payment.TeacherID)
	if err != nil {
		sendErrorLog(w, MsgTeacherNotFound)
		return
	}
	teacherName := utils.ComposePersonName(profile.FirstName, profile.MiddleName, profile.LastName)
	avatar := buildReportTeacherAvatarProps(payment.TeacherID, profile)

	editReason := strings.TrimSpace(r.FormValue("reason"))
	if editReason == "" {
		renderPaymentEditError(w, r, payment, teacherName, avatar, ErrPaymentEditReasonRequired.Error())
		return
	}

	fields, err := parseTeacherPaymentForm(r)
	if err != nil {
		renderPaymentEditError(w, r, payment, teacherName, avatar, err.Error())
		return
	}

	if err := dbRW.GetQueries().UpdateTeacherPaymentDetails(ctx, queries.UpdateTeacherPaymentDetailsParams{
		PaymentMethod:   fields.PaymentMethod,
		ReferenceNumber: fields.ReferenceNumber,
		Amount:          fields.Amount,
		Currency:        fields.Currency,
		LastEditReason:  sql.NullString{String: editReason, Valid: true},
		ID:              paymentID,
	}); err != nil {
		sendErrorLog(w, "failed to update payment")
		return
	}

	user := auth.GetUser(ctx)
	if err := payroll.OnPaymentEdited(ctx, dbRW.GetQueries(), paymentID, user.ID, user.Name, editReason); err != nil {
		logs.Log().Warn("payroll on payment edited", zap.Error(err))
	}

	insertAuditLogAs(ctx, user, "payments", fmt.Sprintf(
		"edited payment #%d for %s: %s (reason: %s)",
		paymentID,
		teacherName,
		utils.FormatCurrency(fields.Amount, fields.Currency),
		editReason,
	))
	notifyTeacher(ctx, payment.TeacherID, teacherName, user, notifications.KindPaymentSent,
		fmt.Sprintf("Payment details were updated to %s (ref %s). Please confirm receipt again.", utils.FormatCurrency(fields.Amount, fields.Currency), fields.ReferenceNumber), "")

	row, err := loadPaymentRow(ctx, paymentID, 0)
	if err != nil {
		w.Header().Set(headerHXTrigger, `{"showSuccessBanner":"Payment updated"}`)
		windowClosePaymentEditModal(w)
		return
	}

	writeHTML(w)
	w.Header().Set(headerHXTrigger, `{"showSuccessBanner":"Payment updated"}`)
	if err := frontend.PaymentEditPostResponse(row, true).Render(ctx, w); err != nil {
		HttpError(w, err.Error(), http.StatusInternalServerError)
	}
}

func buildPaymentEditFormData(payment queries.GetTeacherPaymentByIDRow, teacherName string, avatar frontend.AvatarProps, formErr string) frontend.ReportPaymentFormData {
	currency := payment.Currency
	if currency == "" {
		currency = string(constants.TrialClassCurrency)
	}
	return frontend.ReportPaymentFormData{
		IsEdit:          true,
		PaymentID:       strconv.FormatInt(payment.ID, 10),
		TeacherID:       strconv.FormatInt(payment.TeacherID, 10),
		TeacherName:     teacherName,
		TeacherAvatar:   avatar,
		CutoffLabel:     formatReportCutoffLabel(payment.PeriodStart, payment.PeriodEnd),
		PaymentMethod:   constants.PaymentMethod(payment.PaymentMethod),
		ReferenceNumber: payment.ReferenceNumber,
		AmountValue:     frontend.FormatPaymentAmountInput(payment.Amount),
		CurrencyValue:   currency,
		Error:           formErr,
	}
}

func renderPaymentEditError(w http.ResponseWriter, r *http.Request, payment queries.GetTeacherPaymentByIDRow, teacherName string, avatar frontend.AvatarProps, message string) {
	ctx := r.Context()
	editReason := strings.TrimSpace(r.FormValue("reason"))
	data := buildPaymentEditFormData(payment, teacherName, avatar, message)
	data.EditReason = editReason
	if fields, err := parseTeacherPaymentForm(r); err == nil {
		data.PaymentMethod = constants.PaymentMethod(fields.PaymentMethod)
		data.ReferenceNumber = fields.ReferenceNumber
		data.AmountValue = frontend.FormatPaymentAmountInput(fields.Amount)
		data.CurrencyValue = fields.Currency
	}
	writeHTML(w)
	if err := frontend.ReportPaymentModal(data).Render(ctx, w); err != nil {
		HttpError(w, err.Error(), http.StatusInternalServerError)
	}
}

func windowClosePaymentEditModal(w http.ResponseWriter) {
	writeHTML(w)
	fmt.Fprint(w, `<div id="paymentReceiptModalHost" hx-swap-oob="innerHTML"></div>`)
}

func formatPaymentTimestamp(raw string) string {
	if raw == "" {
		return ""
	}
	t, err := time.ParseInLocation(constants.DateTimeSecondsLayout, raw, time.UTC)
	if err != nil {
		t, err = time.ParseInLocation(constants.DateTimeLayout, raw, time.UTC)
		if err != nil {
			return raw
		}
	}
	return utils.DateTimeSecondsPHT(t)
}
