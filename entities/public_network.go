package entities

import "fmt"

// PublicNetwork represents a public network of the project: a network of public
// addresses issued to the project from the location pool.
type PublicNetwork struct {
	ID         string `json:"id"`
	LocationID string `json:"location_id"`
	// NetworkType is "PublicClient" for a public network of the project.
	NetworkType   string   `json:"network_type"`
	Name          string   `json:"name"`
	Description   string   `json:"description"`
	NetworkPrefix string   `json:"network_prefix"`
	Mask          int      `json:"mask"`
	PrefixLength  int      `json:"prefix_length"`
	Gateway       string   `json:"gateway"`
	ServerIDs     []string `json:"server_ids"`
	GatewayIDs    []string `json:"gateway_ids"`
	UsedIPs       []string `json:"used_ips"`
	State         string   `json:"state"`
	// Created is the date the network was issued to the project.
	Created string   `json:"created"`
	Tags    []string `json:"tags"`
}

// CreatePublicNetworkRequest represents a request to issue a public network
// from the location pool to the project.
type CreatePublicNetworkRequest struct {
	LocationID   string `json:"location_id"`
	PrefixLength int    `json:"prefix_length"`
	// ClusterTypeID picks the cluster type of the pool; zero takes any type the
	// pool has.
	ClusterTypeID int    `json:"cluster_type_id,omitempty"`
	Name          string `json:"name"`
	Description   string `json:"description,omitempty"`
}

// Validate checks the create public network request.
func (r *CreatePublicNetworkRequest) Validate() error {
	if r.Name == "" {
		return fmt.Errorf("name is required")
	}
	if r.LocationID == "" {
		return fmt.Errorf("location_id is required")
	}
	if r.PrefixLength <= 0 {
		return fmt.Errorf("prefix_length must be greater than 0")
	}
	if r.ClusterTypeID < 0 {
		return fmt.Errorf("cluster_type_id must be greater than 0")
	}
	return nil
}
