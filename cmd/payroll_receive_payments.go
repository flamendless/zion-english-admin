package cmd

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"zion-english/frontend"
	"zion-english/internal/auth"
	"zion-english/internal/constants"
	"zion-english/internal/database/queries"
	"zion-english/internal/logs"
	"zion-english/internal/parentpaymentocr"
	"zion-english/internal/payroll"
	"zion-english/internal/utils"

	"go.uber.org/zap"
)

func handlePayrollReceivePaymentsSubpath(w http.ResponseWriter, r *http.Request, sessionID int64, tail string) {
	sub := strings.TrimPrefix(tail, "receive-payments/")
	switch {
	case sub == "scan" && r.Method == http.MethodPost:
		handleReceivePaymentsScan(w, r, sessionID)
	case sub == "step2" && r.Method == http.MethodGet:
		handleReceivePaymentsStep2Partial(w, r, sessionID)
	case sub == "step3" && r.Method == http.MethodGet:
		handleReceivePaymentsStep3Partial(w, r, sessionID)
	case sub == "students/search" && r.Method == http.MethodGet:
		handleReceivePaymentsStudentSearch(w, r, sessionID)
	case sub == "finish" && r.Method == http.MethodPost:
		handleReceivePaymentsFinish(w, r, sessionID)
	case strings.HasPrefix(sub, "rows/"):
		handleReceivePaymentsRowSubpath(w, r, sessionID, strings.TrimPrefix(sub, "rows/"))
	default:
		HttpError(w, MsgNotFound, http.StatusNotFound)
	}
}

func handleReceivePaymentsRowSubpath(w http.ResponseWriter, r *http.Request, sessionID int64, tail string) {
	parts := strings.SplitN(tail, "/", 2)
	if len(parts) < 2 {
		HttpError(w, MsgNotFound, http.StatusNotFound)
		return
	}
	rowID, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || rowID <= 0 {
		HttpError(w, MsgNotFound, http.StatusNotFound)
		return
	}
	switch {
	case parts[1] == "confirm" && r.Method == http.MethodPost:
		handleReceivePaymentsRowConfirm(w, r, sessionID, rowID)
	case parts[1] == "discard" && r.Method == http.MethodPost:
		handleReceivePaymentsRowDiscard(w, r, sessionID, rowID)
	default:
		HttpError(w, MsgNotFound, http.StatusNotFound)
	}
}

func requireActiveReceivePaymentsSession(ctx context.Context, sessionID int64) (queries.GetPayrollSessionByIDRow, error) {
	session, err := dbRO.GetQueries().GetPayrollSessionByID(ctx, sessionID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return queries.GetPayrollSessionByIDRow{}, payroll.ErrSessionNotFound
		}
		return queries.GetPayrollSessionByIDRow{}, err
	}
	if session.Status != string(constants.PayrollSessionStatusActive) {
		return queries.GetPayrollSessionByIDRow{}, payroll.ErrSessionNotActive
	}
	return session, nil
}

func handleReceivePaymentsScan(w http.ResponseWriter, r *http.Request, sessionID int64) {
	if !requireMethod(w, r, http.MethodPost) {
		return
	}
	ctx := r.Context()
	user := auth.GetUser(ctx)
	if _, err := requireActiveReceivePaymentsSession(ctx, sessionID); err != nil {
		sendErrorLog(w, err.Error())
		return
	}
	writeHTML(w)
	if err := r.ParseMultipartForm(maxDocumentBytes); err != nil {
		renderReceivePaymentsStep2Wrap(w, r, sessionID, 0, buildParentPaymentOCRStep2Data(parentPaymentScanResult{
			OCRFailed: true,
			OCRMsg:    "Upload failed or file is too large",
		}))
		return
	}
	file, header, err := r.FormFile("image")
	if err != nil {
		renderReceivePaymentsStep2Wrap(w, r, sessionID, 0, buildParentPaymentOCRStep2Data(parentPaymentScanResult{
			OCRFailed: true,
			OCRMsg:    "Please choose an image to upload",
		}))
		return
	}
	defer file.Close()
	imageBytes, err := io.ReadAll(file)
	if err != nil {
		sendErrorLog(w, "Failed to read uploaded image")
		return
	}
	reader := bytes.NewReader(imageBytes)
	ext, err := validateDocumentUpload(reader, header.Filename, int64(len(imageBytes)))
	if err != nil {
		renderReceivePaymentsStep2Wrap(w, r, sessionID, 0, buildParentPaymentOCRStep2Data(parentPaymentScanResult{
			OCRFailed: true,
			OCRMsg:    userFacingUploadError(err),
		}))
		return
	}
	scan := scanParentPaymentImage(ctx, imageBytes, ext)
	importID, err := payroll.ReplaceParentPaymentImport(ctx, dbRW.GetQueries(), sessionID, user.ID, payroll.ReceivePaymentsScan{
		RawText:   scan.RawText,
		OCRFailed: scan.OCRFailed,
		OCRErrMsg: scan.OCRMsg,
		Entries:   scan.Entries,
	})
	if err != nil {
		logs.Log().Error("receive payments import", zap.Error(err))
		sendErrorLog(w, "Failed to save payment scan")
		return
	}
	insertAuditLogAs(ctx, user, "payroll", fmt.Sprintf("Scanned parent payments for payroll session #%d", sessionID))
	step2 := buildParentPaymentOCRStep2Data(scan)
	renderReceivePaymentsStep2Wrap(w, r, sessionID, importID, step2)
}

func renderReceivePaymentsStep2Wrap(w http.ResponseWriter, r *http.Request, sessionID, importID int64, step2 frontend.ParentPaymentOCRStep2Data) {
	if err := frontend.ReceivePaymentsStep2Host(strconv.FormatInt(sessionID, 10), strconv.FormatInt(importID, 10), step2).Render(r.Context(), w); err != nil {
		HttpError(w, err.Error(), http.StatusInternalServerError)
	}
}

func handleReceivePaymentsStep2Partial(w http.ResponseWriter, r *http.Request, sessionID int64) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}
	ctx := r.Context()
	if _, err := requireActiveReceivePaymentsSession(ctx, sessionID); err != nil {
		sendErrorLog(w, err.Error())
		return
	}
	writeHTML(w)
	importRow, err := dbRO.GetQueries().GetPayrollParentPaymentImportBySessionID(ctx, sessionID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			fmt.Fprint(w, `<p class="empty-state">No scan yet.</p>`)
			return
		}
		HttpError(w, "Failed to load payment import", http.StatusInternalServerError)
		return
	}
	step2, err := buildReceivePaymentsStep2FromImport(ctx, importRow)
	if err != nil {
		HttpError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	renderReceivePaymentsStep2Wrap(w, r, sessionID, importRow.ID, step2)
}

func buildReceivePaymentsStep2FromImport(ctx context.Context, imp queries.TblPayrollParentPaymentImport) (frontend.ParentPaymentOCRStep2Data, error) {
	rows, err := dbRO.GetQueries().ListPayrollParentPaymentImportRows(ctx, imp.ID)
	if err != nil {
		return frontend.ParentPaymentOCRStep2Data{}, err
	}
	data := frontend.ParentPaymentOCRStep2Data{
		OCRFailed: imp.OcrFailed == 1,
		ErrorMsg:  imp.OcrErrorMsg,
		RawText:   imp.RawOcrText,
	}
	for _, row := range rows {
		stepRow := frontend.ParentPaymentOCRStep2Row{
			TxDateTime:   displayOCRField(row.TxDatetime),
			LegalName:    displayOCRField(row.LegalName),
			OtherDetails: displayOCROtherDetails(row.OtherDetails),
			RawLine:      row.RawLine,
		}
		if row.Amount > 0 {
			stepRow.Amount = formatParsedAmount(row.Amount, "")
		} else {
			stepRow.Amount = constants.DisplayNotSet
		}
		if row.IsComplete == 1 {
			stepRow.Complete = "Yes"
		} else {
			stepRow.Complete = "No"
		}
		if row.IsError == 1 {
			data.Errors = append(data.Errors, stepRow)
		} else {
			data.Parsed = append(data.Parsed, stepRow)
		}
	}
	return data, nil
}

func displayOCRField(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return constants.DisplayNotSet
	}
	return s
}

func handleReceivePaymentsStep3Partial(w http.ResponseWriter, r *http.Request, sessionID int64) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}
	ctx := r.Context()
	if _, err := requireActiveReceivePaymentsSession(ctx, sessionID); err != nil {
		sendErrorLog(w, err.Error())
		return
	}
	writeHTML(w)
	data, err := buildReceivePaymentsStep3Data(ctx, sessionID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			fmt.Fprint(w, `<p class="empty-state">No payment rows to confirm. Scan an image first.</p>`)
			return
		}
		HttpError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if err := frontend.ReceivePaymentsStep3Panel(data).Render(ctx, w); err != nil {
		HttpError(w, err.Error(), http.StatusInternalServerError)
	}
}

func buildReceivePaymentsStep3Data(ctx context.Context, sessionID int64) (frontend.ReceivePaymentsStep3Data, error) {
	importRow, err := dbRO.GetQueries().GetPayrollParentPaymentImportBySessionID(ctx, sessionID)
	if err != nil {
		return frontend.ReceivePaymentsStep3Data{}, err
	}
	pending, err := dbRO.GetQueries().CountPayrollParentPaymentImportRowsPending(ctx, sessionID)
	if err != nil {
		return frontend.ReceivePaymentsStep3Data{}, err
	}
	totalRows, err := dbRO.GetQueries().CountPayrollParentPaymentImportRowsAuditableNonError(ctx, importRow.ID)
	if err != nil {
		return frontend.ReceivePaymentsStep3Data{}, err
	}
	confirmed, err := dbRO.GetQueries().CountPayrollParentPaymentImportRowsConfirmedNonError(ctx, importRow.ID)
	if err != nil {
		return frontend.ReceivePaymentsStep3Data{}, err
	}
	out := frontend.ReceivePaymentsStep3Data{
		SessionID:   strconv.FormatInt(sessionID, 10),
		ImportID:    strconv.FormatInt(importRow.ID, 10),
		AllResolved: pending == 0,
		TotalRows:   int(totalRows),
	}
	if pending > 0 {
		out.CurrentRow = int(confirmed) + 1
	}
	pendingRows, err := dbRO.GetQueries().ListPayrollParentPaymentImportRowsPendingNonError(ctx, importRow.ID)
	if err != nil {
		return frontend.ReceivePaymentsStep3Data{}, err
	}
	if len(pendingRows) == 0 {
		if out.AllResolved {
			confirmedRows, err := buildReceivePaymentsConfirmedReviewRows(ctx, importRow.ID)
			if err != nil {
				return frontend.ReceivePaymentsStep3Data{}, err
			}
			out.ConfirmedRows = confirmedRows
		}
		return out, nil
	}
	card, err := receivePaymentsConfirmCardFromRow(ctx, sessionID, pendingRows[0])
	if err != nil {
		return frontend.ReceivePaymentsStep3Data{}, err
	}
	out.HasActiveCard = true
	out.ActiveCard = card
	return out, nil
}

func buildReceivePaymentsConfirmedReviewRows(ctx context.Context, importID int64) ([]frontend.ReceivePaymentsReviewRow, error) {
	rows, err := dbRO.GetQueries().ListPayrollParentPaymentImportRowsConfirmed(ctx, importID)
	if err != nil {
		return nil, err
	}
	out := make([]frontend.ReceivePaymentsReviewRow, 0, len(rows))
	for _, row := range rows {
		item, err := receivePaymentsReviewRowFromImportRow(ctx, row)
		if err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, nil
}

func receivePaymentsReviewRowFromImportRow(ctx context.Context, row queries.TblPayrollParentPaymentImportRow) (frontend.ReceivePaymentsReviewRow, error) {
	amount := constants.DisplayNotSet
	if row.Amount > 0 {
		amount = fmt.Sprintf("%.2f", row.Amount)
	}
	item := frontend.ReceivePaymentsReviewRow{
		TxDateTime:   displayOCRField(row.TxDatetime),
		LegalName:    displayOCRField(row.LegalName),
		Amount:       amount,
		OtherDetails: displayOCRField(row.OtherDetails),
	}
	if !row.StudentID.Valid || row.StudentID.Int64 <= 0 {
		return item, nil
	}
	student, err := dbRO.GetQueries().GetStudentByID(ctx, row.StudentID.Int64)
	if err != nil {
		return item, err
	}
	item.StudentName = student.Name
	item.StudentNumber = student.StudentNumber.String
	item.StudentLegal = student.LegalName.String
	item.Avatar = buildStudentAvatarProps(student.Name, student.AssignedColor, student.IsTestSeed == 1, "sm", student.NationalityID)
	return item, nil
}

func receivePaymentsConfirmCardFromRow(ctx context.Context, sessionID int64, row queries.TblPayrollParentPaymentImportRow) (frontend.ReceivePaymentsConfirmCard, error) {
	amount := ""
	if row.Amount > 0 {
		amount = fmt.Sprintf("%.2f", row.Amount)
	}
	card := frontend.ReceivePaymentsConfirmCard{
		RowID:        strconv.FormatInt(row.ID, 10),
		TxDateTime:   row.TxDatetime,
		LegalName:    row.LegalName,
		Amount:       amount,
		OtherDetails: row.OtherDetails,
		Confirmed:    row.ReviewStatus == string(constants.PayrollParentPaymentReviewConfirmed),
	}
	if row.StudentID.Valid && row.StudentID.Int64 > 0 {
		card.StudentID = strconv.FormatInt(row.StudentID.Int64, 10)
		student, err := dbRO.GetQueries().GetStudentByID(ctx, row.StudentID.Int64)
		if err != nil {
			return card, err
		}
		card.StudentName = student.Name
		card.StudentNumber = student.StudentNumber.String
		card.StudentLegal = student.LegalName.String
		card.Avatar = buildStudentAvatarProps(student.Name, student.AssignedColor, student.IsTestSeed == 1, "sm", student.NationalityID)
	}
	return card, nil
}

func handleReceivePaymentsStudentSearch(w http.ResponseWriter, r *http.Request, sessionID int64) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}
	ctx := r.Context()
	if _, err := requireActiveReceivePaymentsSession(ctx, sessionID); err != nil {
		sendErrorLog(w, err.Error())
		return
	}
	q := firstQueryParam(r, "studentQ", "q")
	rowID := strings.TrimSpace(r.URL.Query().Get("rowId"))
	writeHTML(w)
	if q == "" {
		frontend.ReceivePaymentsStudentSearchResults(nil, rowID).Render(ctx, w)
		return
	}
	students, err := dbRO.GetQueries().SearchStudentsByName(ctx, studentSearchParams(q))
	if err != nil {
		HttpError(w, MsgFailedToSearchStudents, http.StatusInternalServerError)
		return
	}
	items := make([]frontend.ReceivePaymentsStudentSearchItem, 0, len(students))
	for _, s := range students {
		items = append(items, frontend.ReceivePaymentsStudentSearchItem{
			ID:     s.ID,
			Name:   utils.StudentDisplayNameFromNull(s.Name, s.StudentNumber, s.LegalName),
			Avatar: buildStudentAvatarProps(s.Name, s.AssignedColor, s.IsTestSeed == 1, "sm", s.NationalityID),
		})
	}
	if err := frontend.ReceivePaymentsStudentSearchResults(items, rowID).Render(ctx, w); err != nil {
		HttpError(w, err.Error(), http.StatusInternalServerError)
	}
}

func handleReceivePaymentsRowConfirm(w http.ResponseWriter, r *http.Request, sessionID, rowID int64) {
	if !requireMethod(w, r, http.MethodPost) {
		return
	}
	ctx := r.Context()
	user := auth.GetUser(ctx)
	if _, err := requireActiveReceivePaymentsSession(ctx, sessionID); err != nil {
		sendErrorLog(w, err.Error())
		return
	}
	if err := r.ParseForm(); err != nil {
		sendErrorLog(w, "Invalid form")
		return
	}
	studentID, err := strconv.ParseInt(strings.TrimSpace(r.FormValue("student_id")), 10, 64)
	if err != nil || studentID <= 0 {
		sendErrorLog(w, payroll.ErrReceivePaymentsStudentRequired.Error())
		return
	}
	row, err := dbRO.GetQueries().GetPayrollParentPaymentImportRow(ctx, rowID)
	if err != nil {
		sendErrorLog(w, payroll.ErrReceivePaymentsRowNotFound.Error())
		return
	}
	if row.SessionID != sessionID {
		sendErrorLog(w, payroll.ErrReceivePaymentsRowNotFound.Error())
		return
	}
	amount, err := strconv.ParseFloat(strings.TrimSpace(r.FormValue("amount")), 64)
	if err != nil || amount <= 0 {
		sendErrorLog(w, "invalid amount")
		return
	}
	txDatetime := strings.TrimSpace(r.FormValue("tx_datetime"))
	legalName := strings.TrimSpace(r.FormValue("legal_name"))
	otherDetails := strings.TrimSpace(r.FormValue("other_details"))
	err = dbRW.GetQueries().ConfirmPayrollParentPaymentImportRow(ctx, queries.ConfirmPayrollParentPaymentImportRowParams{
		TxDatetime:   txDatetime,
		LegalName:    legalName,
		Amount:       amount,
		OtherDetails: otherDetails,
		StudentID:    sql.NullInt64{Int64: studentID, Valid: true},
		ID:           rowID,
	})
	if err != nil {
		sendErrorLog(w, payroll.ErrReceivePaymentsRowNotPending.Error())
		return
	}
	insertAuditLogAs(ctx, user, "payroll", fmt.Sprintf("Confirmed parent payment row #%d in session #%d", rowID, sessionID))
	writeReceivePaymentsStep3Panel(w, r, sessionID)
}

func handleReceivePaymentsRowDiscard(w http.ResponseWriter, r *http.Request, sessionID, rowID int64) {
	if !requireMethod(w, r, http.MethodPost) {
		return
	}
	ctx := r.Context()
	user := auth.GetUser(ctx)
	if _, err := requireActiveReceivePaymentsSession(ctx, sessionID); err != nil {
		sendErrorLog(w, err.Error())
		return
	}
	row, err := dbRO.GetQueries().GetPayrollParentPaymentImportRow(ctx, rowID)
	if err != nil {
		sendErrorLog(w, payroll.ErrReceivePaymentsRowNotFound.Error())
		return
	}
	if row.SessionID != sessionID {
		sendErrorLog(w, payroll.ErrReceivePaymentsRowNotFound.Error())
		return
	}
	if err := dbRW.GetQueries().DiscardPayrollParentPaymentImportRow(ctx, rowID); err != nil {
		sendErrorLog(w, payroll.ErrReceivePaymentsRowNotPending.Error())
		return
	}
	insertAuditLogAs(ctx, user, "payroll", fmt.Sprintf("Discarded parent payment row #%d in session #%d", rowID, sessionID))
	writeReceivePaymentsStep3Panel(w, r, sessionID)
}

func writeReceivePaymentsStep3Panel(w http.ResponseWriter, r *http.Request, sessionID int64) {
	writeHTML(w)
	data, err := buildReceivePaymentsStep3Data(r.Context(), sessionID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			fmt.Fprint(w, `<p class="empty-state">No payment rows to confirm.</p>`)
			return
		}
		HttpError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if err := frontend.ReceivePaymentsStep3Panel(data).Render(r.Context(), w); err != nil {
		HttpError(w, err.Error(), http.StatusInternalServerError)
	}
}

func handleReceivePaymentsFinish(w http.ResponseWriter, r *http.Request, sessionID int64) {
	if !requireMethod(w, r, http.MethodPost) {
		return
	}
	ctx := r.Context()
	user := auth.GetUser(ctx)
	n, err := payroll.FinishReceivePayments(ctx, dbRW.GetQueries(), sessionID, user.ID)
	if err != nil {
		if errors.Is(err, payroll.ErrReceivePaymentsNotReady) {
			setErrorFlash(w, err.Error())
		} else {
			setErrorFlash(w, "Failed to record parent payments")
		}
		HttpRedirect(w, r, fmt.Sprintf("/payroll/sessions/%d", sessionID))
		return
	}
	insertAuditLogAs(ctx, user, "payroll", fmt.Sprintf("Finished receive payments for payroll session #%d (%d payments)", sessionID, n))
	setSuccessFlash(w, fmt.Sprintf("Recorded %d parent payment(s)", n))
	HttpRedirect(w, r, fmt.Sprintf("/payroll/sessions/%d", sessionID))
}

func activePayrollSessionAllowsReceivePayments(session queries.GetPayrollSessionByIDRow) bool {
	return session.Status == string(constants.PayrollSessionStatusActive)
}

func receivePaymentsWizardDataForOCR(ctx context.Context, session queries.GetPayrollSessionByIDRow) frontend.ReceivePaymentsWizardData {
	data := receivePaymentsWizardData(ctx, session)
	data.CanOpenReceivePayments = activePayrollSessionAllowsReceivePayments(session)
	return data
}

func receivePaymentsWizardData(ctx context.Context, session queries.GetPayrollSessionByIDRow) frontend.ReceivePaymentsWizardData {
	data := frontend.ReceivePaymentsWizardData{
		SessionID:              strconv.FormatInt(session.ID, 10),
		TesseractInstalled:     parentpaymentocr.TesseractInstalled(),
		TesseractLanguages:     parentpaymentocr.ResolvedTesseractLanguages(),
		ReceivePaymentsStatus:  constants.PayrollReceivePaymentsStatus(session.ReceivePaymentsStatus),
		CanOpenReceivePayments: receivePaymentsToolbarCanOpen(session),
	}
	if imp, err := dbRO.GetQueries().GetPayrollParentPaymentImportBySessionID(ctx, session.ID); err == nil {
		data.HasImport = true
		data.ImportID = strconv.FormatInt(imp.ID, 10)
		if step2, err := buildReceivePaymentsStep2FromImport(ctx, imp); err == nil {
			data.Step2 = step2
		}
		if step3, err := buildReceivePaymentsStep3Data(ctx, session.ID); err == nil {
			data.Step3 = step3
		}
	}
	return data
}

func receivePaymentsToolbarCanOpen(session queries.GetPayrollSessionByIDRow) bool {
	return session.Status == string(constants.PayrollSessionStatusActive) &&
		session.ReceivePaymentsStatus != string(constants.PayrollReceivePaymentsStatusCompleted)
}