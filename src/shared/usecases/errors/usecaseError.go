package errors

type Code int

const (
	Conflict     Code = iota
	NotFound     Code = iota
	Unauthorized Code = iota
	Validation   Code = iota
)

type UseCaseError struct {
	Code    Code
	Message string
}

func (e *UseCaseError) Error() string {
	return e.Message
}

func New(code Code, message string) *UseCaseError {
	return &UseCaseError{Code: code, Message: message}
}
