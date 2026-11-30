package cmd

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"io"
	"net/http"
	"strings"
	"zion-english/frontend"
	"zion-english/internal/constants"
	"zion-english/internal/logs"
	"zion-english/internal/parentpaymentocr"

	"go.uber.org/zap"
)

type parentPaymentScanResult struct {
	RawText   string
	Entries   []parentpaymentocr.PaymentOCREntry
	OCRFailed bool
	OCRMsg    string
}

func scanParentPaymentImage(ctx context.Context, imageBytes []byte, ext string) parentPaymentScanResult {
	text, ocrErr := parentpaymentocr.DetectDocumentText(ctx, imageBytes, ext)
	if ocrErr != nil {
		logs.Log().Error("parent payments OCR", zap.Error(ocrErr))
		return parentPaymentScanResult{
			Entries: []parentpaymentocr.PaymentOCREntry{{
				RawLine:    ocrErr.Error(),
				ScanFailed: true,
			}},
			OCRFailed: true,
			OCRMsg:    ocrErr.Error(),
		}
	}

	entries := parentpaymentocr.ParsePaymentEntries(text)
	if len(entries) == 0 {
		entries = []parentpaymentocr.PaymentOCREntry{{
			RawLine: strings.TrimSpace(text),
			HasName: strings.TrimSpace(text) != "",
		}}
		if entries[0].HasName {
			entries[0].LegalName = entries[0].RawLine
		}
	}
	return parentPaymentScanResult{
		RawText: text,
		Entries: entries,
	}
}

func handleParentPaymentOCRTool(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
		return
	}

	ctx := r.Context()
	data := frontend.ParentPaymentOCRToolData{
		TesseractInstalled:             parentpaymentocr.TesseractInstalled(),
		TesseractLanguages:             parentpaymentocr.ResolvedTesseractLanguages(),
		ReceivePaymentsDisabledTooltip: "Parent payments already recorded for this session.",
	}
	if active, err := dbRO.GetQueries().GetActivePayrollSession(ctx); err == nil {
		data.HasActivePayrollSession = true
		idRow := payrollSessionIDRowFromActive(active)
		data.CanOpenReceivePayments = activePayrollSessionAllowsReceivePayments(idRow)
		if data.CanOpenReceivePayments {
			data.ShowReceiveWizard = true
			data.ReceivePaymentsWizard = receivePaymentsWizardDataForOCR(ctx, idRow)
		}
	} else if !errors.Is(err, sql.ErrNoRows) {
		logs.Log().Error("load active payroll session for parent payment OCR", zap.Error(err))
	}

	if err := frontend.ParentPaymentOCRTool(data).Render(ctx, w); err != nil {
		HttpError(w, err.Error(), http.StatusInternalServerError)
	}
}

func handleParentPaymentOCRToolScan(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodPost) {
		return
	}
	writeHTML(w)

	if err := r.ParseMultipartForm(maxDocumentBytes); err != nil {
		renderParentPaymentOCRToolScan(w, r, parentPaymentScanResult{
			OCRFailed: true,
			OCRMsg:    "Upload failed or file is too large",
		})
		return
	}

	file, header, err := r.FormFile("image")
	if err != nil {
		renderParentPaymentOCRToolScan(w, r, parentPaymentScanResult{
			OCRFailed: true,
			OCRMsg:    "Please choose an image to upload",
		})
		return
	}
	defer file.Close()

	imageBytes, err := io.ReadAll(file)
	if err != nil {
		renderParentPaymentOCRToolScan(w, r, parentPaymentScanResult{
			OCRFailed: true,
			OCRMsg:    "Failed to read uploaded image",
		})
		return
	}

	reader := bytes.NewReader(imageBytes)
	ext, err := validateDocumentUpload(reader, header.Filename, int64(len(imageBytes)))
	if err != nil {
		renderParentPaymentOCRToolScan(w, r, parentPaymentScanResult{
			OCRFailed: true,
			OCRMsg:    userFacingUploadError(err),
		})
		return
	}

	scan := scanParentPaymentImage(r.Context(), imageBytes, ext)
	renderParentPaymentOCRToolScan(w, r, scan)
}

func displayOCROtherDetails(details string) string {
	details = strings.TrimSpace(details)
	if details == "" {
		return constants.DisplayNotSet
	}
	return details
}

func renderParentPaymentOCRToolScan(w http.ResponseWriter, r *http.Request, scan parentPaymentScanResult) {
	data := buildParentPaymentOCRToolScanData(scan)
	if err := frontend.ParentPaymentOCRToolScanResults(data).Render(r.Context(), w); err != nil {
		HttpError(w, err.Error(), http.StatusInternalServerError)
	}
}
