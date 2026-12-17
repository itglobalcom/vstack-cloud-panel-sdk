# vstack-cloud-panel-sdk

[![Go Reference](https://pkg.go.dev/badge/github.com/itglobalcom/vstack-cloud-panel-sdk.svg)](https://pkg.go.dev/github.com/itglobalcom/vstack-cloud-panel-sdk)
![Go Version](https://img.shields.io/github/go-mod/go-version/itglobalcom/vstack-cloud-panel-sdk)
[![License](https://img.shields.io/badge/license-Apache%202.0-blue.svg)](LICENSE)

`vstack-cloud-panel-sdk` is a Go client library for the [vStack Cloud Panel] API.
It provides a typed, concurrency-safe client for managing cloud resources such as servers,
networks, volumes, snapshots, SSH keys, DNS zones, gateways, the LLM service and more.

## Features

- Typed client for the vStack Cloud Panel REST API (`/api/v1`).
- Functional options for timeouts, logging, polling and retries.
- Automatic retries with exponential backoff for transient failures.
- `...AndWait` helpers that poll long-running tasks until completion.
- Safe for concurrent use by multiple goroutines.

## Installation

```bash
go get github.com/itglobalcom/vstack-cloud-panel-sdk
```

Requires Go 1.25 or newer.

## Quick start

```go
package main

import (
	"context"
	"fmt"
	"log"

	sdk "github.com/itglobalcom/vstack-cloud-panel-sdk"
)

func main() {
	config, err := sdk.NewConfig(
		"your-api-token",           // API token for your project
		"https://api.example.com", // API base URL
	)
	if err != nil {
		log.Fatal(err)
	}

	client, err := sdk.NewClient(config)
	if err != nil {
		log.Fatal(err)
	}

	project, err := client.GetProject(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	if project.BalanceHidden {
		fmt.Printf("Project %d — balance hidden\n", project.ID)
	} else {
		fmt.Printf("Project %d — balance %.2f %s\n", project.ID, project.Balance, project.Currency)
	}
}
```

## Authentication

Requests are authenticated with an API token sent in the `X-API-KEY` header.
Create the token in the vStack Cloud Panel for a specific project and pass it to `NewConfig`.

## Configuration

`NewConfig(apiKey, baseURL string, opts ...Option)` applies sensible defaults that can be
overridden with functional options:

| Option | Default | Description |
| --- | --- | --- |
| `WithTimeout` | `30s` | HTTP request timeout |
| `WithPollingInterval` | `5s` | Poll interval for `...AndWait` operations |
| `WithPollingTimeout` | `1h` | Maximum time to wait for a task |
| `WithUserAgent` | `vstack-cloud-panel-go-sdk/…` | Custom `User-Agent` |
| `WithHTTPClient` | — | Provide a custom `*http.Client` |
| `WithLogger` | no-op | Logger implementing `Printf(format, ...any)` |
| `WithLogLevel` | `Info` | `Debug`, `Info`, `Warn` or `Error` |
| `WithContext` | `context.Background()` | Base context |
| `WithMaxRetries` | `7` | Maximum retry attempts |
| `WithRetryWaitMinMax` | `3s` / `30s` | Backoff bounds |
| `WithRetryableStatus` | `408,429,500,502,503,504` | Retryable HTTP statuses |
| `WithRetryableCodes` | conflict codes | Retryable API error codes |

```go
logger := log.New(os.Stdout, "[vstack] ", log.LstdFlags)

config, err := sdk.NewConfig(token, url,
	sdk.WithTimeout(60*time.Second),
	sdk.WithLogger(logger),
	sdk.WithLogLevel(sdk.Debug),
	sdk.WithMaxRetries(5),
)
```

## Working with resources

The client exposes methods for the following resources:

- **Servers** — create, resize (PUT/PATCH), power operations, delete, clone
- **Networks** & **server NICs** — isolated networks, public networks of the project issued from the location pool (`GetPublicNetwork`, `GetPublicNetworkList`, `CreatePublicNetwork`, `DeletePublicNetwork`, `AddPublicNetworkTag`, `DeletePublicNetworkTag`), several IPv4 addresses per interface (`IPAddresses`, `IPAddressCount`)
- **Volumes** & **snapshots**
- **Server backup** — backup storages, the backup service with its schedule, restore points (manual copy, restore over the server and nearby, delete)
- **SSH keys**
- **DNS** zones and records
- **Gateways**
- **Affinity groups**
- **VMware Cloud** — servers (power, resize, copy, rebuild, snapshot, volumes, NICs, firewall, nested virtualization), networks (isolated/routed/public), edge (firewall/NAT/VPN/bandwidth) and metadata; tasks via `GetVmwareTask` / `WaitVmwareTask`
- **LLM** — connection of the service, groups with their models and tags, access keys (issue, one-time secret, lock, unlock, delete, tags), model catalog, package and package plans, usage and request log
- **Project metadata** — services connected to the project, locations, images, applications, tasks, project consumption (by service, by resource, by day)
- **VMware catalog** (read-only) — locations with their disk types, OS images, GPU slicing profiles

### Public API coverage

The SDK's scope is every Public API operation except the Kubernetes section and the
OAuth authorization routes (`/.well-known/oauth-protected-resource`, `/oauth/validate`):
all **177 of those operations** are implemented.

One of them depends on the platform deployment. `PUT
/api/v1/vmware/networks/{id}/edge/bandwidth` (`UpdateVmwareEdgeBandwidth`) applies
the value only from the platform release that fixed it; an older deployment
completes the task and keeps the previous bandwidth. Edge bandwidth and network
bandwidth are the same field, so against such a deployment set it with
`EditVmwareNetwork` (`VmwareEditNetworkRequest.BandwidthMbps`). Either way it is
read from `VmwareNetwork.BandwidthMbps` — the edge endpoint has no read of its own.

Most mutating operations that trigger a background task provide an `...AndWait` variant
(for example `CreateServerAndWait`) that polls the task until it finishes:

```go
server, err := client.CreateServerAndWait(ctx, &entities.CreateServerRequest{ /* ... */ })
```

### One-click applications

`GetApplications` reads the application catalog the project is offered in a location.
An entry names the parameters it asks for (which are required, which are secret, which
belong to the language model access), the class of sign-in it offers, the resources it is
recommended to run on, its category and documentation link, and whether a platform
language model key can be issued for it:

```go
applications, err := client.GetApplications(ctx, locationID)
```

A server is ordered with applications through `Applications`, one
`entities.ApplicationSpec` per catalog entry carrying the parameter values by name. It
supersedes the flat `ApplicationIDs`: while it is not empty, `application_ids` is not
applied.

```go
server, err := client.CreateServerAndWait(ctx, &entities.CreateServerRequest{
	// ...
	Applications: []entities.ApplicationSpec{
		{
			ID:          "n8n",
			Parameters:  map[string]string{"N8N_HOST": "n8n.example.com"},
			IssueLLMKey: true,
		},
	},
})
```

The create task completes only once every installation has reached a terminal state, so
the wait spans the install; the `1h` default of `WithPollingTimeout` covers that whole task.
The server response carries the outcome of every ordered application in
`ApplicationInstallations` — state, addresses, components, the application sign-in, the
issued key id and the reason an installation did not succeed. A failed installation is an
outcome of a successful order, not a failure of it.

The refusals an order with applications can get have their own predicates —
`sdk.IsApplicationNotFound`, `sdk.IsApplicationRequiredParameterNotSet`,
`sdk.IsApplicationParameterNotDeclared` and `sdk.IsApplicationLLMKeyDisabled`; the
parameter names the last two point at are in `RequestError.ErrorParams`.

### Connected services

`GetProjectServices` (`GET /api/v1/project/services`) returns the project ID of the API
key and the services connected to the project, each with its state. The route requires
no permission in the project, so it is the way to learn the project ID with a key that
cannot read `GetProject`. `Service` (`entities.ProjectService`) is a closed set that grows
by addition: a value without a constant is still a valid answer. A service that is not
connected is absent from the list.

```go
services, err := client.GetProjectServices(ctx)
if err != nil {
	log.Fatalf("cannot read the project services: %v", err)
}
for _, s := range services.Services {
	if s.Service == entities.ProjectServiceLLM && s.State == entities.ProjectServiceStateActive {
		fmt.Printf("LLM is available in project %d\n", services.ProjectID)
	}
}
```

### Project consumption

Three reads of what the project was charged over a period, each with one fixed
breakdown:

| Method | Operation |
|---|---|
| `GetProjectConsumption` | `GET /api/v1/project/consumption` — total and amounts by service |
| `GetProjectConsumptionResources` | `GET /api/v1/project/consumption/resources` — amounts by root resource, optionally of one service |
| `GetProjectConsumptionDaily` | `GET /api/v1/project/consumption/daily` — amounts by day, a day without charges carries 0 |

`entities.ConsumptionPeriodRequest` takes `From` and `To` as `YYYY-MM-DD` dates in the
partner's time zone, both inclusive; a nil period or an empty date takes the API default
(the first day of the current month, today). `Validate()` runs before the request and
rejects a malformed date and `To` earlier than `From`. Every response carries `From`, `To`,
`TimeZone`, `Currency`, `Total` and `IsFinal` — `false` while the period reaches today,
since the last day may still grow.

`Service` (`entities.ConsumptionService`) and `Type` (`entities.ConsumptionResourceType`)
are closed sets that grow by addition: a value without a constant is still a valid
answer. `ID` and `Name` of a resource are pointers: `ID` is nil when the resource is not
addressable through the Public API (a vStack gateway, a retired resource, types without
a Public API section), `Name` is nil when the resource has no name of its own.

```go
consumption, err := client.GetProjectConsumption(ctx, nil)
if err != nil {
	log.Fatalf("cannot read the consumption: %v", err)
}
resources, err := client.GetProjectConsumptionResources(ctx,
	&entities.ConsumptionPeriodRequest{From: "2026-10-01", To: "2026-10-31"},
	entities.ConsumptionServiceVstack)
```

### LLM

The LLM section manages the language model service of the project. The service is
connected once, with its first group and first access key; until then
`GetLLMConnection` reports `not_connected`, groups, keys, the catalog and the usage
come empty, and every change other than `ConnectLLM` is refused with the API code
`ServiceNotConnected`.

| Method | Operation |
|---|---|
| `GetLLMConnection`, `ConnectLLM` | `GET`/`POST /api/v1/llm/connection` |
| `GetLLMGroupList`, `GetLLMGroup`, `CreateLLMGroup` | `GET /api/v1/llm/groups`, `GET /api/v1/llm/groups/{group_id}`, `POST /api/v1/llm/groups` |
| `SetLLMGroupModels`, `SetLLMGroupTags`, `DisableLLMGroup` | `PUT …/groups/{group_id}/models`, `PUT …/tags`, `POST …/disable` |
| `GetLLMAccessKeyList` | `GET /api/v1/llm/access-keys`, optionally of one group |
| `GetLLMAccessKey`, `IssueLLMAccessKey`, `DeleteLLMAccessKey` | `GET`/`POST`/`DELETE /api/v1/llm/groups/{group_id}/access-keys[/{access_key_id}]` |
| `RevealLLMAccessKeySecret`, `LockLLMAccessKey`, `UnlockLLMAccessKey`, `SetLLMAccessKeyTags` | `POST …/secret`, `POST …/lock`, `POST …/unlock`, `PUT …/tags` |
| `GetLLMModelList`, `GetLLMModel` | `GET /api/v1/llm/models[/{model_id}]` |
| `GetLLMPackage`, `GetLLMPackagePlanList` | `GET /api/v1/llm/package`, `GET /api/v1/llm/package-plans` |
| `GetLLMUsage`, `GetLLMRequestList` | `GET /api/v1/llm/usage`, `GET /api/v1/llm/requests` |

Every operation with a task has its `...AndWait` variant; the task id is `llm{N}`, read
with `GetTask`. A created group and an issued key are reported in the task `Resources`
(`entities.TaskResourceLLMGroup`, `entities.TaskResourceLLMAccessKey`), and the
`...AndWait` variants return them. Models and tags of a group and tags of a key are
replaced as a whole set; tags change synchronously. Disabling a group cannot be undone.

The secret of a key is handed out once: a second `RevealLLMAccessKeySecret` is refused
with `AccessKeySecretAlreadyRevealed`, a key migrated without its secret with
`MigratedAccessKeySecretIsNotStored`.

`entities.LLMUsageRequest` takes `From` and `To` as required `YYYY-MM-DD` dates, both
inclusive, at most 366 days; `GroupBy` is `none` (default), `day`, `model`, `group` or
`access_key`. `Validate()` runs before the request. Closed sets (states, model kind,
contour and unit, breakdown) are named string types that grow by addition; fields the API
may leave out are pointers or nil slices — a group being created and a key being issued
come without `ID` and with `TaskID`.

```go
group, err := client.CreateLLMGroupAndWait(ctx, &entities.CreateLLMGroupRequest{Name: "assistants"})
if err != nil {
	log.Fatalf("cannot create the group: %v", err)
}
key, err := client.IssueLLMAccessKeyAndWait(ctx, *group.ID, &entities.IssueLLMAccessKeyRequest{Name: "bot"})
if err != nil {
	log.Fatalf("cannot issue the key: %v", err)
}
secret, err := client.RevealLLMAccessKeySecret(ctx, *group.ID, *key.ID)
```

### VMware catalog

`GetVmwareLocationList`, `GetVmwareImageList` and `GetVmwareGPUModelList` read
the three lookups the VMware section publishes (`/api/v1/vmware`). They are
separate from the vStack lookups (`GetLocations`, `GetImages`), which describe a
different platform and use string identifiers.

Disk types are **not** a catalog of their own: each location carries the disk
types offered in it (`VmwareLocation.DiskTypes`), with the sizes in megabytes to
match `system_disk_size_mb` / `size_mb`, and `Title` as the value the create and
verify requests take. Storage profiles are not published at all.

An unknown (but positive) location id is rejected by the API with a 400 that
`sdk.IsInvalidLocation` recognises:

```go
locations, err := client.GetVmwareLocationList(ctx)
if err != nil || len(locations) == 0 {
	log.Fatalf("cannot read the VMware locations: %v", err)
}
images, err := client.GetVmwareImageList(ctx, &locations[0].ID, nil)
if sdk.IsInvalidLocation(err) {
	log.Fatalf("unknown VMware location")
}
if err != nil {
	log.Fatalf("cannot read the VMware images: %v", err)
}
fmt.Printf("%d image(s) in location %d\n", len(images), locations[0].ID)
```

`GetVMwareLocations`, `GetVMwareImages` and `GetVMwareGPUModels` are the older
form of the same three reads and are **deprecated** — they answer with a lossier
model (no three-state GPU filter, no way to tell an absent GPU limit from a zero
one). Use the `GetVmware*List` family. `GetVMwareDiskTypes` and
`GetVMwareStorageProfiles` are deprecated as well and stay published only so that
existing code keeps compiling: `/vmware/disk-types` and `/vmware/storage-profiles`
exist only under the AdminV2 prefix, so through the Public API they answer 404.

### Server backup

| Method | Operation |
|---|---|
| `GetBackupStorageList` | backup storages and schedule limits for a server order in a location (optionally for an image) |
| `GetServerBackupStorages` | backup storages and schedule limits for an existing server |
| `GetServerBackup` | state of the backup service of a server and its schedule |
| `EnableServerBackup` / `EnableServerBackupAndWait` | enable the backup service with a schedule |
| `UpdateServerBackup` / `UpdateServerBackupAndWait` | replace the backup schedule |
| `DisableServerBackup` / `DisableServerBackupAndWait` | disable the backup service together with the copies of the server |
| `GetServerBackupRestorePoints` | restore points of a server |
| `CreateServerBackupRestorePoint` / `CreateServerBackupRestorePointAndWait` | take a manual copy; a copy the platform failed to take matches `sdk.IsBackupRestorePointFailed` |
| `RestoreServerBackupRestorePoint` / `RestoreServerBackupRestorePointAndWait` | restore a server over itself from a restore point |
| `RestoreServerBackupRestorePointNearby` / `RestoreServerBackupRestorePointNearbyAndWait` | restore a restore point into a new server |
| `DeleteServerBackupRestorePoint` / `DeleteServerBackupRestorePointAndWait` | delete a restore point |

`CreateServerRequest.Backup` enables the backup service with a schedule as part of a server order.

## Error handling

API errors are returned as `*sdk.RequestError`, which carries the HTTP status,
a parsed message and the API error codes:

```go
if _, err := client.GetServer(ctx, id); err != nil {
	var reqErr *sdk.RequestError
	if errors.As(err, &reqErr) {
		fmt.Println(reqErr.StatusCode, reqErr.Message, reqErr.Codes)
	}
}
```

## Examples

Runnable examples live in [`examples/`](examples/). They call the live API and need a token:

```bash
cp .env.example .env        # then fill in API_KEY and API_URL
make example RESOURCE=meta  # read-only, safe to run first
```

Available `RESOURCE` values: `meta`, `vmware`, `server`, `server_clone`, `application`, `network`,
`ssh`, `affinity`, `dns`, `gateway`, `volume`, `snapshot`, `backup`, `server_nic`, `public_network`,
`llm`, `race`.

> **Note:** examples other than `meta` and `vmware` create and delete real (billable) resources.
> Use a dedicated test project.

`application` walks the one-click scenario end to end: it reads the catalog of a location,
orders a server with the chosen entry, the values of its parameters and a language model key
where the entry offers one, prints the installations the server response carries, and removes
the server afterwards. It accepts:

| Variable | Default | Purpose |
|---|---|---|
| `APPLICATION_LOCATION` | `kz` | location to order in |
| `APPLICATION_ID` | first entry of the catalog | catalog entry to order |

`llm` connects the LLM service where the project has none, creates a group with the first
model available to groups, issues a key, reveals its secret once, locks and unlocks the key
and reads the usage of the month; afterwards it deletes the key and disables the group — a
disabled group stays listed, disabling cannot be undone.

`public_network` reads the public network pool of a location, issues a network of the first
prefix length that has a free one, reads it, tags and untags it and returns it to the pool. `PUBLIC_NETWORK_LOCATION`
(default `kz`) is the location to work in.

`vmware_meta`, `vmware_server` and `vmware_network` between them call every exported `Vmware*`
method, each in both forms (raw call plus explicit wait, and `...AndWait`). Each provisions what
it needs, removes it afterwards, and prints an ok/failed/skipped tally. They accept:

| Variable | Default | Purpose |
|---|---|---|
| `VMWARE_LOCATION` | `minsk` | location `tech_title` to work in (matched case-insensitively) |
| `VMWARE_IMAGE_ID` | first Linux image | image for the servers being created |
| `VMWARE_NETWORK_CIDR` | `192.168.94.0` | `/24` base address; the examples bump the third octet |
| `VMWARE_KEEP` | unset | `1` leaves the created resources in place |
| `VMWARE_SKIP_LONG` | unset | `1` skips the copy and rebuild steps (~55 min of `vmware_server`) |

`backup` accepts:

| Variable | Default | Purpose |
|---|---|---|
| `BACKUP_LOCATION` | `kz` | location `tech_title` of the server being created |
| `BACKUP_IMAGE_ID` | `Debian-12-X64` | image of the server being created |
| `BACKUP_RESTORE` | unset | `1` runs the restore over the server and nearby |

`server_clone` orders a server, shuts it down, clones it with `CloneServerAndWait` — the clone
gets new MAC and IP addresses and is started, the source stays stopped — and deletes the clone,
then the source: the source of a clone is refused deletion until its clone is deleted. Cloning
is available when the location of the server supports it and the server is created from an OS
image. It accepts:

| Variable | Default | Purpose |
|---|---|---|
| `CLONE_LOCATION` | `kz` | location `tech_title` of the source server; cloning must be available in it |
| `CLONE_IMAGE_ID` | `Debian-12-X64` | image of the source server, any image of `CLONE_LOCATION` |

`vmware_server` takes roughly 100 minutes end to end because rebuild alone runs ~20 minutes and
both of its forms are exercised; `VMWARE_SKIP_LONG=1` brings it down to about 40.

## Documentation
- Go package docs: <https://pkg.go.dev/github.com/itglobalcom/vstack-cloud-panel-sdk>
- Release notes: [CHANGELOG.md](CHANGELOG.md)

## Contributing

Contributions are welcome — see [CONTRIBUTING.md](CONTRIBUTING.md).
For security issues, please follow [SECURITY.md](SECURITY.md).

## License

Licensed under the [Apache License 2.0](LICENSE).
