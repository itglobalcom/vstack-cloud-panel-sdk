package sdk

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	"github.com/itglobalcom/vstack-cloud-panel-sdk/entities"
)

const (
	publicNetworkBaseURL = "networks/public"
)

// Response types
type (
	// GetPublicNetworkResponse represents a single public network response
	GetPublicNetworkResponse struct {
		PublicNetwork *entities.PublicNetwork `json:"public_network,omitempty"`
	}

	// ListPublicNetworksResponse represents a list of public networks response
	ListPublicNetworksResponse struct {
		PublicNetworks []*entities.PublicNetwork `json:"public_networks,omitempty"`
	}
)

// buildPublicNetworkPath constructs the path for public network operations
func buildPublicNetworkPath(networkID string, parts ...string) string {
	path := fmt.Sprintf("%s/%s", publicNetworkBaseURL, networkID)
	for _, part := range parts {
		path = fmt.Sprintf("%s/%s", path, part)
	}
	return path
}

// GetPublicNetwork retrieves a public network of the project by ID
func (c *CloudClient) GetPublicNetwork(ctx context.Context, networkID string) (*entities.PublicNetwork, error) {
	if networkID == "" {
		return nil, fmt.Errorf("network ID is required")
	}

	req, err := c.newRequest(ctx, http.MethodGet, buildPublicNetworkPath(networkID), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request for public network %s: %w", networkID, err)
	}

	var resp GetPublicNetworkResponse
	if err := c.doJSON(req, &resp); err != nil {
		return nil, fmt.Errorf("failed to get public network %s: %w", networkID, err)
	}

	if resp.PublicNetwork == nil {
		return nil, fmt.Errorf("public network %s not found in response: %w", networkID, ErrNotFound)
	}

	return resp.PublicNetwork, nil
}

// GetPublicNetworkList retrieves all public networks of the project
func (c *CloudClient) GetPublicNetworkList(ctx context.Context) ([]*entities.PublicNetwork, error) {
	req, err := c.newRequest(ctx, http.MethodGet, publicNetworkBaseURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create list public networks request: %w", err)
	}

	var resp ListPublicNetworksResponse
	if err := c.doJSON(req, &resp); err != nil {
		return nil, fmt.Errorf("failed to list public networks: %w", err)
	}

	return resp.PublicNetworks, nil
}

// CreatePublicNetwork issues a public network from the location pool to the
// project and returns a task ID
func (c *CloudClient) CreatePublicNetwork(ctx context.Context, req *entities.CreatePublicNetworkRequest) (*TaskID, error) {
	if req == nil {
		return nil, fmt.Errorf("create public network request is required")
	}
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("invalid create public network request: %w", err)
	}

	httpReq, err := c.newRequest(ctx, http.MethodPost, publicNetworkBaseURL, req)
	if err != nil {
		return nil, fmt.Errorf("failed to create public network request: %w", err)
	}

	var task TaskID
	if err := c.doJSON(httpReq, &task); err != nil {
		return nil, fmt.Errorf("failed to create public network: %w", err)
	}

	return &task, nil
}

// CreatePublicNetworkAndWait issues a public network and waits for completion
func (c *CloudClient) CreatePublicNetworkAndWait(ctx context.Context, req *entities.CreatePublicNetworkRequest) (*entities.PublicNetwork, error) {
	task, err := c.CreatePublicNetwork(ctx, req)
	if err != nil {
		return nil, err
	}

	completedTask, err := c.waitTaskCompletion(ctx, task.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to wait for public network task %s: %w", task.ID, err)
	}

	networkID := completedTask.ResourceID(entities.TaskResourceNetwork)
	if networkID == "" {
		networkID = completedTask.NetworkID
	}
	if networkID == "" {
		return nil, fmt.Errorf("public network task %s completed without a network", task.ID)
	}

	network, err := c.GetPublicNetwork(ctx, networkID)
	if err != nil {
		return nil, fmt.Errorf("failed to get public network %s after task completion: %w", networkID, err)
	}

	return network, nil
}

// DeletePublicNetwork returns a public network of the project to the pool and
// returns a task ID
func (c *CloudClient) DeletePublicNetwork(ctx context.Context, networkID string) (*TaskID, error) {
	if networkID == "" {
		return nil, fmt.Errorf("network ID is required")
	}

	params := url.Values{}
	params.Set("return_task", "true")
	path := withQuery(buildPublicNetworkPath(networkID), params)
	req, err := c.newRequest(ctx, http.MethodDelete, path, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create delete request for public network %s: %w", networkID, err)
	}

	var task TaskID
	if err := c.doJSON(req, &task); err != nil {
		return nil, fmt.Errorf("failed to delete public network %s: %w", networkID, err)
	}

	return &task, nil
}

// DeletePublicNetworkAndWait returns a public network to the pool and waits for
// completion
func (c *CloudClient) DeletePublicNetworkAndWait(ctx context.Context, networkID string) error {
	task, err := c.DeletePublicNetwork(ctx, networkID)
	if err != nil {
		return err
	}

	if _, err := c.waitTaskCompletion(ctx, task.ID); err != nil {
		return fmt.Errorf("failed to wait for public network %s deletion: %w", networkID, err)
	}

	return nil
}

// AddPublicNetworkTag adds a tag to a public network
func (c *CloudClient) AddPublicNetworkTag(ctx context.Context, networkID string, req *AddNetworkTagRequest) error {
	if networkID == "" {
		return fmt.Errorf("network ID is required")
	}
	if req == nil || req.Tag == "" {
		return fmt.Errorf("tag is required")
	}

	path := buildPublicNetworkPath(networkID, tagsPath)
	httpReq, err := c.newRequest(ctx, http.MethodPost, path, req)
	if err != nil {
		return fmt.Errorf("failed to create add tag request for public network %s: %w", networkID, err)
	}

	if err := c.doJSON(httpReq, nil); err != nil {
		return fmt.Errorf("failed to add tag to public network %s: %w", networkID, err)
	}

	return nil
}

// DeletePublicNetworkTag removes a tag from a public network
func (c *CloudClient) DeletePublicNetworkTag(ctx context.Context, networkID, tag string) error {
	if networkID == "" {
		return fmt.Errorf("network ID is required")
	}
	if tag == "" {
		return fmt.Errorf("tag is required")
	}

	path := buildPublicNetworkPath(networkID, tagsPath, tag)
	httpReq, err := c.newRequest(ctx, http.MethodDelete, path, nil)
	if err != nil {
		return fmt.Errorf("failed to create delete tag request for public network %s: %w", networkID, err)
	}

	if err := c.doJSON(httpReq, nil); err != nil {
		return fmt.Errorf("failed to delete tag from public network %s: %w", networkID, err)
	}

	return nil
}
