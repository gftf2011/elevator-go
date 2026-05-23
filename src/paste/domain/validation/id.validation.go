package validation

import "regexp"

var base62Regex = regexp.MustCompile(`^[0-9A-Za-z]+$`)

type Step struct {
	verify func(id string) bool
}

func (s Step) Verify(id string) bool {
	return s.verify(id)
}

type IdValidation struct {
	steps []Step
}

func (v IdValidation) Validate(id string) bool {
	for _, step := range v.steps {
		if !step.Verify(id) {
			return false
		}
	}
	return true
}

var Id = IdValidation{
	steps: []Step{
		{verify: func(id string) bool { return base62Regex.MatchString(id) }},
		{verify: func(id string) bool { return len(id) == 8 }},
	},
}
