package cmd

import (
	"context"
	"sync"

	"zion-english/frontend"
	"zion-english/internal/database/queries"
	"zion-english/internal/utils"
)

var teachersOnLeaveTodayCache struct {
	sync.RWMutex
	date string
	ids  map[int64]struct{}
}

func invalidateTeachersOnLeaveTodayCache() {
	teachersOnLeaveTodayCache.Lock()
	defer teachersOnLeaveTodayCache.Unlock()
	teachersOnLeaveTodayCache.date = ""
	teachersOnLeaveTodayCache.ids = nil
}

func teachersOnLeaveTodaySet() map[int64]struct{} {
	today := utils.TodayPHT()

	teachersOnLeaveTodayCache.RLock()
	if teachersOnLeaveTodayCache.date == today && teachersOnLeaveTodayCache.ids != nil {
		ids := teachersOnLeaveTodayCache.ids
		teachersOnLeaveTodayCache.RUnlock()
		return ids
	}
	teachersOnLeaveTodayCache.RUnlock()

	teachersOnLeaveTodayCache.Lock()
	defer teachersOnLeaveTodayCache.Unlock()

	if teachersOnLeaveTodayCache.date == today && teachersOnLeaveTodayCache.ids != nil {
		return teachersOnLeaveTodayCache.ids
	}

	rows, err := dbRO.GetQueries().ListTeacherIDsOnApprovedLeaveOnDate(context.Background(), queries.ListTeacherIDsOnApprovedLeaveOnDateParams{
		StartDate: today,
		EndDate:   today,
	})
	set := make(map[int64]struct{})
	if err == nil {
		for _, id := range rows {
			set[id] = struct{}{}
		}
	}
	teachersOnLeaveTodayCache.date = today
	teachersOnLeaveTodayCache.ids = set
	return set
}

// teacherOnLeaveToday is true only when the teacher has approved time-off covering today (PHT).
func teacherOnLeaveToday(teacherID int64) bool {
	if teacherID == 0 {
		return false
	}
	set := teachersOnLeaveTodaySet()
	if set == nil {
		return false
	}
	_, ok := set[teacherID]
	return ok
}

func applyTeacherOnLeaveToday(teacherID int64, props frontend.AvatarProps) frontend.AvatarProps {
	if teacherOnLeaveToday(teacherID) {
		props.OnLeaveToday = true
	}
	return props
}