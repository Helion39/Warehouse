package errors

import "errors"

var (
	ErrUnauthorized = errors.New("unauthorized access")
	ErrNotFound     = errors.New("resource not found")
	ErrBadRequest   = errors.New("bad request")
)
