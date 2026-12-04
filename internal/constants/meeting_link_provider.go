package constants

type MeetingLinkProvider string

const (
	MeetingLinkProviderZoom            MeetingLinkProvider = "zoom"
	MeetingLinkProviderGoogleCalendar  MeetingLinkProvider = "google_calendar"
)

func (p MeetingLinkProvider) String() string {
	return string(p)
}

func (p MeetingLinkProvider) Label() string {
	switch p {
	case MeetingLinkProviderZoom:
		return "Zoom"
	case MeetingLinkProviderGoogleCalendar:
		return "Google Calendar"
	default:
		return string(p)
	}
}

func ValidMeetingLinkProvider(v string) bool {
	switch MeetingLinkProvider(v) {
	case MeetingLinkProviderZoom, MeetingLinkProviderGoogleCalendar:
		return true
	default:
		return false
	}
}