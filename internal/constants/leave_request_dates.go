package constants

import (
	"errors"
	"strings"
	"time"
)

// LeaveRequestStartBlockedWithinDays blocks start dates on or before today plus this many
// calendar days in PHT (inclusive of today). Earliest allowed start is today + this value + 1.
const LeaveRequestStartBlockedWithinDays = 3

var (
	ErrLeaveRequestInvalidToday = errors.New("invalid today date")
	ErrLeaveRequestInvalidStart = errors.New("invalid start date")
	ErrLeaveRequestInvalidEnd   = errors.New("invalid end date")
	ErrLeaveRequestEndBeforeStart = errors.New("end date before start date")
)

func parseDatePHT(value string) (time.Time, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return time.Time{}, errors.New("empty date")
	}
	t, err := time.ParseInLocation(DateLayout, value, LocationPHT)
	if err != nil {
		return time.Time{}, err
	}
	return t, nil
}

func EarliestLeaveRequestStartDatePHT(today string) (string, error) {
	t, err := parseDatePHT(today)
	if err != nil {
		return "", ErrLeaveRequestInvalidToday
	}
	earliest := t.AddDate(0, 0, LeaveRequestStartBlockedWithinDays+1)
	return earliest.Format(DateLayout), nil
}

func LeaveRequestStartDateAllowed(today, start string) bool {
	earliest, err := EarliestLeaveRequestStartDatePHT(today)
	if err != nil {
		return false
	}
	startNorm := strings.TrimSpace(start)
	return startNorm >= earliest
}

func LeaveDateRangesOverlap(startA, endA, startB, endB string) bool {
	startA = strings.TrimSpace(startA)
	endA = strings.TrimSpace(endA)
	startB = strings.TrimSpace(startB)
	endB = strings.TrimSpace(endB)
	if startA == "" || endA == "" || startB == "" || endB == "" {
		return false
	}
	return startA <= endB && endA >= startB
}

func LeaveRequestInclusiveDays(start, end string) (int, error) {
	startT, err := parseDatePHT(start)
	if err != nil {
		return 0, ErrLeaveRequestInvalidStart
	}
	endT, err := parseDatePHT(end)
	if err != nil {
		return 0, ErrLeaveRequestInvalidEnd
	}
	if endT.Before(startT) {
		return 0, ErrLeaveRequestEndBeforeStart
	}
	days := 0
	for d := startT; !d.After(endT); d = d.AddDate(0, 0, 1) {
		days++
	}
	return days, nil
}