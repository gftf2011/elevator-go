package gateways

import (
	"time"

	pasteEnums "paste-bin-go/src/paste/domain/enums"
)

type PasteStorageGateway interface {
	Upload(id string, text string) (string, error)
	GetSignedUploadUrl(id string, expiration time.Duration, expirationType pasteEnums.EXPIRATION_TYPE) (signedUrl string, objectUrl string, err error)
}
