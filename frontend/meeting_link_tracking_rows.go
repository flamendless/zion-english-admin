package frontend

import "zion-english/internal/constants"

type MeetingLinkTrackingItem struct {
	ID               string
	TeacherID        string
	TeacherName      string
	TeacherAvatar    AvatarProps
	StudentName      string
	StudentNumber    string
	ScheduledClassID string
	ClassWhenLabel   string
	Provider         constants.MeetingLinkProvider
	Action           constants.MeetingLinkAction
	ClickedAtLabel   string
}

type MeetingLinkTrackingData struct {
	Items      []MeetingLinkTrackingItem
	TeacherID  int64
	Provider   constants.MeetingLinkProvider
	Action     constants.MeetingLinkAction
	StartDate  string
	EndDate    string
	Pagination PaginationData
	PrevURL    string
	NextURL    string
	FilterURL  string
}

func MeetingLinkProviderFilterOptions() []struct {
	Value string
	Label string
} {
	return []struct {
		Value string
		Label string
	}{
		{"", "All providers"},
		{string(constants.MeetingLinkProviderZoom), constants.MeetingLinkProviderZoom.Label()},
		{string(constants.MeetingLinkProviderGoogleCalendar), constants.MeetingLinkProviderGoogleCalendar.Label()},
	}
}

func MeetingLinkActionFilterOptions() []struct {
	Value string
	Label string
} {
	return []struct {
		Value string
		Label string
	}{
		{"", "All actions"},
		{string(constants.MeetingLinkActionClick), constants.MeetingLinkActionClick.Label()},
		{string(constants.MeetingLinkActionOpen), constants.MeetingLinkActionOpen.Label()},
	}
}

func MeetingLinkProviderPillTone(p constants.MeetingLinkProvider) PillTone {
	switch p {
	case constants.MeetingLinkProviderZoom:
		return PillToneInfo
	case constants.MeetingLinkProviderGoogleCalendar:
		return PillTonePrimary
	default:
		return PillToneNeutral
	}
}

func MeetingLinkActionPillTone(a constants.MeetingLinkAction) PillTone {
	switch a {
	case constants.MeetingLinkActionOpen:
		return PillToneSuccess
	case constants.MeetingLinkActionClick:
		return PillToneWarning
	default:
		return PillToneNeutral
	}
}
