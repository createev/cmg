package codemagic

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

type Build struct {
	ID        string        `json:"id"`
	AppID     string        `json:"app_id"`
	Workflow  BuildWorkflow `json:"workflow"`
	Status    string        `json:"status"`
	Index     int           `json:"index"`
	CreatedAt string        `json:"created_at"`
	StartedAt *string       `json:"started_at,omitempty"`
	FinishedAt *string      `json:"finished_at,omitempty"`
	Branch    *string       `json:"branch,omitempty"`
	Tag       *string       `json:"tag,omitempty"`
}

type BuildWorkflow struct {
	ID     string  `json:"id"`
	Source *string `json:"source,omitempty"`
	Name   *string `json:"name,omitempty"`
}

type BuildListFilter struct {
	AppID  string
	Status string
}

func NormalizeBuildStatus(value string) string {
	s := strings.ToLower(strings.TrimSpace(value))
	switch s {
	case "canceled":
		return "cancelled"
	default:
		return s
	}
}

func IsTerminalBuildStatus(value string) bool {
	switch NormalizeBuildStatus(value) {
	case "finished", "failed", "cancelled", "skipped":
		return true
	default:
		return false
	}
}

func (c *Client) ListBuilds(ctx context.Context, teamID string, pagination Pagination, filter BuildListFilter) ([]Build, error) {
	if teamID == "" {
		return nil, fmt.Errorf("team ID is required")
	}

	query := pagination.Apply(nil)
	if filter.AppID != "" {
		query.Set("app_id", filter.AppID)
	}
	if filter.Status != "" {
		query.Set("status", NormalizeBuildStatus(filter.Status))
	}

	var raw json.RawMessage
	path := fmt.Sprintf("/api/v3/teams/%s/builds", teamID)
	if err := c.Do(ctx, Request{Method: http.MethodGet, Path: path, Query: query}, &raw); err != nil {
		return nil, err
	}

	builds, err := decodeBuildList(raw)
	if err != nil {
		return nil, fmt.Errorf("decode build list: %w", err)
	}

	for i := range builds {
		builds[i].Status = NormalizeBuildStatus(builds[i].Status)
	}
	return builds, nil
}

func (c *Client) GetBuild(ctx context.Context, teamID, buildID string) (*Build, error) {
	if teamID == "" {
		return nil, fmt.Errorf("team ID is required")
	}

	path := fmt.Sprintf("/api/v3/teams/%s/builds/%s", teamID, buildID)
	var raw json.RawMessage
	if err := c.Do(ctx, Request{Method: http.MethodGet, Path: path}, &raw); err != nil {
		return nil, err
	}

	build, err := decodeBuild(raw)
	if err != nil {
		return nil, fmt.Errorf("decode build: %w", err)
	}
	build.Status = NormalizeBuildStatus(build.Status)
	return build, nil
}

func decodeBuildList(raw []byte) ([]Build, error) {
	var itemsPayload struct {
		Items []Build `json:"items"`
	}
	if err := json.Unmarshal(raw, &itemsPayload); err == nil && itemsPayload.Items != nil {
		return itemsPayload.Items, nil
	}

	var buildsPayload struct {
		Builds []Build `json:"builds"`
	}
	if err := json.Unmarshal(raw, &buildsPayload); err == nil && buildsPayload.Builds != nil {
		return buildsPayload.Builds, nil
	}

	var dataPayload struct {
		Data []Build `json:"data"`
	}
	if err := json.Unmarshal(raw, &dataPayload); err == nil && dataPayload.Data != nil {
		return dataPayload.Data, nil
	}

	var direct []Build
	if err := json.Unmarshal(raw, &direct); err == nil {
		return direct, nil
	}

	return nil, fmt.Errorf("unsupported build list payload")
}

func decodeBuild(raw []byte) (*Build, error) {
	var direct Build
	if err := json.Unmarshal(raw, &direct); err == nil && direct.ID != "" {
		return &direct, nil
	}

	var dataPayload struct {
		Data Build `json:"data"`
	}
	if err := json.Unmarshal(raw, &dataPayload); err == nil && dataPayload.Data.ID != "" {
		return &dataPayload.Data, nil
	}

	var buildPayload struct {
		Build Build `json:"build"`
	}
	if err := json.Unmarshal(raw, &buildPayload); err == nil && buildPayload.Build.ID != "" {
		return &buildPayload.Build, nil
	}

	return nil, fmt.Errorf("unsupported build payload")
}
