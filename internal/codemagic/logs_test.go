package codemagic

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetBuildLogURLFromArtifacts(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Path; got != "/api/v3/teams/team1/builds/build1/artifacts" {
			t.Fatalf("unexpected path: %s", got)
		}
		_, _ = w.Write([]byte(`{"items":[{"name":"build.log","short_lived_download_url":"https://example.test/log.txt"}]}`))
	}))
	defer srv.Close()

	client, err := NewClient(srv.URL, "tok")
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	url, err := client.GetBuildLogURL(context.Background(), "team1", "build1")
	if err != nil {
		t.Fatalf("GetBuildLogURL() error = %v", err)
	}
	if url != "https://example.test/log.txt" {
		t.Fatalf("unexpected log url: %s", url)
	}
}

func TestDownload(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("hello logs"))
	}))
	defer srv.Close()

	client, err := NewClient("https://codemagic.io", "tok")
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	content, err := client.Download(context.Background(), srv.URL)
	if err != nil {
		t.Fatalf("Download() error = %v", err)
	}
	if string(content) != "hello logs" {
		t.Fatalf("unexpected content: %s", string(content))
	}
}
