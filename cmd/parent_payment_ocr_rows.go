package cmd

import (
	"zion-english/frontend"
	"zion-english/internal/constants"
	"zion-english/internal/parentpaymentocr"
)

func buildParentPaymentOCRStep2Data(scan parentPaymentScanResult) frontend.ParentPaymentOCRStep2Data {
	parsed, errors := parentpaymentocr.SplitDisplayRows(scan.Entries)
	data := frontend.ParentPaymentOCRStep2Data{
		OCRFailed: scan.OCRFailed,
		ErrorMsg:  scan.OCRMsg,
		RawText:   scan.RawText,
		Parsed:    make([]frontend.ParentPaymentOCRStep2Row, 0, len(parsed)),
		Errors:    make([]frontend.ParentPaymentOCRStep2Row, 0, len(errors)),
	}
	for _, row := range parsed {
		data.Parsed = append(data.Parsed, mapDisplayRowToStep2(row))
	}
	for _, row := range errors {
		data.Errors = append(data.Errors, mapDisplayRowToStep2(row))
	}
	return data
}

func buildParentPaymentOCRToolScanData(scan parentPaymentScanResult) frontend.ParentPaymentOCRToolScanData {
	step2 := buildParentPaymentOCRStep2Data(scan)
	rows := make([]frontend.ParentPaymentOCRToolEntryRow, 0, len(step2.Parsed)+len(step2.Errors))
	for _, r := range append(step2.Parsed, step2.Errors...) {
		rows = append(rows, frontend.ParentPaymentOCRToolEntryRow{
			TxDateTime:    r.TxDateTime,
			LegalName:     r.LegalName,
			Amount:        r.Amount,
			OtherDetails:  r.OtherDetails,
			CompleteLabel: r.Complete,
			RawLine:       r.RawLine,
		})
	}
	return frontend.ParentPaymentOCRToolScanData{
		OCRFailed: step2.OCRFailed,
		ErrorMsg:  step2.ErrorMsg,
		RawText:   step2.RawText,
		Rows:      rows,
	}
}

func mapDisplayRowToStep2(row parentpaymentocr.DisplayRow) frontend.ParentPaymentOCRStep2Row {
	out := frontend.ParentPaymentOCRStep2Row{
		RawLine: row.RawLine,
	}
	if row.TxDateTime != "" {
		out.TxDateTime = row.TxDateTime
	} else {
		out.TxDateTime = constants.DisplayNotSet
	}
	if row.LegalName != "" {
		out.LegalName = row.LegalName
	} else {
		out.LegalName = constants.DisplayNotSet
	}
	if row.HasAmount && row.Amount > 0 {
		out.Amount = formatParsedAmount(row.Amount, "")
	} else {
		out.Amount = constants.DisplayNotSet
	}
	out.OtherDetails = displayOCROtherDetails(row.OtherDetails)
	if row.Complete {
		out.Complete = "Yes"
	} else {
		out.Complete = "No"
	}
	return out
}