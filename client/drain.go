package client

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-log/tflog"
)

// Drain represents a configurable drain in the Vercel API
type Drain struct {
	ID             string            `json:"id"`
	OwnerID        string            `json:"ownerId"`
	Name           string            `json:"name"`
	CreatedAt      int64             `json:"createdAt"`
	CreatedFrom    string            `json:"createdFrom"`
	UpdatedAt      int64             `json:"updatedAt"`
	ProjectIds     []string          `json:"projectIds"`
	Schemas        map[string]any    `json:"schemas"`
	Delivery       DeliveryConfig    `json:"delivery"`
	Sampling       []SamplingConfig  `json:"sampling,omitempty"`
	TeamID         string            `json:"teamId"`
	Status         string            `json:"status"`
	DisabledAt     *int64            `json:"disabledAt,omitempty"`
	DisabledReason *string           `json:"disabledReason,omitempty"`
	DisabledBy     *string           `json:"disabledBy,omitempty"`
	Filter         *string           `json:"filter,omitempty"`
	Transforms     []TransformConfig `json:"transforms,omitempty"`
}

// DeliveryConfig represents the delivery configuration for a drain
type DeliveryConfig struct {
	Type        string            `json:"type"`
	Endpoint    any               `json:"endpoint"` // Can be string or object for different delivery types
	Encoding    string            `json:"encoding"`
	Compression *string           `json:"compression,omitempty"`
	Headers     map[string]string `json:"headers"`
	Secret      *string           `json:"secret,omitempty"`
	Table       *string           `json:"table,omitempty"`  // For ClickHouse
	Target      *string           `json:"target,omitempty"` // For internal delivery
}

// SamplingConfig represents sampling configuration for a drain
type SamplingConfig struct {
	Type        string  `json:"type"`
	Rate        float64 `json:"rate"`
	Env         *string `json:"env,omitempty"`
	RequestPath *string `json:"requestPath,omitempty"`
}

// TransformConfig represents transform configuration for a drain
type TransformConfig struct {
	ID string `json:"id"`
}

// SchemaVersionConfig represents a schema version configuration
type SchemaVersionConfig struct {
	Version string `json:"version"`
}

// CreateDrainRequest represents the request to create a drain
type CreateDrainRequest struct {
	TeamID     string                         `json:"-"`
	Name       string                         `json:"name"`
	Projects   string                         `json:"projects"` // "some" or "all"
	ProjectIds []string                       `json:"projectIds,omitempty"`
	Filter     *string                        `json:"filter,omitempty"`
	Schemas    map[string]SchemaVersionConfig `json:"schemas"`
	Delivery   DeliveryConfig                 `json:"delivery"`
	Sampling   []SamplingConfig               `json:"sampling,omitempty"`
	Transforms []TransformConfig              `json:"transforms,omitempty"`
}

// UpdateDrainRequest represents the request to update a drain
type UpdateDrainRequest struct {
	TeamID     string                         `json:"-"`
	Name       *string                        `json:"name,omitempty"`
	Projects   *string                        `json:"projects,omitempty"`
	ProjectIds []string                       `json:"projectIds,omitempty"`
	Filter     *string                        `json:"filter,omitempty"`
	Schemas    map[string]SchemaVersionConfig `json:"schemas,omitempty"`
	Delivery   *DeliveryConfig                `json:"delivery,omitempty"`
	Sampling   []SamplingConfig               `json:"sampling,omitempty"`
	Transforms []TransformConfig              `json:"transforms,omitempty"`
}

// ListDrainsResponse represents the response from listing drains
type ListDrainsResponse struct {
	Drains []Drain `json:"drains"`
}

// CreateDrain creates a new configurable drain
func (c *Client) CreateDrain(ctx context.Context, request CreateDrainRequest) (d Drain, err error) {
	url := fmt.Sprintf("%s/v1/drains", c.baseURL)
	if c.TeamID(request.TeamID) != "" {
		url = fmt.Sprintf("%s?teamId=%s", url, c.TeamID(request.TeamID))
	}
	payload := string(mustMarshal(request))
	tflog.Info(ctx, "creating drain", map[string]any{
		"url":     url,
		"payload": payload,
	})
	err = c.doRequest(clientRequest{
		ctx:    ctx,
		method: "POST",
		url:    url,
		body:   payload,
	}, &d)
	return d, err
}

// GetDrain retrieves a drain by ID
func (c *Client) GetDrain(ctx context.Context, id, teamID string) (d Drain, err error) {
	url := fmt.Sprintf("%s/v1/drains/%s", c.baseURL, id)
	if c.TeamID(teamID) != "" {
		url = fmt.Sprintf("%s?teamId=%s", url, c.TeamID(teamID))
	}
	tflog.Info(ctx, "reading drain", map[string]any{
		"url": url,
	})
	err = c.doRequest(clientRequest{
		ctx:    ctx,
		method: "GET",
		url:    url,
	}, &d)
	return d, err
}

// UpdateDrain updates an existing drain
func (c *Client) UpdateDrain(ctx context.Context, id string, request UpdateDrainRequest) (d Drain, err error) {
	url := fmt.Sprintf("%s/v1/drains/%s", c.baseURL, id)
	if c.TeamID(request.TeamID) != "" {
		url = fmt.Sprintf("%s?teamId=%s", url, c.TeamID(request.TeamID))
	}
	payload := string(mustMarshal(request))
	tflog.Info(ctx, "updating drain", map[string]any{
		"url":     url,
		"payload": payload,
	})
	err = c.doRequest(clientRequest{
		ctx:    ctx,
		method: "PATCH",
		url:    url,
		body:   payload,
	}, &d)
	return d, err
}

// DeleteDrain deletes a drain by ID
func (c *Client) DeleteDrain(ctx context.Context, id, teamID string) error {
	url := fmt.Sprintf("%s/v1/drains/%s", c.baseURL, id)
	if c.TeamID(teamID) != "" {
		url = fmt.Sprintf("%s?teamId=%s", url, c.TeamID(teamID))
	}
	tflog.Info(ctx, "deleting drain", map[string]any{
		"url": url,
	})
	return c.doRequest(clientRequest{
		ctx:    ctx,
		method: "DELETE",
		url:    url,
	}, nil)
}

// ListDrains retrieves all drains for a team
func (c *Client) ListDrains(ctx context.Context, teamID string) (response ListDrainsResponse, err error) {
	url := fmt.Sprintf("%s/v1/drains", c.baseURL)
	if c.TeamID(teamID) != "" {
		url = fmt.Sprintf("%s?teamId=%s", url, c.TeamID(teamID))
	}
	tflog.Info(ctx, "listing drains", map[string]any{
		"url": url,
	})
	err = c.doRequest(clientRequest{
		ctx:    ctx,
		method: "GET",
		url:    url,
	}, &response)
	return response, err
}
