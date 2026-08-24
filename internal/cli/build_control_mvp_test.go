package cli

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestBuildsRunSendsDocumentedLegacyRequest(t *testing.T) {
	isolatedCLIEnv(t)
	var received map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/builds" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if got := r.Header.Get("x-auth-token"); got != "test-token" {
			t.Fatalf("x-auth-token = %q", got)
		}
		if err := json.NewDecoder(r.Body).Decode(&received); err != nil {
			t.Fatal(err)
		}
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"buildId":"build-new"}`))
	}))
	defer srv.Close()

	result := runTestCLI(t, apiArgs(srv.URL,
		"--json", "builds", "run",
		"--app", "app-1", "--workflow", "release", "--branch", "main",
		"--label", "release", "--label", "ios",
	)...)
	if result.code != ExitSuccess {
		t.Fatalf("builds run code = %d, err=%v, stderr=%s", result.code, result.err, result.stderr)
	}
	assertStartBuildRequest(t, received, "app-1", "release", "branch", "main", []string{"release", "ios"})
	response := decodeSingleJSON(t, result.stdout)
	if response["build_id"] != "build-new" {
		t.Fatalf("builds run JSON = %#v", response)
	}
}

func TestBuildsRunSupportsTagRef(t *testing.T) {
	isolatedCLIEnv(t)
	var received map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&received); err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write([]byte(`{"buildId":"build-tag"}`))
	}))
	defer srv.Close()

	result := runTestCLI(t, apiArgs(srv.URL,
		"builds", "run", "--app", "app-1", "--workflow", "release", "--tag", "v1.2.3",
	)...)
	if result.code != ExitSuccess {
		t.Fatalf("builds run code = %d, err=%v", result.code, result.err)
	}
	assertStartBuildRequest(t, received, "app-1", "release", "tag", "v1.2.3", nil)
	if !strings.Contains(result.stdout, "build-tag") {
		t.Fatalf("text output does not contain affected build ID: %q", result.stdout)
	}
}

func TestBuildsRunValidatesRequiredAndExclusiveRefsBeforeRequest(t *testing.T) {
	tests := []struct {
		name     string
		command  []string
		wantHint string
	}{
		{name: "missing app", command: []string{"builds", "run", "--workflow", "wf", "--branch", "main"}, wantHint: "app"},
		{name: "missing workflow", command: []string{"builds", "run", "--app", "app", "--branch", "main"}, wantHint: "workflow"},
		{name: "missing ref", command: []string{"builds", "run", "--app", "app", "--workflow", "wf"}, wantHint: "branch"},
		{name: "branch and tag", command: []string{"builds", "run", "--app", "app", "--workflow", "wf", "--branch", "main", "--tag", "v1"}, wantHint: "tag"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isolatedCLIEnv(t)
			var calls atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
			}))
			defer srv.Close()

			result := runTestCLI(t, apiArgs(srv.URL, tt.command...)...)
			if result.code != ExitGeneric {
				t.Fatalf("validation code = %d, want %d", result.code, ExitGeneric)
			}
			if calls.Load() != 0 {
				t.Fatalf("invalid command made %d HTTP requests", calls.Load())
			}
			if !strings.Contains(strings.ToLower(result.stderr), tt.wantHint) {
				t.Fatalf("validation error missing %q hint: %s", tt.wantHint, result.stderr)
			}
		})
	}
}

func TestBuildsRunWaitPollsV3AndReturnsFinalJSON(t *testing.T) {
	isolatedCLIEnv(t)
	var polls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/builds":
			_, _ = w.Write([]byte(`{"buildId":"build-new"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v3/builds/build-new":
			status := "building"
			if polls.Add(1) > 1 {
				status = "finished"
			}
			_, _ = fmt.Fprintf(w, `{"data":{"id":"build-new","app_id":"app-1","workflow":{"id":"release"},"status":%q,"index":1,"created_at":"2026-08-24T10:00:00Z"}}`, status)
		default:
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	}))
	defer srv.Close()

	result := runTestCLI(t, apiArgs(srv.URL,
		"--json", "builds", "run", "--app", "app-1", "--workflow", "release",
		"--branch", "main", "--wait", "--interval", "1ms", "--timeout", "100ms",
	)...)
	if result.code != ExitSuccess {
		t.Fatalf("builds run --wait code = %d, err=%v", result.code, result.err)
	}
	response := decodeSingleJSON(t, result.stdout)
	if response["build_id"] != "build-new" || response["status"] != "finished" {
		t.Fatalf("final JSON = %#v", response)
	}
	if !strings.Contains(result.stderr, "building") {
		t.Fatalf("wait progress missing from stderr: %q", result.stderr)
	}
}

func TestBuildsRetryDryRunReconstructsWithoutMutation(t *testing.T) {
	isolatedCLIEnv(t)
	var postCalls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			postCalls.Add(1)
			t.Fatalf("--dry-run must not send POST")
		}
		if r.URL.Path != "/api/v3/builds/build-old" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		_, _ = w.Write([]byte(`{"data":{"id":"build-old","app_id":"app-1","workflow":{"id":"release"},"status":"failed","branch":"main","tag":null,"labels":["release","ios"],"index":9,"created_at":"2026-08-24T10:00:00Z"}}`))
	}))
	defer srv.Close()

	result := runTestCLI(t, apiArgs(srv.URL, "--json", "builds", "retry", "build-old", "--dry-run")...)
	if result.code != ExitSuccess {
		t.Fatalf("builds retry --dry-run code = %d, err=%v", result.code, result.err)
	}
	if postCalls.Load() != 0 {
		t.Fatalf("POST calls = %d", postCalls.Load())
	}
	request := decodeSingleJSON(t, result.stdout)
	assertStartBuildRequest(t, request, "app-1", "release", "branch", "main", []string{"release", "ios"})
	if _, exists := request["environment"]; exists {
		t.Fatalf("retry guessed unrecoverable environment overrides: %#v", request)
	}
}

func TestBuildsRetryFetchesV3ThenStartsLegacyBuild(t *testing.T) {
	isolatedCLIEnv(t)
	var order []string
	var received map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		order = append(order, r.Method+" "+r.URL.Path)
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v3/builds/build-old":
			_, _ = w.Write([]byte(`{"data":{"id":"build-old","app_id":"app-1","workflow":{"id":"release"},"status":"failed","tag":"v1.2.3","labels":["release"],"index":9,"created_at":"2026-08-24T10:00:00Z"}}`))
		case r.Method == http.MethodPost && r.URL.Path == "/builds":
			if err := json.NewDecoder(r.Body).Decode(&received); err != nil {
				t.Fatal(err)
			}
			_, _ = w.Write([]byte(`{"buildId":"build-new"}`))
		default:
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	}))
	defer srv.Close()

	result := runTestCLI(t, apiArgs(srv.URL, "--json", "builds", "retry", "build-old")...)
	if result.code != ExitSuccess {
		t.Fatalf("builds retry code = %d, err=%v", result.code, result.err)
	}
	wantOrder := []string{"GET /api/v3/builds/build-old", "POST /builds"}
	if strings.Join(order, "|") != strings.Join(wantOrder, "|") {
		t.Fatalf("request order = %#v, want %#v", order, wantOrder)
	}
	assertStartBuildRequest(t, received, "app-1", "release", "tag", "v1.2.3", []string{"release"})
	if got := decodeSingleJSON(t, result.stdout)["build_id"]; got != "build-new" {
		t.Fatalf("retry build_id = %#v", got)
	}
}

func TestBuildsRetryWaitsForTheNewBuild(t *testing.T) {
	isolatedCLIEnv(t)
	var newBuildPolls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v3/builds/build-old":
			_, _ = w.Write([]byte(`{"data":{"id":"build-old","app_id":"app-1","workflow":{"id":"release"},"status":"failed","branch":"main","labels":[],"index":9,"created_at":"2026-08-24T10:00:00Z"}}`))
		case r.Method == http.MethodPost && r.URL.Path == "/builds":
			_, _ = w.Write([]byte(`{"buildId":"build-new"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v3/builds/build-new":
			status := "building"
			if newBuildPolls.Add(1) > 1 {
				status = "finished"
			}
			_, _ = fmt.Fprintf(w, `{"data":{"id":"build-new","app_id":"app-1","workflow":{"id":"release"},"status":%q,"index":10,"created_at":"2026-08-24T10:05:00Z"}}`, status)
		default:
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	}))
	defer srv.Close()

	result := runTestCLI(t, apiArgs(srv.URL,
		"--json", "builds", "retry", "build-old", "--wait", "--interval", "1ms", "--timeout", "100ms",
	)...)
	if result.code != ExitSuccess {
		t.Fatalf("builds retry --wait code = %d, err=%v", result.code, result.err)
	}
	response := decodeSingleJSON(t, result.stdout)
	if response["build_id"] != "build-new" || response["status"] != "finished" {
		t.Fatalf("retry --wait JSON = %#v", response)
	}
}

func TestBuildsRetryRefusesUnsafeReconstruction(t *testing.T) {
	tests := []struct {
		name      string
		buildData string
		wantHint  string
	}{
		{name: "missing workflow", buildData: `"app_id":"app-1","workflow":{},"branch":"main"`, wantHint: "workflow"},
		{name: "missing app", buildData: `"app_id":"","workflow":{"id":"wf"},"branch":"main"`, wantHint: "app"},
		{name: "missing branch and tag", buildData: `"app_id":"app-1","workflow":{"id":"wf"}`, wantHint: "branch"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isolatedCLIEnv(t)
			var postCalls atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method == http.MethodPost {
					postCalls.Add(1)
				}
				_, _ = fmt.Fprintf(w, `{"data":{"id":"build-old",%s,"status":"failed","index":1,"created_at":"2026-08-24T10:00:00Z"}}`, tt.buildData)
			}))
			defer srv.Close()

			result := runTestCLI(t, apiArgs(srv.URL, "builds", "retry", "build-old")...)
			if result.code != ExitGeneric {
				t.Fatalf("retry code = %d, want %d", result.code, ExitGeneric)
			}
			if postCalls.Load() != 0 {
				t.Fatalf("unsafe retry made %d POST requests", postCalls.Load())
			}
			if !strings.Contains(strings.ToLower(result.stderr), tt.wantHint) {
				t.Fatalf("retry error missing %q hint: %s", tt.wantHint, result.stderr)
			}
		})
	}
}

func TestBuildsCancelUsesLegacyEndpointAndHandlesAlreadyTerminal(t *testing.T) {
	for _, statusCode := range []int{http.StatusOK, http.StatusAlreadyReported} {
		t.Run(http.StatusText(statusCode), func(t *testing.T) {
			isolatedCLIEnv(t)
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost || r.URL.Path != "/builds/build-1/cancel" {
					t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
				}
				w.WriteHeader(statusCode)
			}))
			defer srv.Close()

			result := runTestCLI(t, apiArgs(srv.URL, "--json", "builds", "cancel", "build-1")...)
			if result.code != ExitSuccess {
				t.Fatalf("cancel code = %d, err=%v", result.code, result.err)
			}
			if got := decodeSingleJSON(t, result.stdout)["build_id"]; got != "build-1" {
				t.Fatalf("cancel JSON build_id = %#v", got)
			}
		})
	}
}

func TestBuildControlMapsAPIErrorsToStableExitCodes(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		wantCode   int
	}{
		{name: "unauthorized", statusCode: http.StatusUnauthorized, wantCode: ExitAuth},
		{name: "not found", statusCode: http.StatusNotFound, wantCode: ExitNotFound},
		{name: "server error", statusCode: http.StatusInternalServerError, wantCode: ExitGeneric},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isolatedCLIEnv(t)
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.statusCode)
				_, _ = w.Write([]byte(`{"detail":"control failed"}`))
			}))
			defer srv.Close()

			result := runTestCLI(t, apiArgs(srv.URL, "builds", "cancel", "build-1")...)
			if result.code != tt.wantCode {
				t.Fatalf("cancel code = %d, want %d; err=%v", result.code, tt.wantCode, result.err)
			}
		})
	}
}

func assertStartBuildRequest(t *testing.T, got map[string]any, appID, workflowID, refKey, refValue string, labels []string) {
	t.Helper()
	if got["appId"] != appID || got["workflowId"] != workflowID || got[refKey] != refValue {
		t.Fatalf("start request = %#v", got)
	}
	otherRef := "tag"
	if refKey == "tag" {
		otherRef = "branch"
	}
	if _, exists := got[otherRef]; exists {
		t.Fatalf("start request contains mutually exclusive %s: %#v", otherRef, got)
	}
	if labels == nil {
		if value, exists := got["labels"]; exists && value != nil {
			t.Fatalf("unexpected labels: %#v", value)
		}
		return
	}
	gotLabels, ok := got["labels"].([]any)
	if !ok || len(gotLabels) != len(labels) {
		t.Fatalf("labels = %#v, want %#v", got["labels"], labels)
	}
	for i := range labels {
		if gotLabels[i] != labels[i] {
			t.Fatalf("labels = %#v, want %#v", gotLabels, labels)
		}
	}
}
