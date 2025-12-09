package exceptions

// Custom REST exceptions

type RESTError interface {
	error
	Status() int
}

type RESTBaseError struct {
	Message    string
	StatusCode int
}

func (e *RESTBaseError) Error() string { return e.Message }
func (e *RESTBaseError) Status() int   { return e.StatusCode }

type EntityNotFoundError struct {
	RESTBaseError
}

func NewEntityNotFoundError(msg ...string) *EntityNotFoundError {
	message := "Entity Not Found."

	if len(msg) > 0 && msg[0] != "" {
		message = msg[0]
	}

	return &EntityNotFoundError{
		RESTBaseError: RESTBaseError{
			Message:    message,
			StatusCode: 404,
		},
	}
}

type ServerError struct {
	RESTBaseError
}

func NewServerError(msg ...string) *ServerError {
	message := "Internal Server Error."

	if len(msg) > 0 && msg[0] != "" {
		message = msg[0]
	}

	return &ServerError{
		RESTBaseError: RESTBaseError{
			Message:    message,
			StatusCode: 404,
		},
	}
}
