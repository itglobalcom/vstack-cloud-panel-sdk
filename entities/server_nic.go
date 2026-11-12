package entities

import (
	"encoding/json"
	"fmt"
)

// NIC represents a server network interface
type NIC struct {
	ID          int    `json:"id"`
	ServerID    string `json:"server_id"`
	NetworkType string `json:"network_type,omitempty"`
	NetworkID   string `json:"network_id"`
	MAC         string `json:"mac"`
	IPAddress   string `json:"ip_address"`
	// IPAddresses lists every address of the interface, the first one equal to
	// IPAddress; nil when the API leaves the field out.
	IPAddresses   []string `json:"ip_addresses,omitempty"`
	Mask          int      `json:"mask"`
	Gateway       string   `json:"gateway"`
	BandwidthMbps int      `json:"bandwidth_mbps"`
}

// CreateNICRequest represents a request to create a network interface.
//
// The interface goes either to a project network (NetworkID, with IPAddress or
// IPAddresses) or to the shared public network (BandwidthMbps, with
// IPAddressCount).
type CreateNICRequest struct {
	// For isolated network connection
	NetworkID string `json:"network_id,omitempty"`
	IPAddress string `json:"ip_address,omitempty"`
	// IPAddresses are the addresses of the interface in a project network,
	// at most Location.MaxIPv4PerNIC; given with NetworkID instead of IPAddress.
	// An empty string at a position leaves that address to the platform and
	// goes as null in the request.
	IPAddresses []string `json:"ip_addresses,omitempty"`

	// For public network connection
	BandwidthMbps int `json:"bandwidth_mbps,omitempty"`
	// IPAddressCount is the number of addresses of the interface in the shared
	// public network; given with BandwidthMbps, the API defaults it to 1.
	IPAddressCount int `json:"ip_address_count,omitempty"`
}

// Validate validates the create NIC request
func (r *CreateNICRequest) Validate() error {
	// Must specify either network_id (isolated) or bandwidth_mbps (public)
	if r.NetworkID == "" && r.BandwidthMbps == 0 {
		return fmt.Errorf("either network_id or bandwidth_mbps must be specified")
	}

	// Cannot specify both
	if r.NetworkID != "" && r.BandwidthMbps > 0 {
		return fmt.Errorf("cannot specify both network_id and bandwidth_mbps")
	}

	// Validate bandwidth if specified
	if r.BandwidthMbps > 0 && r.BandwidthMbps%10 != 0 {
		return fmt.Errorf("bandwidth must be a multiple of 10 Mbps")
	}

	if r.IPAddress != "" && len(r.IPAddresses) > 0 {
		return fmt.Errorf("cannot specify both ip_address and ip_addresses")
	}
	if len(r.IPAddresses) > 0 && r.NetworkID == "" {
		return fmt.Errorf("ip_addresses requires network_id")
	}
	if r.IPAddressCount < 0 {
		return fmt.Errorf("ip_address_count must be greater than 0")
	}
	if r.IPAddressCount > 0 && r.BandwidthMbps == 0 {
		return fmt.Errorf("ip_address_count requires bandwidth_mbps")
	}

	return nil
}

// MarshalJSON sends an empty position of IPAddresses as null.
func (r CreateNICRequest) MarshalJSON() ([]byte, error) {
	type plain CreateNICRequest
	return json.Marshal(struct {
		plain
		IPAddresses []*string `json:"ip_addresses,omitempty"`
	}{plain(r), platformAssignedAsNull(r.IPAddresses)})
}

// IsIsolatedNetwork returns true if this request is for an isolated network
func (r *CreateNICRequest) IsIsolatedNetwork() bool {
	return r.NetworkID != ""
}

// IsPublicNetwork returns true if this request is for a public network
func (r *CreateNICRequest) IsPublicNetwork() bool {
	return r.BandwidthMbps > 0
}

// UpdateNICRequest represents a request to update a network interface: its
// bandwidth, its addresses, or both in one task.
type UpdateNICRequest struct {
	// BandwidthMbps is the bandwidth of a shared public network interface; zero
	// keeps the current one.
	BandwidthMbps int `json:"bandwidth_mbps,omitempty"`
	// IPAddresses replace the addresses of an interface in a project network.
	// An empty string at a position leaves that address to the platform and
	// goes as null in the request.
	IPAddresses []string `json:"ip_addresses,omitempty"`
	// IPAddressCount sets the number of addresses of a shared public network
	// interface.
	IPAddressCount int `json:"ip_address_count,omitempty"`
}

// MarshalJSON sends an empty position of IPAddresses as null.
func (r UpdateNICRequest) MarshalJSON() ([]byte, error) {
	type plain UpdateNICRequest
	return json.Marshal(struct {
		plain
		IPAddresses []*string `json:"ip_addresses,omitempty"`
	}{plain(r), platformAssignedAsNull(r.IPAddresses)})
}

// Validate validates the update NIC request
func (r *UpdateNICRequest) Validate() error {
	if r.BandwidthMbps == 0 && len(r.IPAddresses) == 0 && r.IPAddressCount == 0 {
		return fmt.Errorf("at least one of bandwidth_mbps, ip_addresses or ip_address_count must be provided")
	}

	if r.BandwidthMbps < 0 {
		return fmt.Errorf("bandwidth_mbps must be greater than 0")
	}

	if r.BandwidthMbps%10 != 0 {
		return fmt.Errorf("bandwidth must be a multiple of 10 Mbps")
	}

	if r.IPAddressCount < 0 {
		return fmt.Errorf("ip_address_count must be greater than 0")
	}

	if len(r.IPAddresses) > 0 && r.IPAddressCount > 0 {
		return fmt.Errorf("cannot specify both ip_addresses and ip_address_count")
	}

	return nil
}

// platformAssignedAsNull maps an empty address to nil, the wire form of an
// address the platform assigns.
func platformAssignedAsNull(addresses []string) []*string {
	if len(addresses) == 0 {
		return nil
	}
	out := make([]*string, len(addresses))
	for i := range addresses {
		if addresses[i] != "" {
			out[i] = &addresses[i]
		}
	}
	return out
}
