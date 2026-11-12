package sdk

import (
	"context"
	"io"
	"net/http"
	"sync/atomic"
	"testing"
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

func TestPublicNetworkTagRefusals(t *testing.T) {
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
