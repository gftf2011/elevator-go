package validation

import (
	"regexp"

	"paste-bin-go/src/shared/domain/notification"
)

var base62Regex = regexp.MustCompile(`^[0-9A-Za-z]+$`)

type step struct {
	verify  func(value string) bool
	message string
}

type CodeValidation struct {
	steps []step
}

func (v CodeValidation) Validate(code string, n *notification.Notification) {
	for _, s := range v.steps {
		if !s.verify(code) {
			n.AddError(s.message)
		}
	}
}

var Code = CodeValidation{
	steps: []step{
		{verify: func(code string) bool { return base62Regex.MatchString(code) }, message: "invalid code: must be base62 characters"},
		{verify: func(code string) bool { return len(code) == 8 }, message: "invalid code: must be 8 characters long"},
	},
}
