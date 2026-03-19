package cmdutil

import (
	"errors"
	"fmt"
)

// SilentError signals the command to exit with code 1 but print nothing.
var SilentError = errors.New("SilentError")

// FlagErrorf wraps a flag-related error so Cobra prints usage.
func FlagErrorf(format string, args ...interface{}) error {
	return &FlagError{Err: fmt.Errorf(format, args...)}
}

type FlagError struct {
	Err error
}

func (e *FlagError) Error() string { return e.Err.Error() }
func (e *FlagError) Unwrap() error { return e.Err }

// AuthError indicates missing or invalid auth.
type AuthError struct {
	Message string
}

func (e *AuthError) Error() string { return e.Message }
