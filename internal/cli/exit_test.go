package cli

import (
	"errors"
	"testing"

	"codemagic/internal/codemagic"
)

func TestResolveExitCode(t *testing.T) {
	if got := ResolveExitCode(nil); got != ExitSuccess {
		t.Fatalf("expected ExitSuccess, got %d", got)
	}

	authErr := &codemagic.APIError{StatusCode: 401}
	if got := ResolveExitCode(authErr); got != ExitAuth {
		t.Fatalf("expected ExitAuth, got %d", got)
	}

	notFoundErr := &codemagic.APIError{StatusCode: 404}
	if got := ResolveExitCode(notFoundErr); got != ExitNotFound {
		t.Fatalf("expected ExitNotFound, got %d", got)
	}

	timeoutErr := WithExitCode(ExitTimeout, errors.New("timeout"))
	if got := ResolveExitCode(timeoutErr); got != ExitTimeout {
		t.Fatalf("expected ExitTimeout, got %d", got)
	}
}
