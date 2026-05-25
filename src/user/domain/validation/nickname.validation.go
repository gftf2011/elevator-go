package validation

import (
	"regexp"

	"paste-bin-go/src/shared/domain/notification"
)

var alphanumericRegex = regexp.MustCompile(`^[0-9A-Za-z]+$`)

type NicknameValidation struct {
	steps []Step
}

func (v NicknameValidation) Validate(nickname string, n *notification.Notification) {
	for _, step := range v.steps {
		if !step.verify(nickname) {
			n.AddError(step.message)
		}
	}
}

var Nickname = NicknameValidation{
	steps: []Step{
		{verify: func(n string) bool { return len(n) >= 5 }, message: "invalid nickname: must be at least 5 characters"},
		{verify: func(n string) bool { return len(n) <= 40 }, message: "invalid nickname: must be at most 40 characters"},
		{verify: func(n string) bool { return alphanumericRegex.MatchString(n) }, message: "invalid nickname: must be alphanumeric"},
	},
}
