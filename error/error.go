package error

type error interface {
	Error() string
}

type MliteErrorValue struct {
	Message string
}

func (e *MliteErrorValue) Error() string {
	return e.Message
}
