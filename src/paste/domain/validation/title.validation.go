package validation

import "paste-bin-go/src/shared/domain/notification"

type TitleValidation struct {
	steps []Step
}

func (v TitleValidation) Validate(title string, n *notification.Notification) {
	for _, step := range v.steps {
		if !step.verify(title) {
			n.AddError(step.message)
		}
	}
}

var Title = TitleValidation{
	steps: []Step{
		{verify: func(title string) bool { return len(title) > 0 }, message: "invalid Title: must not be empty"},
		{verify: func(title string) bool { return len(title) <= 100 }, message: "invalid Title: must be less than 100 characters long"},
	},
}
