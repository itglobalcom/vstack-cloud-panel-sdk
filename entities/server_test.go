package entities

import (
	"encoding/json"
	"testing"
)

// The state of an installation travels as a PascalCase string, and the
// spellings are fixed by the contract, not by the SDK.
func TestApplicationInstallationClosedSetsOnTheWire(t *testing.T) {
	fixed := map[string]struct {
		got  string
		want string
	}{
		"ApplicationInstallStateInstalling":           {string(ApplicationInstallStateInstalling), "Installing"},
		"ApplicationInstallStateInstalled":            {string(ApplicationInstallStateInstalled), "Installed"},
		"ApplicationInstallStateFailed":               {string(ApplicationInstallStateFailed), "Failed"},
		"ApplicationOutcomeReasonRegistrationFailed":  {string(ApplicationOutcomeReasonRegistrationFailed), "RegistrationFailed"},
		"ApplicationOutcomeReasonDockerNotReady":      {string(ApplicationOutcomeReasonDockerNotReady), "DockerNotReady"},
		"ApplicationOutcomeReasonServiceCreateFailed": {string(ApplicationOutcomeReasonServiceCreateFailed), "ServiceCreateFailed"},
		"ApplicationOutcomeReasonDeployTimeout":       {string(ApplicationOutcomeReasonDeployTimeout), "DeployTimeout"},
		"ApplicationOutcomeReasonHostUnreachable":     {string(ApplicationOutcomeReasonHostUnreachable), "HostUnreachable"},
		"ApplicationOutcomeReasonLLMKeyValueMissing":  {string(ApplicationOutcomeReasonLLMKeyValueMissing), "LlmKeyValueMissing"},
		"ApplicationComponentKindWeb":                 {string(ApplicationComponentKindWeb), "Web"},
		"ApplicationComponentKindWorker":              {string(ApplicationComponentKindWorker), "Worker"},
		"ApplicationComponentKindDatabase":            {string(ApplicationComponentKindDatabase), "Database"},
	}
	for name, c := range fixed {
		if c.got != c.want {
			t.Errorf("%s = %q, want %q", name, c.got, c.want)
		}
	}
}

// An ordered application is refused before the request is built, and the message
// names the position in the list — that is the only way the caller can tell
// which of the applications it has to fix.
func TestCreateServerRequestValidateApplications(t *testing.T) {
	base := func() CreateServerRequest {
		return CreateServerRequest{
			LocationID: "dc-1",
			ImageID:    "img-ubuntu-24",
			CPU:        2,
			RamMB:      4096,
			Name:       "srv",
			Volumes:    []VolumeSpec{{Name: "boot", SizeMB: 40960}},
		}
	}

	cases := map[string]struct {
		applications []ApplicationSpec
		wantErr      string
	}{
		"no applications at all": {
			nil,
			"",
		},
		"application with parameters and a key": {
			[]ApplicationSpec{{
				ID:          "n8n",
				Parameters:  map[string]string{"N8N_HOST": "localhost"},
				IssueLLMKey: true,
			}},
			"",
		},
		"application without id": {
			[]ApplicationSpec{{Parameters: map[string]string{"N8N_HOST": "localhost"}}},
			"applications[0]: id is required",
		},
		"second application without id": {
			[]ApplicationSpec{{ID: "n8n"}, {}},
			"applications[1]: id is required",
		},
		"parameter without a name": {
			[]ApplicationSpec{{ID: "n8n", Parameters: map[string]string{"": "localhost"}}},
			"applications[0]: parameter name is required",
		},
		"second application's parameter without a name": {
			[]ApplicationSpec{
				{ID: "n8n"},
				{ID: "wordpress", Parameters: map[string]string{"": "localhost"}},
			},
			"applications[1]: parameter name is required",
		},
	}

	for name, tc := range cases {
		r := base()
		r.Applications = tc.applications

		err := r.Validate()
		switch {
		case tc.wantErr == "":
			if err != nil {
				t.Errorf("%s: Validate() = %v, want nil", name, err)
			}
		case err == nil:
			t.Errorf("%s: Validate() = nil, want %q", name, tc.wantErr)
		case err.Error() != tc.wantErr:
			t.Errorf("%s: Validate() = %q, want %q", name, err.Error(), tc.wantErr)
		}
	}
}

// An empty position of IPAddresses leaves the address to the platform; the
// contract spells that position as null, so it must not travel as "".
func TestIPAddressesEmptyPositionGoesAsNull(t *testing.T) {
	addresses := []string{"10.0.0.5", ""}
	const want = `["10.0.0.5",null]`

	cases := map[string]any{
		"CreateNICRequest": &CreateNICRequest{NetworkID: "l1n1", IPAddresses: addresses},
		"UpdateNICRequest": &UpdateNICRequest{IPAddresses: addresses},
		"NetworkSpec":      NetworkSpec{NetworkID: "l1n1", IPAddresses: addresses},
	}
	for name, req := range cases {
		raw, err := json.Marshal(req)
		if err != nil {
			t.Fatalf("%s: marshal: %v", name, err)
		}
		var body map[string]json.RawMessage
		if err := json.Unmarshal(raw, &body); err != nil {
			t.Fatalf("%s: unmarshal: %v", name, err)
		}
		if got := string(body["ip_addresses"]); got != want {
			t.Errorf("%s: ip_addresses = %s, want %s", name, got, want)
		}
	}
}

// Without addresses the field stays out of the request, and the other fields
// keep their wire names next to the overridden one.
func TestIPAddressesOmittedWhenEmpty(t *testing.T) {
	cases := map[string]struct {
		req  any
		want string
	}{
		"CreateNICRequest public": {
			&CreateNICRequest{BandwidthMbps: 100, IPAddressCount: 2},
			`{"bandwidth_mbps":100,"ip_address_count":2}`,
		},
		"CreateNICRequest isolated": {
			&CreateNICRequest{NetworkID: "l1n1", IPAddress: "10.0.0.5"},
			`{"network_id":"l1n1","ip_address":"10.0.0.5"}`,
		},
		"UpdateNICRequest bandwidth": {
			&UpdateNICRequest{BandwidthMbps: 50},
			`{"bandwidth_mbps":50}`,
		},
		"NetworkSpec addresses": {
			NetworkSpec{NetworkID: "l1n1", IPAddresses: []string{"10.0.0.5"}},
			`{"network_id":"l1n1","ip_addresses":["10.0.0.5"]}`,
		},
		"UpdateNICRequest addresses only": {
			&UpdateNICRequest{IPAddresses: []string{"10.0.0.5"}},
			`{"ip_addresses":["10.0.0.5"]}`,
		},
		"UpdateNICRequest count only": {
			&UpdateNICRequest{IPAddressCount: 2},
			`{"ip_address_count":2}`,
		},
		"NetworkSpec public with count": {
			NetworkSpec{BandwidthMbps: 100, IPAddressCount: 2},
			`{"bandwidth_mbps":100,"ip_address_count":2}`,
		},
	}
	for name, c := range cases {
		raw, err := json.Marshal(c.req)
		if err != nil {
			t.Fatalf("%s: marshal: %v", name, err)
		}
		if got := string(raw); got != c.want {
			t.Errorf("%s: json = %s, want %s", name, got, c.want)
		}
	}
}

// Platform-assigned positions are a legal way to ask for addresses, so no
// validation may refuse them.
func TestIPAddressesEmptyPositionPassesValidation(t *testing.T) {
	addresses := []string{"", ""}

	if err := (&CreateNICRequest{NetworkID: "l1n1", IPAddresses: addresses}).Validate(); err != nil {
		t.Errorf("CreateNICRequest.Validate() = %v, want nil", err)
	}
	if err := (&UpdateNICRequest{IPAddresses: addresses}).Validate(); err != nil {
		t.Errorf("UpdateNICRequest.Validate() = %v, want nil", err)
	}
	server := CreateServerRequest{
		LocationID: "dc-1",
		ImageID:    "img-ubuntu-24",
		CPU:        2,
		RamMB:      4096,
		Name:       "srv",
		Volumes:    []VolumeSpec{{Name: "boot", SizeMB: 40960}},
		Networks:   []NetworkSpec{{NetworkID: "l1n1", IPAddresses: addresses}},
	}
	if err := server.Validate(); err != nil {
		t.Errorf("CreateServerRequest.Validate() = %v, want nil", err)
	}
}

// A response reads ip_addresses as given, a null position included, and an
// interface without the field keeps nil.
func TestNICIPAddressesFromResponse(t *testing.T) {
	var nic NIC
	if err := json.Unmarshal([]byte(`{"id":7,"ip_address":"10.0.0.5","ip_addresses":["10.0.0.5","10.0.0.6"]}`), &nic); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(nic.IPAddresses) != 2 || nic.IPAddresses[0] != "10.0.0.5" || nic.IPAddresses[1] != "10.0.0.6" {
		t.Errorf("IPAddresses = %q, want [10.0.0.5 10.0.0.6]", nic.IPAddresses)
	}

	var legacy NIC
	if err := json.Unmarshal([]byte(`{"id":7,"ip_address":"10.0.0.5"}`), &legacy); err != nil {
		t.Fatalf("unmarshal legacy: %v", err)
	}
	if legacy.IPAddresses != nil {
		t.Errorf("IPAddresses = %q, want nil", legacy.IPAddresses)
	}
}

// checkValidate compares the error of Validate with the expected message; an
// empty want means the request is accepted.
func checkValidate(t *testing.T, name string, err error, want string) {
	t.Helper()
	switch {
	case want == "":
		if err != nil {
			t.Errorf("%s: Validate() = %v, want nil", name, err)
		}
	case err == nil:
		t.Errorf("%s: Validate() = nil, want %q", name, want)
	case err.Error() != want:
		t.Errorf("%s: Validate() = %q, want %q", name, err.Error(), want)
	}
}

// A new interface takes its addresses in exactly one way: explicit addresses in
// a project network, or a count in the shared public network.
func TestCreateNICRequestValidateAddresses(t *testing.T) {
	cases := map[string]struct {
		req  CreateNICRequest
		want string
	}{
		"project network with addresses": {
			CreateNICRequest{NetworkID: "l1n1", IPAddresses: []string{"10.0.0.5", "10.0.0.6"}},
			"",
		},
		"project network with one address": {
			CreateNICRequest{NetworkID: "l1n1", IPAddress: "10.0.0.5"},
			"",
		},
		"public network with a count": {
			CreateNICRequest{BandwidthMbps: 100, IPAddressCount: 3},
			"",
		},
		"address and addresses": {
			CreateNICRequest{NetworkID: "l1n1", IPAddress: "10.0.0.5", IPAddresses: []string{"10.0.0.6"}},
			"cannot specify both ip_address and ip_addresses",
		},
		"addresses in the public network": {
			CreateNICRequest{BandwidthMbps: 100, IPAddresses: []string{"10.0.0.6"}},
			"ip_addresses requires network_id",
		},
		"negative count": {
			CreateNICRequest{BandwidthMbps: 100, IPAddressCount: -1},
			"ip_address_count must be greater than 0",
		},
		"count in a project network": {
			CreateNICRequest{NetworkID: "l1n1", IPAddressCount: 2},
			"ip_address_count requires bandwidth_mbps",
		},
	}
	for name, c := range cases {
		checkValidate(t, name, c.req.Validate(), c.want)
	}
}

// An update changes the bandwidth, the addresses or both, but never addresses
// and a count at once, and an empty update is refused.
func TestUpdateNICRequestValidate(t *testing.T) {
	cases := map[string]struct {
		req  UpdateNICRequest
		want string
	}{
		"bandwidth only":          {UpdateNICRequest{BandwidthMbps: 50}, ""},
		"addresses only":          {UpdateNICRequest{IPAddresses: []string{"10.0.0.5"}}, ""},
		"count only":              {UpdateNICRequest{IPAddressCount: 2}, ""},
		"bandwidth and count":     {UpdateNICRequest{BandwidthMbps: 50, IPAddressCount: 2}, ""},
		"bandwidth and addresses": {UpdateNICRequest{BandwidthMbps: 50, IPAddresses: []string{"10.0.0.5"}}, ""},
		"nothing": {
			UpdateNICRequest{},
			"at least one of bandwidth_mbps, ip_addresses or ip_address_count must be provided",
		},
		"negative bandwidth": {UpdateNICRequest{BandwidthMbps: -10}, "bandwidth_mbps must be greater than 0"},
		"odd bandwidth":      {UpdateNICRequest{BandwidthMbps: 55}, "bandwidth must be a multiple of 10 Mbps"},
		"negative count":     {UpdateNICRequest{IPAddressCount: -1}, "ip_address_count must be greater than 0"},
		"addresses and count": {
			UpdateNICRequest{IPAddresses: []string{"10.0.0.5"}, IPAddressCount: 2},
			"cannot specify both ip_addresses and ip_address_count",
		},
	}
	for name, c := range cases {
		checkValidate(t, name, c.req.Validate(), c.want)
	}
}

// The networks of a server order follow the rules of a new interface, the
// message names the position of the spec, and one project network may carry
// several interfaces.
func TestCreateServerRequestValidateNetworks(t *testing.T) {
	cases := map[string]struct {
		networks []NetworkSpec
		want     string
	}{
		"two interfaces in one network": {
			[]NetworkSpec{
				{NetworkID: "l1n1", IPAddresses: []string{"10.0.0.5", "10.0.0.6"}},
				{NetworkID: "l1n1", IPAddress: "10.0.0.7"},
			},
			"",
		},
		"public network with a count": {
			[]NetworkSpec{{BandwidthMbps: 100, IPAddressCount: 2}},
			"",
		},
		"second spec with address and addresses": {
			[]NetworkSpec{
				{BandwidthMbps: 100},
				{NetworkID: "l1n1", IPAddress: "10.0.0.5", IPAddresses: []string{"10.0.0.6"}},
			},
			"networks[1]: cannot specify both ip_address and ip_addresses",
		},
		"addresses in the public network": {
			[]NetworkSpec{{BandwidthMbps: 100, IPAddresses: []string{"10.0.0.6"}}},
			"networks[0]: ip_addresses cannot be combined with bandwidth_mbps",
		},
		"negative count": {
			[]NetworkSpec{{BandwidthMbps: 100, IPAddressCount: -1}},
			"networks[0]: ip_address_count must be greater than 0",
		},
		"count in a project network": {
			[]NetworkSpec{{NetworkID: "l1n1", IPAddressCount: 2}},
			"networks[0]: ip_address_count requires bandwidth_mbps",
		},
	}
	for name, c := range cases {
		r := CreateServerRequest{
			LocationID: "dc-1",
			ImageID:    "img-ubuntu-24",
			CPU:        2,
			RamMB:      4096,
			Name:       "srv",
			Volumes:    []VolumeSpec{{Name: "boot", SizeMB: 40960}},
			Networks:   c.networks,
		}
		checkValidate(t, name, r.Validate(), c.want)
	}
}

// A clone is ordered by name alone: an empty name is refused before the request,
// and the body carries the name under "name" and nothing else.
func TestCloneServerRequest(t *testing.T) {
	if err := (&CloneServerRequest{}).Validate(); err == nil {
		t.Error("Validate() of a request without a name = nil, want an error")
	}
	if err := (&CloneServerRequest{Name: "srv-copy"}).Validate(); err != nil {
		t.Errorf("Validate() of a named request = %v, want nil", err)
	}

	raw, err := json.Marshal(CloneServerRequest{Name: "srv-copy"})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if got, want := string(raw), `{"name":"srv-copy"}`; got != want {
		t.Errorf("body = %s, want %s", got, want)
	}
}
