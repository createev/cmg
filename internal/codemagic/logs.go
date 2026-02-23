package codemagic

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type Artifact struct {
	Name                string  `json:"name"`
	Type                *string `json:"type,omitempty"`
	ShortLivedDownloadURL string `json:"short_lived_download_url"`
}

func (c *Client) ListBuildArtifacts(ctx context.Context, teamID, buildID string) ([]Artifact, error) {
	if teamID == "" {
		return nil, fmt.Errorf("team ID is required")
	}
	path := fmt.Sprintf("/api/v3/teams/%s/builds/%s/artifacts", teamID, buildID)

	var raw json.RawMessage
	if err := c.Do(ctx, Request{Method: http.MethodGet, Path: path}, &raw); err != nil {
		return nil, err
	}

	return decodeArtifacts(raw)
}

func (c *Client) GetBuildLogURL(ctx context.Context, teamID, buildID string) (string, error) {
	artifacts, err := c.ListBuildArtifacts(ctx, teamID, buildID)
	if err != nil {
		return "", err
	}

	for _, artifact := range artifacts {
		name := strings.ToLower(artifact.Name)
		if strings.Contains(name, "log") && artifact.ShortLivedDownloadURL != "" {
			return artifact.ShortLivedDownloadURL, nil
		}
	}

	return "", &APIError{StatusCode: http.StatusNotFound, Message: "build log URL not found"}
}

func (c *Client) Download(ctx context.Context, targetURL string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return nil, fmt.Errorf("build download request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("download request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return nil, parseAPIError(resp.StatusCode, body)
	}

	content, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read download body: %w", err)
	}
	return content, nil
}

func decodeArtifacts(raw []byte) ([]Artifact, error) {
	var itemsPayload struct {
		Items []Artifact `json:"items"`
	}
	if err := json.Unmarshal(raw, &itemsPayload); err == nil && itemsPayload.Items != nil {
		return itemsPayload.Items, nil
	}

	var artifactsPayload struct {
		Artifacts []Artifact `json:"artifacts"`
	}
	if err := json.Unmarshal(raw, &artifactsPayload); err == nil && artifactsPayload.Artifacts != nil {
		return artifactsPayload.Artifacts, nil
	}

	var dataPayload struct {
		Data []Artifact `json:"data"`
	}
	if err := json.Unmarshal(raw, &dataPayload); err == nil && dataPayload.Data != nil {
		return dataPayload.Data, nil
	}

	var direct []Artifact
	if err := json.Unmarshal(raw, &direct); err == nil {
		return direct, nil
	}

	return nil, fmt.Errorf("unsupported artifacts payload")
}
