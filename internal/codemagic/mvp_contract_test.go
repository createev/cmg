package codemagic

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetBuildPreservesUsefulV3Model(t *testing.T) {
	const response = `{
		"data": {
			"id": "build-42",
			"app_id": "app-1",
			"workflow": {"id": "release", "name": "Release", "source": "codemagic.yaml"},
			"instance_type": "mac_mini_m2",
			"status": "finished",
			"index": 42,
			"artifacts": [{"name": "build.log", "type": "log", "short_lived_download_url": "https://example.test/log"}],
			"labels": ["release", "ios"],
			"release_notes": [{"language": "en", "text": "Ready"}],
			"created_at": "2026-08-24T10:00:00Z",
			"started_at": "2026-08-24T10:01:00Z",
			"finished_at": "2026-08-24T10:10:00Z",
			"config": {"max_build_duration": 60},
			"remote_access_enabled": false,
			"commit": {"hash": "abc123", "message": "release"},
			"branch": "main",
			"tag": null,
			"pull_request": {"number": 17},
			"app_store_connect_status": null,
			"build_inputs": {"flavor": "prod", "is_release": true}
		}
	}`

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v3/builds/build-42" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(response))
	}))
	defer srv.Close()

	client, err := NewClient(srv.URL, "token", WithMaxRetries(0))
	if err != nil {
		t.Fatal(err)
	}
	build, err := client.GetBuild(context.Background(), "", "build-42")
	if err != nil {
		t.Fatalf("GetBuild() error = %v", err)
	}

	encoded, err := json.Marshal(build)
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(encoded, &got); err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{
		"id", "app_id", "workflow", "instance_type", "status", "index",
		"artifacts", "labels", "release_notes", "created_at", "started_at",
		"finished_at", "config", "remote_access_enabled", "commit", "branch",
		"tag", "pull_request", "app_store_connect_status", "build_inputs",
	} {
		if _, ok := got[field]; !ok {
			t.Errorf("GetBuild() JSON lost useful field %q: %s", field, encoded)
		}
	}
}

func TestGetBuildLogURLUsesEmbeddedSupportedArtifactTypes(t *testing.T) {
	supported := []string{"log", "logcat", "flutter_drive_log", "ios_simulator_log", "xcodebuild_log"}
	for _, artifactType := range supported {
		t.Run(artifactType, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/api/v3/builds/build-1" {
					t.Fatalf("unexpected path: %s", r.URL.Path)
				}
				_, _ = w.Write([]byte(`{"data":{"id":"build-1","status":"finished","artifacts":[` +
					`{"name":"artifact.bin","type":"` + artifactType + `","short_lived_download_url":"https://example.test/expected"}` +
					`]}}`))
			}))
			defer srv.Close()

			client, err := NewClient(srv.URL, "token", WithMaxRetries(0))
			if err != nil {
				t.Fatal(err)
			}
			got, err := client.GetBuildLogURL(context.Background(), "", "build-1")
			if err != nil {
				t.Fatalf("GetBuildLogURL() error = %v", err)
			}
			if got != "https://example.test/expected" {
				t.Fatalf("GetBuildLogURL() = %q", got)
			}
		})
	}
}

func TestGetBuildLogURLPrefersArtifactTypeOverFilenameGuess(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"data":{"id":"build-1","status":"finished","artifacts":[` +
			`{"name":"catalog.json","type":"android_app_bundle","short_lived_download_url":"https://example.test/wrong"},` +
			`{"name":"raw-output","type":"log","short_lived_download_url":"https://example.test/right"}` +
			`]}}`))
	}))
	defer srv.Close()

	client, err := NewClient(srv.URL, "token", WithMaxRetries(0))
	if err != nil {
		t.Fatal(err)
	}
	got, err := client.GetBuildLogURL(context.Background(), "", "build-1")
	if err != nil {
		t.Fatalf("GetBuildLogURL() error = %v", err)
	}
	if got != "https://example.test/right" {
		t.Fatalf("GetBuildLogURL() = %q, want typed log artifact", got)
	}
}

func TestGetBuildLogURLReturnsTypedNotFoundWithoutLogArtifact(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"data":{"id":"build-1","status":"finished","artifacts":[` +
			`{"name":"app.ipa","type":"ios_ipa","short_lived_download_url":"https://example.test/app"}` +
			`]}}`))
	}))
	defer srv.Close()

	client, err := NewClient(srv.URL, "token", WithMaxRetries(0))
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.GetBuildLogURL(context.Background(), "", "build-1")
	var apiErr *APIError
	if !errors.As(err, &apiErr) || !apiErr.IsNotFound() {
		t.Fatalf("GetBuildLogURL() error = %T %v, want not-found APIError", err, err)
	}
}
