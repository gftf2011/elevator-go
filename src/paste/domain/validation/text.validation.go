package validation

type TextValidation struct {
	steps []Step
}

func (v TextValidation) Validate(text string) bool {
	for _, step := range v.steps {
		if !step.Verify(text) {
			return false
		}
	}
	return true
}

var Text = TextValidation{
	steps: []Step{
		{verify: func(title string) bool { return len(title) > 0 }},
		{verify: func(title string) bool { return len(title) <= 10000 }},
	},
}
