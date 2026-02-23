package cli

import (
	"errors"
	"fmt"

	"codemagic/internal/codemagic"
)

const (
	ExitSuccess = 0
	ExitGeneric = 1
	ExitAuth    = 2
	ExitNotFound = 3
	ExitTimeout = 4
)

type ExitError struct {
	Code int
	Err  error
}

func (e *ExitError) Error() string {
	if e.Err == nil {
		return fmt.Sprintf("exit code %d", e.Code)
	}
	return e.Err.Error()
}

func (e *ExitError) Unwrap() error {
	return e.Err
}

func WithExitCode(code int, err error) error {
	if err == nil {
		return nil
	}
	return &ExitError{Code: code, Err: err}
}

func ResolveExitCode(err error) int {
	if err == nil {
		return ExitSuccess
	}

	var exitErr *ExitError
	if errors.As(err, &exitErr) {
		return exitErr.Code
	}

	var apiErr *codemagic.APIError
	if errors.As(err, &apiErr) {
		if apiErr.IsAuthError() {
			return ExitAuth
		}
		if apiErr.IsNotFound() {
			return ExitNotFound
		}
	}

	return ExitGeneric
}
