package sdk

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/itglobalcom/vstack-cloud-panel-sdk/entities"
)

func TestBuildPublicNetworkPath(t *testing.T) {
	cases := map[string]string{
		buildPublicNetworkPath("l1n2"):                 "networks/public/l1n2",
		buildPublicNetworkPath("l1n2", tagsPath):       "networks/public/l1n2/tags",
		buildPublicNetworkPath("l1n2", tagsPath, "db"): "networks/public/l1n2/tags/db",
	}
	for got, want := range cases {
		if got != want {
			t.Errorf("buildPublicNetworkPath = %q, want %q", got, want)
		}
	}
}

// A tag of a public network goes to its own route of the public network, with
// the same body as a tag of an isolated network.
func TestPublicNetworkTagRequests(t *testing.T) {
	type call struct{ method, path, body string }
	var last atomic.Value

	client := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		last.Store(call{r.Method, r.URL.Path, string(raw)})
		w.WriteHeader(http.StatusOK)
	}))
	ctx := context.Background()

	if err := client.AddPublicNetworkTag(ctx, "l1n2", &AddNetworkTagRequest{Tag: "db"}); err != nil {
		t.Fatalf("AddPublicNetworkTag: %v", err)
	}
	if got, want := last.Load().(call), (call{http.MethodPost, "/api/v1/networks/public/l1n2/tags", `{"value":"db"}`}); got != want {
		t.Errorf("AddPublicNetworkTag sent %+v, want %+v", got, want)
	}

	if err := client.DeletePublicNetworkTag(ctx, "l1n2", "db"); err != nil {
		t.Fatalf("DeletePublicNetworkTag: %v", err)
	}
	if got, want := last.Load().(call), (call{http.MethodDelete, "/api/v1/networks/public/l1n2/tags/db", ""}); got != want {
		t.Errorf("DeletePublicNetworkTag sent %+v, want %+v", got, want)
	}
}

// Every method refuses a missing argument or an invalid request before the
// request is built.
func TestPublicNetworkRefusals(t *testing.T) {
	var calls int32
	client := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
	}))
	ctx := context.Background()

	cases := map[string]struct {
		err  error
		want string
	}{
		"add without network":    {client.AddPublicNetworkTag(ctx, "", &AddNetworkTagRequest{Tag: "db"}), "network ID is required"},
		"add without request":    {client.AddPublicNetworkTag(ctx, "l1n2", nil), "tag is required"},
		"add with empty tag":     {client.AddPublicNetworkTag(ctx, "l1n2", &AddNetworkTagRequest{}), "tag is required"},
		"delete without network": {client.DeletePublicNetworkTag(ctx, "", "db"), "network ID is required"},
		"delete without tag":     {client.DeletePublicNetworkTag(ctx, "l1n2", ""), "tag is required"},
		"get without network":    {errOf(client.GetPublicNetwork(ctx, "")), "network ID is required"},
		"create without request": {errOf(client.CreatePublicNetwork(ctx, nil)), "create public network request is required"},
		"create invalid": {
			errOf(client.CreatePublicNetwork(ctx, &entities.CreatePublicNetworkRequest{LocationID: "dc-1", PrefixLength: 28})),
			"invalid create public network request: name is required",
		},
		"remove without network":          {errOf(client.DeletePublicNetwork(ctx, "")), "network ID is required"},
		"remove and wait without network": {client.DeletePublicNetworkAndWait(ctx, ""), "network ID is required"},
	}
	for name, c := range cases {
		if c.err == nil || c.err.Error() != c.want {
			t.Errorf("%s: err = %v, want %q", name, c.err, c.want)
		}
	}
	if n := atomic.LoadInt32(&calls); n != 0 {
		t.Errorf("refused calls reached the API %d times", n)
	}
}

func errOf[T any](_ T, err error) error { return err }

const publicNetworkJSON = `{"id":"l1n2","location_id":"dc-1","network_type":"PublicClient",
	"name":"web","description":"","network_prefix":"203.0.113.16","mask":28,"prefix_length":28,
	"gateway":"203.0.113.17","server_ids":["l1s1"],"gateway_ids":[],"used_ips":["203.0.113.18"],
	"state":"Active","created":"2026-11-12","tags":["db"]}`

// The public network arrives in the wrapper of the contract; a list without
// networks leaves the field out.
func TestParsePublicNetworkResponses(t *testing.T) {
	var one GetPublicNetworkResponse
	if err := json.Unmarshal([]byte(`{"public_network":`+publicNetworkJSON+`}`), &one); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	got := one.PublicNetwork
	if got == nil {
		t.Fatal("public_network not read")
	}
	if got.ID != "l1n2" || got.LocationID != "dc-1" || got.NetworkType != "PublicClient" ||
		got.NetworkPrefix != "203.0.113.16" || got.Mask != 28 || got.PrefixLength != 28 ||
		got.Gateway != "203.0.113.17" || got.State != "Active" || got.Created != "2026-11-12" {
		t.Errorf("PublicNetwork = %+v", got)
	}
	if len(got.ServerIDs) != 1 || len(got.UsedIPs) != 1 || len(got.Tags) != 1 || got.Tags[0] != "db" {
		t.Errorf("ServerIDs, UsedIPs, Tags = %q, %q, %q", got.ServerIDs, got.UsedIPs, got.Tags)
	}

	var list ListPublicNetworksResponse
	if err := json.Unmarshal([]byte(`{"public_networks":[`+publicNetworkJSON+`]}`), &list); err != nil {
		t.Fatalf("unmarshal list: %v", err)
	}
	if len(list.PublicNetworks) != 1 || list.PublicNetworks[0].ID != "l1n2" {
		t.Errorf("PublicNetworks = %+v, want one network l1n2", list.PublicNetworks)
	}

	var empty ListPublicNetworksResponse
	if err := json.Unmarshal([]byte(`{}`), &empty); err != nil {
		t.Fatalf("unmarshal empty: %v", err)
	}
	if empty.PublicNetworks != nil {
		t.Errorf("PublicNetworks = %+v, want nil", empty.PublicNetworks)
	}
}

// Each method goes to the route networks/public with its method; the removal
// asks for a task.
func TestPublicNetworkRequests(t *testing.T) {
	type call struct{ method, uri, body string }
	var last atomic.Value

	client := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		last.Store(call{r.Method, r.URL.RequestURI(), string(raw)})
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/networks/public":
			_, _ = w.Write([]byte(`{"public_networks":[` + publicNetworkJSON + `]}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/networks/public/l1n2":
			_, _ = w.Write([]byte(`{"public_network":` + publicNetworkJSON + `}`))
		case r.Method == http.MethodGet:
			_, _ = w.Write([]byte(`{}`))
		default:
			_, _ = w.Write([]byte(`{"task_id":"l1t7"}`))
		}
	}))
	ctx := context.Background()

	network, err := client.GetPublicNetwork(ctx, "l1n2")
	if err != nil || network.ID != "l1n2" {
		t.Errorf("GetPublicNetwork = %+v, %v, want l1n2", network, err)
	}
	if got, want := last.Load().(call), (call{http.MethodGet, "/api/v1/networks/public/l1n2", ""}); got != want {
		t.Errorf("GetPublicNetwork sent %+v, want %+v", got, want)
	}

	if _, err := client.GetPublicNetwork(ctx, "l1n9"); !IsNotFound(err) {
		t.Errorf("GetPublicNetwork without the object: err = %v, want not found", err)
	}

	networks, err := client.GetPublicNetworkList(ctx)
	if err != nil || len(networks) != 1 || networks[0].ID != "l1n2" {
		t.Errorf("GetPublicNetworkList = %+v, %v, want one network l1n2", networks, err)
	}
	if got, want := last.Load().(call), (call{http.MethodGet, "/api/v1/networks/public", ""}); got != want {
		t.Errorf("GetPublicNetworkList sent %+v, want %+v", got, want)
	}

	task, err := client.CreatePublicNetwork(ctx, &entities.CreatePublicNetworkRequest{
		LocationID: "dc-1", PrefixLength: 28, ClusterTypeID: 2, Name: "web", Description: "front",
	})
	if err != nil || task.ID != "l1t7" {
		t.Errorf("CreatePublicNetwork = %+v, %v, want task l1t7", task, err)
	}
	wantBody := `{"location_id":"dc-1","prefix_length":28,"cluster_type_id":2,"name":"web","description":"front"}`
	if got, want := last.Load().(call), (call{http.MethodPost, "/api/v1/networks/public", wantBody}); got != want {
		t.Errorf("CreatePublicNetwork sent %+v, want %+v", got, want)
	}

	task, err = client.DeletePublicNetwork(ctx, "l1n2")
	if err != nil || task.ID != "l1t7" {
		t.Errorf("DeletePublicNetwork = %+v, %v, want task l1t7", task, err)
	}
	if got, want := last.Load().(call), (call{http.MethodDelete, "/api/v1/networks/public/l1n2?return_task=true", ""}); got != want {
		t.Errorf("DeletePublicNetwork sent %+v, want %+v", got, want)
	}
}

// The issued network is read by the ID the completed task reports: from its
// resources, else from the deprecated network_id, and a task with neither is
// an error rather than an empty network.
func TestCreatePublicNetworkAndWait(t *testing.T) {
	cases := map[string]struct {
		task    string
		wantErr string
	}{
		"network in resources":  {`{"id":"l1t7","is_completed":"Completed","resources":[{"type":"network","id":"l1n2"}]}`, ""},
		"deprecated network_id": {`{"id":"l1t7","is_completed":"Completed","network_id":"l1n2"}`, ""},
		"no network":            {`{"id":"l1t7","is_completed":"Completed"}`, "public network task l1t7 completed without a network"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			client := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				switch {
				case r.Method == http.MethodPost:
					_, _ = w.Write([]byte(`{"task_id":"l1t7"}`))
				case strings.HasPrefix(r.URL.Path, "/api/v1/tasks/"):
					_, _ = w.Write([]byte(`{"task":` + c.task + `}`))
				case r.URL.Path == "/api/v1/networks/public/l1n2":
					_, _ = w.Write([]byte(`{"public_network":` + publicNetworkJSON + `}`))
				default:
					t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
					w.WriteHeader(http.StatusNotFound)
				}
			}))

			network, err := client.CreatePublicNetworkAndWait(context.Background(),
				&entities.CreatePublicNetworkRequest{LocationID: "dc-1", PrefixLength: 28, Name: "web"})
			if c.wantErr != "" {
				if err == nil || err.Error() != c.wantErr {
					t.Errorf("err = %v, want %q", err, c.wantErr)
				}
				return
			}
			if err != nil || network.ID != "l1n2" {
				t.Errorf("CreatePublicNetworkAndWait = %+v, %v, want l1n2", network, err)
			}
		})
	}
}

// The removal waits for its task and surfaces a failed task.
func TestDeletePublicNetworkAndWait(t *testing.T) {
	for state, wantFailed := range map[string]bool{"Completed": false, "Failed": true} {
		t.Run(state, func(t *testing.T) {
			client := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				if r.Method == http.MethodDelete {
					_, _ = w.Write([]byte(`{"task_id":"l1t8"}`))
					return
				}
				_, _ = w.Write([]byte(`{"task":{"id":"l1t8","is_completed":"` + state + `"}}`))
			}))

			err := client.DeletePublicNetworkAndWait(context.Background(), "l1n2")
			if wantFailed != IsTaskFailed(err) || (!wantFailed && err != nil) {
				t.Errorf("DeletePublicNetworkAndWait = %v, want failed task %v", err, wantFailed)
			}
		})
	}
}
