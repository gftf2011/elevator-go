package gateways

type PasteGateway interface {
	GetId() string
	SaveIds(ids []string) error
	GetCounter() (*string, error)
	SaveCounter(counter string) error
}
