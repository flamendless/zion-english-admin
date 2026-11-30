package frontend

import "zion-english/internal/constants"

type ReceivePaymentsWizardData struct {
	SessionID              string
	ImportID               string
	HasImport              bool
	TesseractInstalled     bool
	TesseractLanguages     string
	ReceivePaymentsStatus  constants.PayrollReceivePaymentsStatus
	CanOpenReceivePayments bool
	Step2                  ParentPaymentOCRStep2Data
	Step3                  ReceivePaymentsStep3Data
}

type ReceivePaymentsStep3Data struct {
	SessionID     string
	ImportID      string
	AllResolved   bool
	CurrentRow    int
	TotalRows     int
	HasActiveCard bool
	ActiveCard    ReceivePaymentsConfirmCard
	ConfirmedRows []ReceivePaymentsReviewRow
}

type ReceivePaymentsReviewRow struct {
	TxDateTime    string
	LegalName     string
	Amount        string
	OtherDetails  string
	StudentName   string
	StudentNumber string
	StudentLegal  string
	Avatar        AvatarProps
}

type ReceivePaymentsStudentSearchItem struct {
	ID     int64
	Name   string
	Avatar AvatarProps
}

type ReceivePaymentsConfirmCard struct {
	RowID          string
	TxDateTime     string
	LegalName      string
	Amount         string
	OtherDetails   string
	StudentID      string
	StudentName    string
	StudentNumber  string
	StudentLegal   string
	Avatar         AvatarProps
	Confirmed      bool
}