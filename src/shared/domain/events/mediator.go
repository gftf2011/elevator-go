package events

type EventMediator interface {
	Subscribe(eventName string, handler EventHandler)
	Publish(event Event)
}
