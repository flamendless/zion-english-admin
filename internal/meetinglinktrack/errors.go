package meetinglinktrack

import "errors"

var (
	ErrInvalidProvider        = errors.New("[MEETING LINK] invalid provider")
	ErrInvalidAction          = errors.New("[MEETING LINK] invalid action")
	ErrGoogleCalendarClick    = errors.New("[MEETING LINK] google calendar only supports open")
	ErrScheduledClassNotFound = errors.New("[MEETING LINK] scheduled class not found")
	ErrForbidden              = errors.New("[MEETING LINK] not allowed for this class")
)
