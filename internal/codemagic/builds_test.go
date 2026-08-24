package codemagic

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestListBuildsPathAndFilters(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Path; got != "/api/v3/teams/team123/builds" {
			t.Fatalf("unexpected path: %s", got)
		}
		if got := r.URL.Query().Get("app_id"); got != "app123" {
			t.Fatalf("unexpected app_id query: %q", got)
		}
		if got := r.URL.Query().Get("status"); got != "canceled" {
			t.Fatalf("unexpected status query: %q", got)
		}
		if got := r.URL.Query().Get("page"); got != "" {
			t.Fatalf("build pagination must not send page, got %q", got)
		}
		if got := r.URL.Query().Get("page_size"); got != "20" {
			t.Fatalf("unexpected page_size query: %q", got)
		}
		_, _ = w.Write([]byte(`{"data":[{"id":"b1","app_id":"app123","workflow":{"id":"wf1"},"status":"canceled","index":1,"created_at":"2026-01-01T00:00:00Z"}],"page_size":20,"cursor":null}`))
	}))
	defer srv.Close()

	client, err := NewClient(srv.URL, "tok")
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	builds, err := client.ListBuilds(context.Background(), "team123", Pagination{Page: 1, PageSize: 20}, BuildListFilter{AppID: "app123", Status: "canceled"})
	if err != nil {
		t.Fatalf("ListBuilds() error = %v", err)
	}
	if len(builds) != 1 {
		t.Fatalf("expected 1 build, got %d", len(builds))
	}
	if builds[0].Status != "canceled" {
		t.Fatalf("expected API status 'canceled' to be preserved, got %q", builds[0].Status)
	}
}

func TestGetBuild(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Path; got != "/api/v3/builds/build123" {
			t.Fatalf("unexpected path: %s", got)
		}
		_, _ = w.Write([]byte(`{"data":{"id":"build123","app_id":"app123","workflow":{"id":"wf1"},"status":"finished","index":2,"created_at":"2026-01-01T00:00:00Z"}}`))
	}))
	defer srv.Close()

	client, err := NewClient(srv.URL, "tok")
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	build, err := client.GetBuild(context.Background(), "", "build123")
	if err != nil {
		t.Fatalf("GetBuild() error = %v", err)
	}
	if build.ID != "build123" {
		t.Fatalf("expected build ID build123, got %s", build.ID)
	}
}

func TestListBuildsRequiresTeam(t *testing.T) {
	client, err := NewClient("https://codemagic.io", "tok")
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	_, err = client.ListBuilds(context.Background(), "", Pagination{}, BuildListFilter{})
	if err == nil {
		t.Fatal("expected error for missing team ID")
	}
}
