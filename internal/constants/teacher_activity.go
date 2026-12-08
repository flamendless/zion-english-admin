package constants

type TeacherActivityEventType string

const (
	TeacherActivityEventTypePageView TeacherActivityEventType = "page_view"
	TeacherActivityEventTypeClick    TeacherActivityEventType = "click"
)

func (t TeacherActivityEventType) String() string {
	return string(t)
}

func (t TeacherActivityEventType) Label() string {
	switch t {
	case TeacherActivityEventTypePageView:
		return "Page view"
	case TeacherActivityEventTypeClick:
		return "Click"
	default:
		return string(t)
	}
}

func ValidTeacherActivityEventType(v string) bool {
	switch TeacherActivityEventType(v) {
	case TeacherActivityEventTypePageView, TeacherActivityEventTypeClick:
		return true
	default:
		return false
	}
}

type TeacherActivityElementKind string

const (
	TeacherActivityElementKindIconAction TeacherActivityElementKind = "icon_action"
	TeacherActivityElementKindNav        TeacherActivityElementKind = "nav"
	TeacherActivityElementKindButton     TeacherActivityElementKind = "button"
	TeacherActivityElementKindLink       TeacherActivityElementKind = "link"
)

func (k TeacherActivityElementKind) String() string {
	return string(k)
}

func (k TeacherActivityElementKind) Label() string {
	switch k {
	case TeacherActivityElementKindIconAction:
		return "Icon action"
	case TeacherActivityElementKindNav:
		return "Navigation"
	case TeacherActivityElementKindButton:
		return "Button"
	case TeacherActivityElementKindLink:
		return "Link"
	default:
		return string(k)
	}
}

func ValidTeacherActivityElementKind(v string) bool {
	if v == "" {
		return true
	}
	switch TeacherActivityElementKind(v) {
	case TeacherActivityElementKindIconAction,
		TeacherActivityElementKindNav,
		TeacherActivityElementKindButton,
		TeacherActivityElementKindLink:
		return true
	default:
		return false
	}
}
