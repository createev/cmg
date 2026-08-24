package cli

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestAuthCommandsSupportStableJSON(t *testing.T) {
	isolatedCLIEnv(t)

	login := runTestCLI(t, "--json", "auth", "login", "--token", "saved-token")
	if login.code != ExitSuccess {
		t.Fatalf("auth login code = %d, err=%v", login.code, login.err)
	}
	loginJSON := decodeSingleJSON(t, login.stdout)
	if loginJSON["authenticated"] != true || loginJSON["profile"] != "default" {
		t.Fatalf("auth login JSON = %#v", loginJSON)
	}
	if strings.Contains(login.stdout, "saved-token") {
		t.Fatalf("auth login JSON leaked token: %s", login.stdout)
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"data":{"id":"user-1","avatar_url":null,"permissions":{}}}`))
	}))
	defer srv.Close()
	status := runTestCLI(t, "--api-url", srv.URL, "--json", "auth", "status")
	if status.code != ExitSuccess {
		t.Fatalf("auth status code = %d, err=%v", status.code, status.err)
	}
	statusJSON := decodeSingleJSON(t, status.stdout)
	if statusJSON["authenticated"] != true || statusJSON["profile"] != "default" {
		t.Fatalf("auth status JSON = %#v", statusJSON)
	}
	user, ok := statusJSON["user"].(map[string]any)
	if !ok || user["id"] != "user-1" {
		t.Fatalf("auth status user JSON = %#v", statusJSON["user"])
	}

	logout := runTestCLI(t, "--json", "auth", "logout")
	if logout.code != ExitSuccess {
		t.Fatalf("auth logout code = %d, err=%v", logout.code, logout.err)
	}
	logoutJSON := decodeSingleJSON(t, logout.stdout)
	if logoutJSON["authenticated"] != false || logoutJSON["profile"] != "default" {
		t.Fatalf("auth logout JSON = %#v", logoutJSON)
	}

	configBytes, err := json.Marshal(logoutJSON)
	if err != nil || strings.Contains(string(configBytes), "saved-token") {
		t.Fatalf("auth logout leaked token: %s", configBytes)
	}
}

func TestAuthStatusValidatesTokenAgainstUserEndpoint(t *testing.T) {
	isolatedCLIEnv(t)
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Method != http.MethodGet || r.URL.Path != "/api/v3/user" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if got := r.Header.Get("x-auth-token"); got != "test-token" {
			t.Fatalf("x-auth-token = %q", got)
		}
		_, _ = w.Write([]byte(`{"data":{"id":"user-1","avatar_url":null,"permissions":{}}}`))
	}))
	defer srv.Close()

	result := runTestCLI(t, apiArgs(srv.URL, "auth", "status")...)
	if result.code != ExitSuccess {
		t.Fatalf("auth status code = %d, err = %v", result.code, result.err)
	}
	if calls.Load() != 1 {
		t.Fatalf("GET /api/v3/user calls = %d, want 1", calls.Load())
	}
	if strings.Contains(result.stdout, "test-token") || strings.Contains(result.stderr, "test-token") {
		t.Fatalf("auth status leaked the token: stdout=%q stderr=%q", result.stdout, result.stderr)
	}
}

func TestAuthStatusRejectsInvalidTokenWithAuthExitCode(t *testing.T) {
	isolatedCLIEnv(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"detail":"invalid API token"}`))
	}))
	defer srv.Close()

	result := runTestCLI(t, apiArgs(srv.URL, "auth", "status")...)
	if result.code != ExitAuth {
		t.Fatalf("auth status code = %d, want %d; err=%v", result.code, ExitAuth, result.err)
	}
	if result.stdout != "" {
		t.Fatalf("failed auth status wrote stdout: %q", result.stdout)
	}
}

func TestMissingTokenUsesAuthExitCode(t *testing.T) {
	isolatedCLIEnv(t)
	result := runTestCLI(t, "apps", "list", "--json")
	if result.code != ExitAuth {
		t.Fatalf("missing-token code = %d, want %d; err=%v", result.code, ExitAuth, result.err)
	}
	if !strings.Contains(result.stderr, "CODEMAGIC_TOKEN") {
		t.Fatalf("missing-token error is not actionable: %s", result.stderr)
	}
}

func TestBuildListTeamResolutionPriority(t *testing.T) {
	tests := []struct {
		name       string
		flagTeam   string
		envTeam    string
		configTeam string
		wantTeam   string
	}{
		{name: "explicit flag", flagTeam: "team-flag", envTeam: "team-env", configTeam: "team-config", wantTeam: "team-flag"},
		{name: "environment", envTeam: "team-env", configTeam: "team-config", wantTeam: "team-env"},
		{name: "active profile default", configTeam: "team-config", wantTeam: "team-config"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isolatedCLIEnv(t)
			t.Setenv("CODEMAGIC_TEAM_ID", tt.envTeam)
			if tt.configTeam != "" {
				writeTestConfig(t, "", tt.configTeam)
			}

			var teamsCalls atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/api/v3/user/teams" {
					teamsCalls.Add(1)
					t.Fatalf("team discovery must not run when a higher-priority source is configured")
				}
				wantPath := "/api/v3/teams/" + tt.wantTeam + "/builds"
				if r.URL.Path != wantPath {
					t.Fatalf("request path = %q, want %q", r.URL.Path, wantPath)
				}
				_, _ = w.Write([]byte(`{"data":[]}`))
			}))
			defer srv.Close()

			command := []string{"builds", "list", "--json"}
			if tt.flagTeam != "" {
				command = append(command, "--team", tt.flagTeam)
			}
			result := runTestCLI(t, apiArgs(srv.URL, command...)...)
			if result.code != ExitSuccess {
				t.Fatalf("builds list code = %d, err = %v", result.code, result.err)
			}
			if teamsCalls.Load() != 0 {
				t.Fatalf("team discovery calls = %d, want 0", teamsCalls.Load())
			}
		})
	}
}

func TestBuildListAutoResolvesOnlyTeam(t *testing.T) {
	isolatedCLIEnv(t)
	var requestOrder []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestOrder = append(requestOrder, r.URL.Path)
		switch r.URL.Path {
		case "/api/v3/user/teams":
			_, _ = w.Write([]byte(`{"data":[{"id":"team-only","name":"Only team","icon_url":null}],"page_size":30,"current_page":1,"total_pages":1}`))
		case "/api/v3/teams/team-only/builds":
			_, _ = w.Write([]byte(`{"data":[]}`))
		default:
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
	}))
	defer srv.Close()

	result := runTestCLI(t, apiArgs(srv.URL, "builds", "list", "--json")...)
	if result.code != ExitSuccess {
		t.Fatalf("builds list code = %d, err = %v", result.code, result.err)
	}
	want := []string{"/api/v3/user/teams", "/api/v3/teams/team-only/builds"}
	if len(requestOrder) != len(want) {
		t.Fatalf("request order = %#v, want %#v", requestOrder, want)
	}
	for i := range want {
		if requestOrder[i] != want[i] {
			t.Fatalf("request order = %#v, want %#v", requestOrder, want)
		}
	}
}

func TestBuildListReportsAmbiguousTeams(t *testing.T) {
	isolatedCLIEnv(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v3/user/teams" {
			t.Fatalf("unexpected request after ambiguous discovery: %s", r.URL.Path)
		}
		_, _ = w.Write([]byte(`{"data":[{"id":"team-a","name":"A","icon_url":null},{"id":"team-b","name":"B","icon_url":null}],"page_size":30,"current_page":1,"total_pages":1}`))
	}))
	defer srv.Close()

	result := runTestCLI(t, apiArgs(srv.URL, "builds", "list", "--json")...)
	if result.code != ExitGeneric {
		t.Fatalf("builds list code = %d, want %d", result.code, ExitGeneric)
	}
	for _, hint := range []string{"--team", "CODEMAGIC_TEAM_ID", "default"} {
		if !strings.Contains(result.stderr, hint) {
			t.Errorf("ambiguity error is missing %q hint: %s", hint, result.stderr)
		}
	}
}
