package events

import (
	"time"

	pasteEnums "paste-bin-go/src/paste/domain/enums"
)

type PasteCreatedEvent struct {
	Name           string
	ID             string
	ExpirationType pasteEnums.EXPIRATION_TYPE
	ExpiresAt      *time.Time
}

func (e PasteCreatedEvent) GetEventName() string {
	return e.Name
}

func NewPasteCreatedEvent(id string, expirationType pasteEnums.EXPIRATION_TYPE, createdAt time.Time) *PasteCreatedEvent {
	var expiresAt *time.Time

	switch expirationType {
	case pasteEnums.NEVER, pasteEnums.BURN_AFTER_READ:
		// expiresAt remains nil
	default:
		var duration time.Duration
		switch expirationType {
		case pasteEnums.TEN_MINUTES:
			duration = 10 * time.Minute
		case pasteEnums.ONE_HOUR:
			duration = time.Hour
		case pasteEnums.ONE_DAY:
			duration = 24 * time.Hour
		case pasteEnums.ONE_WEEK:
			duration = 7 * 24 * time.Hour
		case pasteEnums.TWO_WEEKS:
			duration = 14 * 24 * time.Hour
		case pasteEnums.ONE_MONTH:
			duration = 30 * 24 * time.Hour
		case pasteEnums.TWO_MONTHS:
			duration = 60 * 24 * time.Hour
		case pasteEnums.SIX_MONTHS:
			duration = 180 * 24 * time.Hour
		case pasteEnums.ONE_YEAR:
			duration = 365 * 24 * time.Hour
		}
		t := createdAt.Add(duration)
		expiresAt = &t
	}

	return &PasteCreatedEvent{
		Name:           "paste.created",
		ID:             id,
		ExpirationType: expirationType,
		ExpiresAt:      expiresAt,
	}
}
