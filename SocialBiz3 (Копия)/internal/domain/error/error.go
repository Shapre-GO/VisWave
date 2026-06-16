package domain

type AppError struct {
	Message    string
	StatusCode int
}

func (e AppError) Error() string {
	return e.Message
}
func (e AppError) HTTPStatus() int {
	return e.StatusCode
}
