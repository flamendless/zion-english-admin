package frontend

import (
	"fmt"
	"strings"

	"zion-english/internal/constants"
	"zion-english/internal/utils"
)

type ReportAllTeachersRow struct {
	TeacherID        string
	TeacherName      string
	TeacherAvatar    AvatarProps
	ConductedClasses int64
	CancelledClasses int64
	TotalClasses     int64
	Earnings         []ReportEarningData
}

type ReportAllTeachersData struct {
	CutoffLabel string
	Rows        []ReportAllTeachersRow
	EmptyMsg    string
}

func (r ReportAllTeachersRow) ClassesLabel() string {
	return fmt.Sprintf("%d", r.TotalClasses)
}

func (r ReportAllTeachersRow) EarningsHTML() string {
	if len(r.Earnings) == 0 {
		return constants.DisplayNotSet
	}
	parts := make([]string, 0, len(r.Earnings))
	for _, item := range r.Earnings {
		parts = append(parts, utils.FormatCurrency(item.Total, item.Currency))
	}
	return strings.Join(parts, "<br>")
}
