package validation

import (
	"regexp"

	"paste-bin-go/src/shared/domain/notification"
)

var uuidRegex = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

type UserIdValidation struct {
	steps []step
}

func (v UserIdValidation) Validate(userId string, n *notification.Notification) {
	for _, step := range v.steps {
		if !step.verify(userId) {
			n.AddError(step.message)
		}
	}
}

var UserId = UserIdValidation{
	steps: []step{
		{verify: func(userId string) bool { return uuidRegex.MatchString(userId) }, message: "invalid userId: must be a valid UUID"},
	},
}
