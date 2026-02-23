package codemagic

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

type App struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	IconURL     *string `json:"icon_url,omitempty"`
	LastBuildID *string `json:"last_build_id,omitempty"`
	Archived    *bool   `json:"archived,omitempty"`
}

func (c *Client) ListApps(ctx context.Context, teamID string, pagination Pagination) ([]App, error) {
	p := pagination.Normalize()
	query := p.Apply(nil)

	requestPath := "/api/v3/user/apps"
	if teamID != "" {
		requestPath = fmt.Sprintf("/api/v3/teams/%s/apps", teamID)
	}

	var raw json.RawMessage
	if err := c.Do(ctx, Request{Method: http.MethodGet, Path: requestPath, Query: query}, &raw); err != nil {
		return nil, err
	}

	apps, err := decodeAppList(raw)
	if err != nil {
		return nil, fmt.Errorf("decode app list: %w", err)
	}

	return apps, nil
}

func (c *Client) GetApp(ctx context.Context, teamID, appID string) (*App, error) {
	page := 1
	for page <= 20 {
		apps, err := c.ListApps(ctx, teamID, Pagination{Page: page, PageSize: 100})
		if err != nil {
			return nil, err
		}
		if len(apps) == 0 {
			break
		}

		for i := range apps {
			if apps[i].ID == appID {
				return &apps[i], nil
			}
		}

		if len(apps) < 100 {
			break
		}
		page++
	}

	return nil, &APIError{StatusCode: http.StatusNotFound, Message: "app not found"}
}

func decodeAppList(raw []byte) ([]App, error) {
	// v3 paginated payloads usually expose arrays under `items`.
	var itemsPayload struct {
		Items []App `json:"items"`
	}
	if err := json.Unmarshal(raw, &itemsPayload); err == nil && itemsPayload.Items != nil {
		return itemsPayload.Items, nil
	}

	var appsPayload struct {
		Applications []App `json:"applications"`
	}
	if err := json.Unmarshal(raw, &appsPayload); err == nil && appsPayload.Applications != nil {
		return appsPayload.Applications, nil
	}

	var dataPayload struct {
		Data []App `json:"data"`
	}
	if err := json.Unmarshal(raw, &dataPayload); err == nil && dataPayload.Data != nil {
		return dataPayload.Data, nil
	}

	var direct []App
	if err := json.Unmarshal(raw, &direct); err == nil {
		return direct, nil
	}

	return nil, fmt.Errorf("unsupported app list payload: %s", strings.TrimSpace(string(raw)))
}
