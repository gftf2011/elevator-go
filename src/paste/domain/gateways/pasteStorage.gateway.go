package gateways

import (
	"errors"
	"time"

	pasteEnums "paste-bin-go/src/paste/domain/enums"
)

var ErrSourceObjectNotFound = errors.New("source object not found")

type PasteStorageGateway interface {
	Upload(id string, text string) (string, error)
	GetSignedUploadUrl(id string, expiration time.Duration) (uploadUrl string, objectUrl string, err error)
	UpdateObjectTags(objectUrl string, expirationType pasteEnums.EXPIRATION_TYPE) error
	CloneObject(sourceUrl string, code string) (string, error)
	DeleteObject(objectUrl string) error
	GetSignedDownloadUrl(objectUrl string, expiration time.Duration) (string, error)
}
