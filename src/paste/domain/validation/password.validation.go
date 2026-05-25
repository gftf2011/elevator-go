package validation

import (
	"regexp"

	"paste-bin-go/src/shared/domain/notification"
)

var (
	hasUppercase   = regexp.MustCompile(`[A-Z]`)
	hasLowercase   = regexp.MustCompile(`[a-z]`)
	hasDigit       = regexp.MustCompile(`[0-9]`)
	hasSpecialChar = regexp.MustCompile(`[^a-zA-Z0-9]`)
)

type PasswordValidation struct {
	steps []Step
}

func (v PasswordValidation) Validate(password string, n *notification.Notification) {
	for _, step := range v.steps {
		if !step.verify(password) {
			n.AddError(step.message)
		}
	}
}

var Password = PasswordValidation{
	steps: []Step{
		{verify: func(p string) bool { return len(p) >= 8 }, message: "invalid password: must be at least 8 characters"},
		{verify: func(p string) bool { return len(p) <= 40 }, message: "invalid password: must be at most 40 characters"},
		{verify: func(p string) bool { return hasUppercase.MatchString(p) }, message: "invalid password: must contain at least one uppercase letter"},
		{verify: func(p string) bool { return hasLowercase.MatchString(p) }, message: "invalid password: must contain at least one lowercase letter"},
		{verify: func(p string) bool { return hasDigit.MatchString(p) }, message: "invalid password: must contain at least one number"},
		{verify: func(p string) bool { return hasSpecialChar.MatchString(p) }, message: "invalid password: must contain at least one special character"},
	},
}
