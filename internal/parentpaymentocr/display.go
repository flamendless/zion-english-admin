package parentpaymentocr

import "strings"

// DisplayRow is a parent payment line prepared for UI or DB staging.
type DisplayRow struct {
	TxDateTime   string
	LegalName    string
	Amount       float64
	HasAmount    bool
	OtherDetails string
	RawLine      string
	Complete     bool
	IsError      bool
}

func EntryIsError(entry PaymentOCREntry) bool {
	if entry.ScanFailed {
		return true
	}
	return !entry.Complete()
}

func MapEntryToDisplayRow(entry PaymentOCREntry) DisplayRow {
	row := DisplayRow{
		TxDateTime:   strings.TrimSpace(entry.TxDateTime),
		OtherDetails: strings.TrimSpace(entry.OtherDetails),
		RawLine:      entry.RawLine,
		IsError:      EntryIsError(entry),
		Complete:     entry.Complete(),
	}
	if entry.HasName {
		row.LegalName = strings.TrimSpace(entry.LegalName)
	}
	if entry.HasAmount && entry.Amount > 0 {
		row.Amount = entry.Amount
		row.HasAmount = true
	}
	return row
}

func SplitDisplayRows(entries []PaymentOCREntry) (parsed, errors []DisplayRow) {
	for _, entry := range entries {
		row := MapEntryToDisplayRow(entry)
		if row.IsError {
			errors = append(errors, row)
		} else {
			parsed = append(parsed, row)
		}
	}
	return parsed, errors
}