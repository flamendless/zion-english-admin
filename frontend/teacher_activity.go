package frontend

import "zion-english/internal/constants"

type TeacherActivityItem struct {
	ID             string
	TeacherID      string
	TeacherName    string
	TeacherAvatar  AvatarProps
	EventType      constants.TeacherActivityEventType
	PagePath       string
	ElementKind    constants.TeacherActivityElementKind
	Label          string
	TargetPath     string
	CreatedAtLabel string
}

type TeacherActivityData struct {
	Items            []TeacherActivityItem
	TeacherID        int64
	EventType        constants.TeacherActivityEventType
	PagePathQuery    string
	StartDate        string
	EndDate          string
	TotalEvents      int64
	DistinctTeachers int64
	PageViews        int64
	Clicks           int64
	ChartDataJSON    string
	Pagination       PaginationData
	PrevURL          string
	NextURL          string
	FilterURL        string
}

func TeacherActivityEventTypeFilterOptions() []struct {
	Value string
	Label string
} {
	return []struct {
		Value string
		Label string
	}{
		{"", "All types"},
		{string(constants.TeacherActivityEventTypePageView), constants.TeacherActivityEventTypePageView.Label()},
		{string(constants.TeacherActivityEventTypeClick), constants.TeacherActivityEventTypeClick.Label()},
	}
}

func TeacherActivityEventTypePillTone(t constants.TeacherActivityEventType) PillTone {
	switch t {
	case constants.TeacherActivityEventTypePageView:
		return PillToneInfo
	case constants.TeacherActivityEventTypeClick:
		return PillTonePrimary
	default:
		return PillToneNeutral
	}
}

func TeacherActivityElementKindPillTone(k constants.TeacherActivityElementKind) PillTone {
	switch k {
	case constants.TeacherActivityElementKindIconAction:
		return PillToneWarning
	case constants.TeacherActivityElementKindNav:
		return PillToneInfo
	case constants.TeacherActivityElementKindButton, constants.TeacherActivityElementKindLink:
		return PillToneNeutral
	default:
		return PillToneNeutral
	}
}
