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

func TestCompleteAgentDebugFlow(t *testing.T) {
	isolatedCLIEnv(t)
	var newBuildPolls atomic.Int32
	var retryRequests atomic.Int32
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v3/teams/team-1/builds":
			_, _ = w.Write([]byte(`{"data":[{"id":"build-old","app_id":"app-1","workflow":{"id":"release"},"status":"failed","branch":"main","labels":["release"],"index":7,"created_at":"2026-08-24T10:00:00Z"}]}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v3/builds/build-old":
			_, _ = fmt.Fprintf(w, `{"data":{"id":"build-old","app_id":"app-1","workflow":{"id":"release"},"status":"failed","branch":"main","labels":["release"],"index":7,"created_at":"2026-08-24T10:00:00Z","artifacts":[{"name":"build.log","type":"log","short_lived_download_url":%q}]}}`, srv.URL+"/download/old-log")
		case r.Method == http.MethodGet && r.URL.Path == "/download/old-log":
			_, _ = w.Write([]byte("failure details\n"))
		case r.Method == http.MethodPost && r.URL.Path == "/builds":
			retryRequests.Add(1)
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatal(err)
			}
			assertStartBuildRequest(t, body, "app-1", "release", "branch", "main", []string{"release"})
			_, _ = w.Write([]byte(`{"buildId":"build-new"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v3/builds/build-new":
			status := "building"
			if newBuildPolls.Add(1) > 1 {
				status = "finished"
			}
			_, _ = fmt.Fprintf(w, `{"data":{"id":"build-new","app_id":"app-1","workflow":{"id":"release"},"status":%q,"branch":"main","index":8,"created_at":"2026-08-24T10:05:00Z"}}`, status)
		default:
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	}))
	defer srv.Close()

	list := runTestCLI(t, apiArgs(srv.URL,
		"--json", "builds", "list", "--team", "team-1", "--status", "failed",
	)...)
	if list.code != ExitSuccess {
		t.Fatalf("list failed: %v", list.err)
	}
	listed := decodeJSONArray(t, list.stdout)
	if len(listed) != 1 || listed[0]["id"] != "build-old" {
		t.Fatalf("list output = %#v", listed)
	}

	get := runTestCLI(t, apiArgs(srv.URL, "--json", "builds", "get", "build-old")...)
	if get.code != ExitSuccess || decodeSingleJSON(t, get.stdout)["id"] != "build-old" {
		t.Fatalf("get failed: code=%d err=%v stdout=%s", get.code, get.err, get.stdout)
	}

	logs := runTestCLI(t, apiArgs(srv.URL, "logs", "build-old")...)
	if logs.code != ExitSuccess || logs.stdout != "failure details\n" {
		t.Fatalf("logs failed: code=%d err=%v stdout=%q", logs.code, logs.err, logs.stdout)
	}

	retry := runTestCLI(t, apiArgs(srv.URL, "--json", "builds", "retry", "build-old")...)
	if retry.code != ExitSuccess || decodeSingleJSON(t, retry.stdout)["build_id"] != "build-new" {
		t.Fatalf("retry failed: code=%d err=%v stdout=%s", retry.code, retry.err, retry.stdout)
	}
	if retryRequests.Load() != 1 {
		t.Fatalf("retry POST count = %d, want 1", retryRequests.Load())
	}

	watch := runTestCLI(t, apiArgs(srv.URL,
		"builds", "watch", "build-new", "--interval", "1ms", "--timeout", "100ms",
	)...)
	if watch.code != ExitSuccess {
		t.Fatalf("watch failed: code=%d err=%v stderr=%s", watch.code, watch.err, watch.stderr)
	}
	if !strings.Contains(watch.stdout+watch.stderr, "finished") {
		t.Fatalf("watch did not report final status: stdout=%q stderr=%q", watch.stdout, watch.stderr)
	}
}
