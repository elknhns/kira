package engine

import "errors"

var ErrInvalidInput = errors.New("input simulasi tidak valid")

type invalidError struct{ msg string }

func (e invalidError) Error() string { return ErrInvalidInput.Error() + ": " + e.msg }
func (e invalidError) Unwrap() error { return ErrInvalidInput }

func invalid(msg string) error { return invalidError{msg} }
