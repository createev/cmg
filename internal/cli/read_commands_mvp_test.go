package cli

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

func TestAppsListAndGetUseCurrentV3Envelopes(t *testing.T) {
	tests := []struct {
		name     string
		command  []string
		wantPath string
		wantID   string
	}{
		{name: "personal list", command: []string{"apps", "list", "--json"}, wantPath: "/api/v3/user/apps", wantID: "app-personal"},
		{name: "team list", command: []string{"apps", "list", "--team", "team-1", "--json"}, wantPath: "/api/v3/teams/team-1/apps", wantID: "app-team"},
		{name: "personal get", command: []string{"apps", "get", "app-personal", "--json"}, wantPath: "/api/v3/user/apps", wantID: "app-personal"},
		{name: "team get", command: []string{"apps", "get", "app-team", "--team", "team-1", "--json"}, wantPath: "/api/v3/teams/team-1/apps", wantID: "app-team"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isolatedCLIEnv(t)
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != tt.wantPath {
					t.Fatalf("path = %q, want %q", r.URL.Path, tt.wantPath)
				}
				_, _ = fmt.Fprintf(w, `{"data":[{"id":%q,"name":"Example"}],"page_size":30,"current_page":1,"total_pages":1}`, tt.wantID)
			}))
			defer srv.Close()

			result := runTestCLI(t, apiArgs(srv.URL, tt.command...)...)
			if result.code != ExitSuccess {
				t.Fatalf("command code = %d, err = %v", result.code, result.err)
			}
			if strings.Contains(tt.name, "list") {
				items := decodeJSONArray(t, result.stdout)
				if len(items) != 1 || items[0]["id"] != tt.wantID {
					t.Fatalf("unexpected JSON: %#v", items)
				}
			} else {
				item := decodeSingleJSON(t, result.stdout)
				if item["id"] != tt.wantID {
					t.Fatalf("unexpected JSON: %#v", item)
				}
			}
		})
	}
}

func TestBuildsListUsesCursorContractAndPreservesAPIStatus(t *testing.T) {
	isolatedCLIEnv(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v3/teams/team-1/builds" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		query := r.URL.Query()
		if query.Get("page") != "" {
			t.Fatalf("build list sent page=%q; cursor pagination must not use page", query.Get("page"))
		}
		if query.Get("page_size") != "3" {
			t.Fatalf("page_size = %q, want 3", query.Get("page_size"))
		}
		if query.Get("app_id") != "app-1" || query.Get("status") != "canceled" {
			t.Fatalf("unexpected filters: %s", query.Encode())
		}
		_, _ = w.Write([]byte(`{"data":[{"id":"build-1","app_id":"app-1","workflow":{"id":"wf"},"status":"canceled","index":1,"created_at":"2026-08-24T10:00:00Z"}],"page_size":3,"cursor":null}`))
	}))
	defer srv.Close()

	result := runTestCLI(t, apiArgs(srv.URL,
		"builds", "list", "--team", "team-1", "--app", "app-1",
		"--status", "cancelled", "--limit", "3", "--json",
	)...)
	if result.code != ExitSuccess {
		t.Fatalf("builds list code = %d, err = %v", result.code, result.err)
	}
	items := decodeJSONArray(t, result.stdout)
	if len(items) != 1 || items[0]["status"] != "canceled" {
		t.Fatalf("API status was not preserved: %#v", items)
	}
}

func TestBuildsListFollowsCursorUntilLimit(t *testing.T) {
	isolatedCLIEnv(t)
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		call := calls.Add(1)
		switch call {
		case 1:
			if cursor := r.URL.Query().Get("cursor"); cursor != "" {
				t.Fatalf("first page cursor = %q", cursor)
			}
			_, _ = w.Write([]byte(`{"data":[` +
				`{"id":"build-1","app_id":"app-1","workflow":{"id":"wf"},"status":"failed","index":1,"created_at":"2026-08-24T10:00:00Z"},` +
				`{"id":"build-2","app_id":"app-1","workflow":{"id":"wf"},"status":"failed","index":2,"created_at":"2026-08-24T10:01:00Z"}` +
				`],"page_size":3,"cursor":"build-2"}`))
		case 2:
			if cursor := r.URL.Query().Get("cursor"); cursor != "build-2" {
				t.Fatalf("second page cursor = %q, want build-2", cursor)
			}
			_, _ = w.Write([]byte(`{"data":[` +
				`{"id":"build-3","app_id":"app-1","workflow":{"id":"wf"},"status":"failed","index":3,"created_at":"2026-08-24T10:02:00Z"},` +
				`{"id":"build-4","app_id":"app-1","workflow":{"id":"wf"},"status":"failed","index":4,"created_at":"2026-08-24T10:03:00Z"}` +
				`],"page_size":3,"cursor":null}`))
		default:
			t.Fatalf("unexpected request %d", call)
		}
	}))
	defer srv.Close()

	result := runTestCLI(t, apiArgs(srv.URL,
		"--json", "builds", "list", "--team", "team-1", "--limit", "3",
	)...)
	if result.code != ExitSuccess {
		t.Fatalf("builds list code = %d, err=%v", result.code, result.err)
	}
	items := decodeJSONArray(t, result.stdout)
	if len(items) != 3 || items[2]["id"] != "build-3" {
		t.Fatalf("cursor result = %#v", items)
	}
	if calls.Load() != 2 {
		t.Fatalf("build list calls = %d, want 2", calls.Load())
	}
}

func TestBuildScopedCommandsDoNotRequireTeam(t *testing.T) {
	commands := [][]string{
		{"builds", "get", "build-1", "--json"},
		{"builds", "watch", "build-1", "--interval", "1ms", "--timeout", "100ms"},
		{"logs", "url", "build-1"},
	}

	for _, command := range commands {
		t.Run(strings.Join(command[:2], " "), func(t *testing.T) {
			isolatedCLIEnv(t)
			var srv *httptest.Server
			srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/api/v3/builds/build-1" {
					t.Fatalf("unexpected path: %s", r.URL.Path)
				}
				_, _ = fmt.Fprintf(w, `{"data":{"id":"build-1","app_id":"app-1","workflow":{"id":"wf"},"status":"finished","index":1,"created_at":"2026-08-24T10:00:00Z","artifacts":[{"name":"build.log","type":"log","short_lived_download_url":%q}]}}`, srv.URL+"/download/log")
			}))
			defer srv.Close()

			result := runTestCLI(t, apiArgs(srv.URL, command...)...)
			if result.code != ExitSuccess {
				t.Fatalf("command code = %d, err = %v, stderr=%s", result.code, result.err, result.stderr)
			}
		})
	}
}

func TestLogsURLSupportsStableJSON(t *testing.T) {
	isolatedCLIEnv(t)
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprintf(w, `{"data":{"id":"build-1","app_id":"app-1","workflow":{"id":"wf"},"status":"finished","index":1,"created_at":"2026-08-24T10:00:00Z","artifacts":[{"name":"build.log","type":"log","short_lived_download_url":%q}]}}`, srv.URL+"/download/log")
	}))
	defer srv.Close()

	result := runTestCLI(t, apiArgs(srv.URL, "--json", "logs", "url", "build-1")...)
	if result.code != ExitSuccess {
		t.Fatalf("logs url code = %d, err=%v", result.code, result.err)
	}
	value := decodeSingleJSON(t, result.stdout)
	if value["build_id"] != "build-1" || value["url"] != srv.URL+"/download/log" {
		t.Fatalf("logs url JSON = %#v", value)
	}
}

func TestBuildWatchTerminalStatusesAndExitCodes(t *testing.T) {
	tests := []struct {
		status   string
		wantCode int
	}{
		{status: "finished", wantCode: ExitSuccess},
		{status: "failed", wantCode: ExitGeneric},
		{status: "canceled", wantCode: ExitGeneric},
		{status: "skipped", wantCode: ExitGeneric},
		{status: "timeout", wantCode: ExitGeneric},
	}

	for _, tt := range tests {
		t.Run(tt.status, func(t *testing.T) {
			isolatedCLIEnv(t)
			var calls atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				_, _ = fmt.Fprintf(w, `{"data":{"id":"build-1","app_id":"app-1","workflow":{"id":"wf"},"status":%q,"index":1,"created_at":"2026-08-24T10:00:00Z"}}`, tt.status)
			}))
			defer srv.Close()

			result := runTestCLI(t, apiArgs(srv.URL,
				"builds", "watch", "build-1", "--interval", "1ms", "--timeout", "100ms",
			)...)
			if result.code != tt.wantCode {
				t.Fatalf("watch code = %d, want %d; err=%v", result.code, tt.wantCode, result.err)
			}
			if calls.Load() != 1 {
				t.Fatalf("watch API calls = %d, want 1 terminal response", calls.Load())
			}
			if !strings.Contains(result.stdout+result.stderr, tt.status) {
				t.Fatalf("watch output does not report %q: stdout=%q stderr=%q", tt.status, result.stdout, result.stderr)
			}
		})
	}
}

func TestBuildWatchJSONKeepsProgressOffStdout(t *testing.T) {
	isolatedCLIEnv(t)
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		status := "building"
		if calls.Add(1) > 1 {
			status = "finished"
		}
		_, _ = fmt.Fprintf(w, `{"data":{"id":"build-1","app_id":"app-1","workflow":{"id":"wf"},"status":%q,"index":1,"created_at":"2026-08-24T10:00:00Z"}}`, status)
	}))
	defer srv.Close()

	result := runTestCLI(t, apiArgs(srv.URL,
		"--json", "builds", "watch", "build-1", "--interval", "1ms", "--timeout", "100ms",
	)...)
	if result.code != ExitSuccess {
		t.Fatalf("watch code = %d, err=%v", result.code, result.err)
	}
	value := decodeSingleJSON(t, result.stdout)
	if value["status"] != "finished" {
		t.Fatalf("watch JSON = %#v, want final build", value)
	}
	if !strings.Contains(result.stderr, "building") {
		t.Fatalf("watch progress missing from stderr: %q", result.stderr)
	}
}

func TestBuildWatchPollingDeadlineUsesTimeoutExitCode(t *testing.T) {
	isolatedCLIEnv(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"data":{"id":"build-1","app_id":"app-1","workflow":{"id":"wf"},"status":"building","index":1,"created_at":"2026-08-24T10:00:00Z"}}`))
	}))
	defer srv.Close()

	result := runTestCLI(t, apiArgs(srv.URL,
		"builds", "watch", "build-1", "--interval", "1ms", "--timeout", "5ms",
	)...)
	if result.code != ExitTimeout {
		t.Fatalf("watch code = %d, want %d; err=%v", result.code, ExitTimeout, result.err)
	}
}

func TestLogsWritesRawContentToStdout(t *testing.T) {
	isolatedCLIEnv(t)
	srv := newLogsTestServer(t, []string{"finished"}, "line one\nline two\n")
	defer srv.Close()

	result := runTestCLI(t, apiArgs(srv.URL, "logs", "build-1")...)
	if result.code != ExitSuccess {
		t.Fatalf("logs code = %d, err=%v", result.code, result.err)
	}
	if result.stdout != "line one\nline two\n" {
		t.Fatalf("logs stdout = %q", result.stdout)
	}
}

func TestLogsOutputFileDoesNotDuplicateRawContentOnStdout(t *testing.T) {
	isolatedCLIEnv(t)
	srv := newLogsTestServer(t, []string{"finished"}, "saved log\n")
	defer srv.Close()
	outputPath := filepath.Join(t.TempDir(), "build.log")

	result := runTestCLI(t, apiArgs(srv.URL, "logs", "build-1", "--output", outputPath)...)
	if result.code != ExitSuccess {
		t.Fatalf("logs code = %d, err=%v", result.code, result.err)
	}
	if result.stdout != "" {
		t.Fatalf("--output duplicated log content on stdout: %q", result.stdout)
	}
	content, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != "saved log\n" {
		t.Fatalf("output file = %q", content)
	}
}

func TestLogsFollowPollsThenDownloadsWithProgressOnStderr(t *testing.T) {
	isolatedCLIEnv(t)
	srv := newLogsTestServer(t, []string{"building", "finishing", "finished"}, "complete\n")
	defer srv.Close()

	result := runTestCLI(t, apiArgs(srv.URL,
		"logs", "build-1", "--follow", "--interval", "1ms", "--timeout", "100ms",
	)...)
	if result.code != ExitSuccess {
		t.Fatalf("logs --follow code = %d, err=%v", result.code, result.err)
	}
	if result.stdout != "complete\n" {
		t.Fatalf("raw stdout was polluted by progress: %q", result.stdout)
	}
	for _, status := range []string{"building", "finishing", "finished"} {
		if !strings.Contains(result.stderr, status) {
			t.Errorf("stderr missing %q progress: %q", status, result.stderr)
		}
	}
}

func TestLogsFollowDeadlineUsesTimeoutExitCode(t *testing.T) {
	isolatedCLIEnv(t)
	srv := newLogsTestServer(t, []string{"building"}, "unused")
	defer srv.Close()

	result := runTestCLI(t, apiArgs(srv.URL,
		"logs", "build-1", "--follow", "--interval", "1ms", "--timeout", "5ms",
	)...)
	if result.code != ExitTimeout {
		t.Fatalf("logs --follow code = %d, want %d; err=%v", result.code, ExitTimeout, result.err)
	}
}

func newLogsTestServer(t *testing.T, statuses []string, content string) *httptest.Server {
	t.Helper()
	var calls atomic.Int32
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v3/builds/build-1":
			index := int(calls.Add(1)) - 1
			if index >= len(statuses) {
				index = len(statuses) - 1
			}
			status := statuses[index]
			artifacts := "[]"
			if status == "finished" {
				artifact, err := json.Marshal([]map[string]string{{
					"name":                     "build.log",
					"type":                     "log",
					"short_lived_download_url": srv.URL + "/download/log",
				}})
				if err != nil {
					t.Fatal(err)
				}
				artifacts = string(artifact)
			}
			_, _ = fmt.Fprintf(w, `{"data":{"id":"build-1","app_id":"app-1","workflow":{"id":"wf"},"status":%q,"index":1,"created_at":"2026-08-24T10:00:00Z","artifacts":%s}}`, status, artifacts)
		case "/download/log":
			_, _ = w.Write([]byte(content))
		default:
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
	}))
	return srv
}
