package constants

type MeetingLinkAction string

const (
	MeetingLinkActionClick MeetingLinkAction = "click"
	MeetingLinkActionOpen  MeetingLinkAction = "open"
)

func (a MeetingLinkAction) String() string {
	return string(a)
}

func (a MeetingLinkAction) Label() string {
	switch a {
	case MeetingLinkActionClick:
		return "Click"
	case MeetingLinkActionOpen:
		return "Open"
	default:
		return string(a)
	}
}

func ValidMeetingLinkAction(v string) bool {
	switch MeetingLinkAction(v) {
	case MeetingLinkActionClick, MeetingLinkActionOpen:
		return true
	default:
		return false
	}
}
