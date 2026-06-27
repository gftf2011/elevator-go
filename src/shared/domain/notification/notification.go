package notification

import (
	"errors"
	"strings"
)

type Notification struct {
	messages []string
}

func (n *Notification) AddError(message string) {
	n.messages = append(n.messages, message)
}

func (n *Notification) HasErrors() bool {
	return len(n.messages) > 0
}

func (n *Notification) ClearErrors() {
	n.messages = n.messages[:0]
}

func (n *Notification) Error() error {
	return errors.New(strings.Join(n.messages, "; "))
}
