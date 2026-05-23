package validation

import "paste-bin-go/src/shared/domain/notification"

type TextValidation struct {
	steps []Step
}

func (v TextValidation) Validate(text string, n *notification.Notification) {
	for _, step := range v.steps {
		if !step.verify(text) {
			n.AddError(step.message)
		}
	}
}

var Text = TextValidation{
	steps: []Step{
		{verify: func(text string) bool { return len(text) > 0 }, message: "invalid Text: must not be empty"},
		{verify: func(text string) bool { return len(text) <= 10000 }, message: "invalid Text: must be less than 10000 characters long"},
	},
}
