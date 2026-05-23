package validation

import (
	"regexp"

	"paste-bin-go/src/shared/domain/notification"
)

var base62Regex = regexp.MustCompile(`^[0-9A-Za-z]+$`)

type Step struct {
	verify  func(value string) bool
	message string
}

type IdValidation struct {
	steps []Step
}

func (v IdValidation) Validate(id string, n *notification.Notification) {
	for _, step := range v.steps {
		if !step.verify(id) {
			n.AddError(step.message)
		}
	}
}

var Id = IdValidation{
	steps: []Step{
		{verify: func(id string) bool { return base62Regex.MatchString(id) }, message: "invalid id: must be base62 characters"},
		{verify: func(id string) bool { return len(id) == 8 }, message: "invalid id: must be 8 characters long"},
	},
}
