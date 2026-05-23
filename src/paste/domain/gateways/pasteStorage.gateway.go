package gateways

type PasteStorageGateway interface {
	Upload(id string, text string) (string, error)
}
