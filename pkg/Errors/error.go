package Errors

type Error struct {
	Message    string
	Statuscode int
}

func Newerror(Msg string, Status int) *Error {
	return &Error{
		Message:    Msg,
		Statuscode: Status,
	}
}
