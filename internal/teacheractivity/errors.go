package teacheractivity

import "errors"

var (
	ErrBatchTooLarge      = errors.New("[TEACHER ACTIVITY] too many events in batch")
	ErrInvalidEventType   = errors.New("[TEACHER ACTIVITY] invalid event type")
	ErrInvalidElementKind = errors.New("[TEACHER ACTIVITY] invalid element kind")
	ErrPagePathRequired   = errors.New("[TEACHER ACTIVITY] page path is required")
	ErrLabelRequired      = errors.New("[TEACHER ACTIVITY] label is required")
	ErrFieldTooLong       = errors.New("[TEACHER ACTIVITY] field value too long")
	ErrMetadataTooLarge   = errors.New("[TEACHER ACTIVITY] metadata too large")
)
