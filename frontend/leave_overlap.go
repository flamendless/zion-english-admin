package frontend

import "encoding/json"

type LeaveOverlapRange struct {
	StartDate string `json:"startDate"`
	EndDate   string `json:"endDate"`
}

func LeaveActiveRangesJSON(ranges []LeaveOverlapRange) string {
	if len(ranges) == 0 {
		return "[]"
	}
	b, err := json.Marshal(ranges)
	if err != nil {
		return "[]"
	}
	return string(b)
}