package frontend

type ParentPaymentOCRToolData struct {
	TesseractInstalled             bool
	TesseractLanguages             string
	ShowReceiveWizard              bool
	CanOpenReceivePayments         bool
	ReceivePaymentsWizard          ReceivePaymentsWizardData
	ReceivePaymentsDisabledTooltip string
	HasActivePayrollSession        bool
}

type ParentPaymentOCRToolEntryRow struct {
	TxDateTime    string
	LegalName     string
	Amount        string
	OtherDetails  string
	CompleteLabel string
	RawLine       string
}

type ParentPaymentOCRToolScanData struct {
	OCRFailed bool
	ErrorMsg  string
	RawText   string
	Rows      []ParentPaymentOCRToolEntryRow
}

func parentPaymentOCRToolScanToStep2(data ParentPaymentOCRToolScanData) ParentPaymentOCRStep2Data {
	out := ParentPaymentOCRStep2Data{
		OCRFailed: data.OCRFailed,
		ErrorMsg:  data.ErrorMsg,
		RawText:   data.RawText,
	}
	for _, row := range data.Rows {
		stepRow := ParentPaymentOCRStep2Row{
			TxDateTime:   row.TxDateTime,
			LegalName:    row.LegalName,
			Amount:       row.Amount,
			OtherDetails: row.OtherDetails,
			Complete:     row.CompleteLabel,
			RawLine:      row.RawLine,
		}
		if row.CompleteLabel == "Yes" {
			out.Parsed = append(out.Parsed, stepRow)
		} else {
			out.Errors = append(out.Errors, stepRow)
		}
	}
	return out
}
