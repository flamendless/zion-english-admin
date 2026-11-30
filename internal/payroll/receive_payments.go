package payroll

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"zion-english/internal/constants"
	"zion-english/internal/database/queries"
	"zion-english/internal/parentpaymentocr"
)

type ReceivePaymentsScan struct {
	RawText   string
	OCRFailed bool
	OCRErrMsg string
	Entries   []parentpaymentocr.PaymentOCREntry
}

func ResolveParentPaymentCurrency(studentParentCurrency string) string {
	currency := strings.TrimSpace(studentParentCurrency)
	if constants.ValidCurrency(currency) {
		return currency
	}
	return "KRW"
}

func ReplaceParentPaymentImport(
	ctx context.Context,
	q *queries.Queries,
	sessionID, createdByTeacherID int64,
	scan ReceivePaymentsScan,
) (int64, error) {
	if err := q.DeletePayrollParentPaymentImportBySessionID(ctx, sessionID); err != nil {
		return 0, fmt.Errorf("delete prior import: %w", err)
	}
	ocrFailed := int64(0)
	if scan.OCRFailed {
		ocrFailed = 1
	}
	importID, err := q.InsertPayrollParentPaymentImport(ctx, queries.InsertPayrollParentPaymentImportParams{
		SessionID:          sessionID,
		RawOcrText:         scan.RawText,
		OcrFailed:          ocrFailed,
		OcrErrorMsg:        scan.OCRErrMsg,
		CreatedByTeacherID: createdByTeacherID,
	})
	if err != nil {
		return 0, fmt.Errorf("insert import: %w", err)
	}
	for i, entry := range scan.Entries {
		disp := parentpaymentocr.MapEntryToDisplayRow(entry)
		isComplete := int64(0)
		if disp.Complete {
			isComplete = 1
		}
		isError := int64(0)
		if disp.IsError {
			isError = 1
		}
		_, err := q.InsertPayrollParentPaymentImportRow(ctx, queries.InsertPayrollParentPaymentImportRowParams{
			ImportID:     importID,
			SortOrder:    int64(i),
			TxDatetime:   disp.TxDateTime,
			LegalName:    disp.LegalName,
			Amount:       disp.Amount,
			OtherDetails: disp.OtherDetails,
			RawLine:      disp.RawLine,
			IsComplete:   isComplete,
			IsError:      isError,
		})
		if err != nil {
			return 0, fmt.Errorf("insert import row: %w", err)
		}
	}
	if err := q.SetPayrollSessionReceivePaymentsStatus(ctx, queries.SetPayrollSessionReceivePaymentsStatusParams{
		ReceivePaymentsStatus: string(constants.PayrollReceivePaymentsStatusInProgress),
		ID:                    sessionID,
	}); err != nil {
		return 0, err
	}
	return importID, nil
}

func FinishReceivePayments(
	ctx context.Context,
	q *queries.Queries,
	sessionID, recordedByTeacherID int64,
) (int64, error) {
	session, err := q.GetPayrollSessionByID(ctx, sessionID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, ErrSessionNotFound
		}
		return 0, err
	}
	if session.Status != string(constants.PayrollSessionStatusActive) {
		return 0, ErrSessionNotActive
	}
	importRow, err := q.GetPayrollParentPaymentImportBySessionID(ctx, sessionID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, ErrReceivePaymentsImportMissing
		}
		return 0, err
	}
	pending, err := q.CountPayrollParentPaymentImportRowsPending(ctx, sessionID)
	if err != nil {
		return 0, err
	}
	if pending > 0 {
		return 0, ErrReceivePaymentsNotReady
	}
	confirmRows, err := q.ListPayrollParentPaymentImportRowsConfirmed(ctx, importRow.ID)
	if err != nil {
		return 0, err
	}
	var inserted int64
	for _, row := range confirmRows {
		if !row.StudentID.Valid || row.StudentID.Int64 <= 0 {
			return 0, ErrReceivePaymentsStudentRequired
		}
		if row.Amount <= 0 {
			return 0, fmt.Errorf("[PAYROLL] invalid payment amount")
		}
		importRowID := sql.NullInt64{Int64: row.ID, Valid: true}
		exists, err := q.StudentParentPaymentExistsForImportRow(ctx, importRowID)
		if err != nil {
			return 0, err
		}
		if exists {
			continue
		}
		student, err := q.GetStudentByID(ctx, row.StudentID.Int64)
		if err != nil {
			return 0, fmt.Errorf("get student: %w", err)
		}
		currency := ResolveParentPaymentCurrency(student.ParentCurrency.String)
		_, err = q.InsertStudentParentPayment(ctx, queries.InsertStudentParentPaymentParams{
			StudentID:           row.StudentID.Int64,
			PayrollSessionID:    sessionID,
			ImportRowID:         importRowID,
			PeriodStart:         session.PeriodStart,
			PeriodEnd:           session.PeriodEnd,
			Amount:              row.Amount,
			Currency:            currency,
			PayerLegalName:      row.LegalName,
			TxDatetime:          row.TxDatetime,
			OtherDetails:        row.OtherDetails,
			RecordedByTeacherID: recordedByTeacherID,
		})
		if err != nil {
			return 0, fmt.Errorf("insert student parent payment: %w", err)
		}
		inserted++
	}
	if err := q.SetPayrollSessionReceivePaymentsStatus(ctx, queries.SetPayrollSessionReceivePaymentsStatusParams{
		ReceivePaymentsStatus: string(constants.PayrollReceivePaymentsStatusCompleted),
		ID:                    sessionID,
	}); err != nil {
		return 0, err
	}
	return inserted, nil
}