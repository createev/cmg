package codemagic

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestListAppsUserPath(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Path; got != "/api/v3/user/apps" {
			t.Fatalf("unexpected path: %s", got)
		}
		if got := r.URL.Query().Get("page_size"); got != "50" {
			t.Fatalf("unexpected page_size: %q", got)
		}
		if got := r.URL.Query().Get("page"); got != "1" {
			t.Fatalf("unexpected page: %q", got)
		}
		_, _ = w.Write([]byte(`{"data":[{"id":"app1","name":"One"}],"page_size":50,"current_page":1,"total_pages":1}`))
	}))
	defer srv.Close()

	client, err := NewClient(srv.URL, "tok")
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	apps, err := client.ListApps(context.Background(), "", Pagination{Page: 1, PageSize: 50})
	if err != nil {
		t.Fatalf("ListApps() error = %v", err)
	}
	if len(apps) != 1 || apps[0].ID != "app1" {
		t.Fatalf("unexpected apps: %#v", apps)
	}
}

func TestListAppsTeamPath(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Path; got != "/api/v3/teams/team123/apps" {
			t.Fatalf("unexpected path: %s", got)
		}
		_, _ = w.Write([]byte(`{"data":[{"id":"app1","name":"One"}],"page_size":30,"current_page":1,"total_pages":1}`))
	}))
	defer srv.Close()

	client, err := NewClient(srv.URL, "tok")
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	_, err = client.ListApps(context.Background(), "team123", Pagination{Page: 1, PageSize: 30})
	if err != nil {
		t.Fatalf("ListApps() error = %v", err)
	}
}

func TestGetAppNotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"data":[],"page_size":100,"current_page":1,"total_pages":0}`))
	}))
	defer srv.Close()

	client, err := NewClient(srv.URL, "tok")
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	_, err = client.GetApp(context.Background(), "", "missing")
	if err == nil {
		t.Fatal("expected not found error")
	}
	apiErr, ok := err.(*APIError)
	if !ok || !apiErr.IsNotFound() {
		t.Fatalf("expected not found APIError, got %T %v", err, err)
	}
}
