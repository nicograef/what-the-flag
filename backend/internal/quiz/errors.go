package quiz

import "errors"

// Errors the core returns; the HTTP adapter maps each to a status and code.
var (
	ErrInvalidName        = errors.New("quiz: invalid name")
	ErrRunNotFound        = errors.New("quiz: run not found")
	ErrNotCurrentQuestion = errors.New("quiz: not the current question")
	ErrInvalidOption      = errors.New("quiz: option outside 0..3")
	ErrShareNotFound      = errors.New("quiz: share not found")
)
