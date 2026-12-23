package frontend

import (
	"strings"

	"zion-english/internal/constants"
	"zion-english/internal/utils"
)

type EarningsCutoffRow struct {
	TeacherID     string
	TeacherName   string
	TeacherAvatar AvatarProps
	MonthLabel    string
	CutoffKind    EarningsCutoffKind
	PeriodLabel   string
	Earnings      []CurrencyTotal
	Conducted     int64
}

func earningsCutoffColspan(showTeacherColumn bool) string {
	if showTeacherColumn {
		return "6"
	}
	return "5"
}

func (r EarningsCutoffRow) EarningsHTML() string {
	if len(r.Earnings) == 0 {
		return constants.DisplayNotSet
	}
	parts := make([]string, 0, len(r.Earnings))
	for _, item := range r.Earnings {
		parts = append(parts, utils.FormatCurrency(item.Total, item.Currency))
	}
	return strings.Join(parts, "<br>")
}
