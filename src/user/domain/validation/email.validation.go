package validation

import (
	"regexp"

	"paste-bin-go/src/shared/domain/notification"
)

var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

type EmailValidation struct {
	steps []Step
}

func (v EmailValidation) Validate(email string, n *notification.Notification) {
	for _, step := range v.steps {
		if !step.verify(email) {
			n.AddError(step.message)
		}
	}
}

var Email = EmailValidation{
	steps: []Step{
		{verify: func(e string) bool { return len(e) > 0 }, message: "invalid email: must not be empty"},
		{verify: func(e string) bool { return emailRegex.MatchString(e) }, message: "invalid email: must be a valid email address"},
		{verify: func(e string) bool { return len(e) <= 254 }, message: "invalid email: must be at most 254 characters"},
	},
}
