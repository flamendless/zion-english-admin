package frontend

type ParentPaymentOCRUploadFormParams struct {
	FormID        string
	PostURL       string
	TargetID      string
	Include       string
	InputID       string
	ZoneID        string
	FilenameID    string
	SubmitID      string
	SubmitLabel   string
	FieldHint     string
	AllowMultiple bool
}

type ParentPaymentOCRStep2Row struct {
	TxDateTime   string
	LegalName    string
	Amount       string
	OtherDetails string
	Complete     string
	RawLine      string
}

type ParentPaymentOCRStep2Data struct {
	OCRFailed bool
	ErrorMsg  string
	RawText   string
	Errors    []ParentPaymentOCRStep2Row
	Parsed    []ParentPaymentOCRStep2Row
}
