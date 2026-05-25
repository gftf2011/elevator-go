package validation

import (
	"regexp"

	"paste-bin-go/src/shared/domain/notification"
)

var uuidRegex = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

type Step struct {
	verify  func(value string) bool
	message string
}

type UuidValidation struct {
	steps []Step
}

func (v UuidValidation) Validate(id string, n *notification.Notification) {
	for _, step := range v.steps {
		if !step.verify(id) {
			n.AddError(step.message)
		}
	}
}

var Id = UuidValidation{
	steps: []Step{
		{verify: func(id string) bool { return uuidRegex.MatchString(id) }, message: "invalid id: must be a valid UUID"},
	},
}
