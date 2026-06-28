package gateways

import (
	"time"

	pasteEnums "paste-bin-go/src/paste/domain/enums"
)

type PasteStorageGateway interface {
	Upload(id string, text string) (string, error)
	GetSignedUploadUrl(id string, expiration time.Duration) (uploadUrl string, uploadFields map[string]string, objectUrl string, err error)
	UpdateObjectTags(objectUrl string, expirationType pasteEnums.EXPIRATION_TYPE) error
}
