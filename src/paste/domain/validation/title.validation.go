package validation

type TitleValidation struct {
	steps []Step
}

func (v TitleValidation) Validate(title string) bool {
	for _, step := range v.steps {
		if !step.Verify(title) {
			return false
		}
	}
	return true
}

var Title = TitleValidation{
	steps: []Step{
		{verify: func(title string) bool { return len(title) > 0 }},
		{verify: func(title string) bool { return len(title) <= 100 }},
	},
}
