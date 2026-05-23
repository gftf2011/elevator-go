package validation

import "regexp"

var uuidRegex = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

type UserIdValidation struct {
	steps []Step
}

func (v UserIdValidation) Validate(userId string) bool {
	for _, step := range v.steps {
		if !step.Verify(userId) {
			return false
		}
	}
	return true
}

var UserId = UserIdValidation{
	steps: []Step{
		{verify: func(userId string) bool { return uuidRegex.MatchString(userId) }},
	},
}
