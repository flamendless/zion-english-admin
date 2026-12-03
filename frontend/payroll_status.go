package frontend

import (
	"strconv"

	"zion-english/internal/constants"
)

func PayrollTeacherStatusPillTone(status constants.PayrollTeacherStatus) PillTone {
	switch status {
	case constants.PayrollTeacherStatusAccomplishDailyLogs:
		return PillToneWarning
	case constants.PayrollTeacherStatusDoneDailyLogs:
		return PillToneInfo
	case constants.PayrollTeacherStatusAudited:
		return PillTonePrimary
	case constants.PayrollTeacherStatusSentSalary:
		return PillToneWarning
	case constants.PayrollTeacherStatusSalaryReceived:
		return PillToneSuccess
	case constants.PayrollTeacherStatusSkip:
		return PillToneNeutral
	default:
		return PillToneNeutral
	}
}

func PayrollTeacherStatusLabel(status constants.PayrollTeacherStatus) string {
	if status.Step() == 0 {
		return status.Label()
	}
	return "Step " + strconv.Itoa(status.Step()) + " · " + status.Label()
}

func PayrollTeacherStatusDescription(status constants.PayrollTeacherStatus) string {
	switch status {
	case constants.PayrollTeacherStatusAccomplishDailyLogs:
		return "The teacher must confirm their daily logs are complete."
	case constants.PayrollTeacherStatusDoneDailyLogs:
		return "An admin must audit and confirm."
	case constants.PayrollTeacherStatusAudited:
		return "An admin must send payment."
	case constants.PayrollTeacherStatusSentSalary:
		return "The teacher must confirm receipt of payment."
	case constants.PayrollTeacherStatusSalaryReceived:
		return "The teacher confirmed receipt of payment."
	default:
		return ""
	}
}

func PayrollSessionStatusPillTone(status constants.PayrollSessionStatus) PillTone {
	switch status {
	case constants.PayrollSessionStatusActive:
		return PillToneWarning
	case constants.PayrollSessionStatusFinished:
		return PillToneSuccess
	default:
		return PillToneNeutral
	}
}

var PayrollTeacherStatusOptions = func() []StatusOption {
	opts := make([]StatusOption, 0, len(constants.PayrollTeacherStatuses))
	for _, status := range constants.PayrollTeacherStatuses {
		opts = append(opts, StatusOption{
			Value: string(status),
			Label: status.Label(),
		})
	}
	return opts
}()
