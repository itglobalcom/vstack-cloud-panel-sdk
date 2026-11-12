package entities

import (
	"encoding/json"
	"testing"
)

// A public network is asked for by name, location and prefix; the cluster type
// is optional and a zero one stays out of the request.
func TestCreatePublicNetworkRequestValidate(t *testing.T) {
	valid := CreatePublicNetworkRequest{LocationID: "dc-1", PrefixLength: 28, Name: "web"}

	cases := map[string]struct {
		edit func(*CreatePublicNetworkRequest)
		want string
	}{
		"any cluster type":      {func(*CreatePublicNetworkRequest) {}, ""},
		"given cluster type":    {func(r *CreatePublicNetworkRequest) { r.ClusterTypeID = 2 }, ""},
		"without name":          {func(r *CreatePublicNetworkRequest) { r.Name = "" }, "name is required"},
		"without location":      {func(r *CreatePublicNetworkRequest) { r.LocationID = "" }, "location_id is required"},
		"zero prefix":           {func(r *CreatePublicNetworkRequest) { r.PrefixLength = 0 }, "prefix_length must be greater than 0"},
		"negative cluster type": {func(r *CreatePublicNetworkRequest) { r.ClusterTypeID = -1 }, "cluster_type_id must be greater than 0"},
	}
	for name, c := range cases {
		r := valid
		c.edit(&r)
		checkValidate(t, name, r.Validate(), c.want)
	}

	raw, err := json.Marshal(&valid)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if got, want := string(raw), `{"location_id":"dc-1","prefix_length":28,"name":"web"}`; got != want {
		t.Errorf("json = %s, want %s", got, want)
	}
}
