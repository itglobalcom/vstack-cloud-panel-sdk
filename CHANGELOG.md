# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the project follows
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- **Hidden project balance**: `entities.Project.BalanceHidden` is true when the balance of the
  project is hidden from the client and `GET project` leaves the `balance` key out or sends
  null; `Balance` is then zero. The `metainfo` example, the README and the package
  documentation print "balance hidden" instead of zero.

## [1.7.0] - 2026-12-08

Adds several IPv4 addresses per network interface, public networks of the project issued
from the location pool, and the location fields that tell whether a location offers them.
Nothing published is removed.

### Added

- **Several IPv4 addresses per network interface**: `entities.NIC.IPAddresses` lists every
  address of the interface, the first one equal to `IPAddress`; nil against an API that does
  not send the field. `CreateNICRequest` and the server order (`NetworkSpec`) take
  `IPAddresses` with `NetworkID` instead of `IPAddress`, and `IPAddressCount` with
  `BandwidthMbps`; the same `NetworkID` may appear in several `NetworkSpec`s.
  `UpdateNICRequest` takes `IPAddresses` or `IPAddressCount` alongside or instead of
  `BandwidthMbps`, all changes in one task. An empty string at a position of `IPAddresses`
  leaves that address to the platform and goes as `null` in the request. The requests
  validate before they are sent: no `IPAddress` together with `IPAddresses`, `IPAddresses`
  only with `NetworkID`, `IPAddressCount` only with `BandwidthMbps`, a negative count
  refused, an empty position accepted;
  `CreateServerRequest.Validate` names the position of the offending network.
- **Public networks of the project**, issued from the location pool:
  `GetPublicNetwork`, `GetPublicNetworkList`, `CreatePublicNetwork(AndWait)` and
  `DeletePublicNetwork(AndWait)` — deletion returns the network to the pool — and the tags,
  `AddPublicNetworkTag` and `DeletePublicNetworkTag`.
  `entities.PublicNetwork` carries `Gateway`, `PrefixLength` and `NetworkType`
  `PublicClient`; `entities.CreatePublicNetworkRequest` takes the location, the prefix
  length, an optional cluster type and the name. The `public_network` example walks the pool,
  creation, tags and deletion.
- `entities.Location` reports `MultipleIPs`, `MaxIPv4PerNIC` and `PublicNetworkPool` — the
  free networks of the pool by prefix length and cluster type
  (`entities.PublicNetworkPoolItem`).
- `entities.ConsumptionResourceTypeVstackClientPublicNetwork` (`vstack_client_public_network`)
  — the consumption of a public network of the project.

### Changed

- `CreateServerNICAndWait` finds the created interface as the only one whose ID was absent
  before the creation, no longer by network, address or bandwidth: two interfaces in one
  network are told apart, and more than one new interface is an error instead of an
  arbitrary pick.
- `UpdateNICRequest.BandwidthMbps` is left out of the request when zero; a request that
  changes nothing is refused before it is sent.
- **Servers**: the `400` refusals of `CloneServer` and `CloneServerAndWait` keep their codes
  and change their meaning. Cloning no longer depends on a cloning mark of the image: a server
  created from any OS image is cloned where the location of the server supports cloning.
  `CloningIsUnavailableInServerLocation` means the location of the server does not support
  cloning; `CloningIsUnavailableForServerOs` is returned only for a server not created from
  an OS image.

## [1.6.0] - 2026-11-27

Adds cloning of a stopped server into a new server of the same project and location, and
the refusals the Public API now returns for the source of a live clone. Nothing published is
removed.

### Added

- **Servers**: cloning of a stopped server into a new server of the same project and
  location — `CloneServer` (`POST /api/v1/servers/{server_id}/clone`, returns the task) and
  `CloneServerAndWait`, which waits for the task and then for the clone to become Active and
  returns the clone, read from the task `Resources`; a task that reports no server or the
  source itself is an error naming the task. The request is `entities.CloneServerRequest`,
  `Name` required. The clone gets the configuration, volumes and networks of the source with
  new MAC and IP addresses and its host name from its own name, and is started; the source
  stays stopped. Refusals come as `*RequestError` with status `400` — the source is not
  stopped, is a clone itself, cloning is unavailable in the location or for the OS of the
  server, a Windows clone name longer than 15 characters — and `403` for the server limit
  of the project.

### Changed

- **Servers**, **volumes**, **snapshots**, **server backup**: new `400` refusals for the
  source of a live clone — `DeleteServer` while the server has live clones (the refusal lists
  them), `DeleteServerVolume` of a volume the server had when a live clone was created,
  `RollbackServerSnapshot` to a snapshot taken before a live clone was created, and
  `RestoreServerBackupRestorePoint` over the server; their `...AndWait` variants alike.
  `RestoreServerBackupRestorePointNearby` is not affected.

## [1.5.0] - 2026-11-09

Adds the **LLM** section of the Public API — the service connection, groups, access keys,
the model catalog, the package and its plans, the usage and the request log — LLM in the
credits-only mode of a project without the Finances option, LLM tasks, and the services
connected to the project. Nothing published is removed.

### Added

- **LLM**: a method for every operation of the Public API `llm` section — the service
  connection (`GetLLMConnection`, `ConnectLLM`), groups (`GetLLMGroupList`, `GetLLMGroup`,
  `CreateLLMGroup`, `SetLLMGroupModels`, `SetLLMGroupTags`, `DisableLLMGroup`), access keys
  of version 2 (`GetLLMAccessKeyList`, `GetLLMAccessKey`, `IssueLLMAccessKey`,
  `RevealLLMAccessKeySecret`, `LockLLMAccessKey`, `UnlockLLMAccessKey`,
  `DeleteLLMAccessKey`, `SetLLMAccessKeyTags`), the model catalog (`GetLLMModelList`,
  `GetLLMModel`), the package and its plans (`GetLLMPackage`, `GetLLMPackagePlanList`), the
  usage (`GetLLMUsage`) and the request log (`GetLLMRequestList`). Every operation with a
  task has its `...AndWait` variant; `CreateLLMGroupAndWait` and `IssueLLMAccessKeyAndWait`
  return the created group and key. Identifiers are `entities.LLMGroupID`,
  `entities.LLMAccessKeyID` and `entities.LLMModelID`; closed sets are named string types
  that grow by addition; fields the API may leave out are pointers, so a group being
  created and a key being issued decode without `ID`. Requests validate before they are
  sent: names required and at most 128 characters, the whole model and tag sets non-nil,
  the usage period `From`/`To` required `YYYY-MM-DD`, `To` not earlier than `From`, at
  most 366 days, a known `GroupBy`. The secret of a key is handed out once. The `llm`
  example walks connection, group, key and secret.
- **LLM** for a project without the Finances option — usage in credits only: the money
  fields are left out and decode as nil — the price, the discount and the currency of a
  package plan (`LLMPackagePlan`, its `CurrentMonth.Price`) and of a package
  (`LLMPackage`), the credit price and the tax label of the current package
  (`LLMCurrentPackage`; its `Currency` is empty), as well as the costs and the credit
  price of the usage, the models and the groups. `LLMPackagePlan.Source` tells a package
  of the partner tariff (`catalog`) from an individual package of the project
  (`individual`). A package carries the choice of what happens once it is used up and the
  pay-as-you-go limit (`LLMPackage.ExhaustedPackageMode`,
  `LLMPackage.PayAsYouGoLimitCredits`); `LLMCurrentPackage` repeats them for the current
  package, and without a package reports `continue_pay_as_you_go` with no limit. A group
  and a key of a project suspended by its LLM quota report
  `suspended_by_project_quota` instead of `active`; the current package reports the stop
  with the reason `project_quota_exhausted`.
- `GetTask` and the task wait read LLM tasks (`llm{N}`); `entities.TaskResourceLLMGroup`
  and `entities.TaskResourceLLMAccessKey` name the resources they report.
- `GetProjectServices` reads the project ID of the API key and the services connected to
  the project with their state (`GET /api/v1/project/services`), with no permission
  required in the project. `entities.ProjectService` grows by addition: a value without a
  constant is still valid; `entities.ProjectServiceState` is `active` or `maintenance`.

## [1.4.0] - 2026-11-06

Adds the **project consumption** reads — by service, by resource, by day. Nothing
published is removed.

### Added

- **Project consumption**: what the project was charged over a period —
  `GetProjectConsumption` (total and amounts by service), `GetProjectConsumptionResources`
  (amounts by root resource, optionally of one `entities.ConsumptionService`) and
  `GetProjectConsumptionDaily` (amounts by day, a day without charges carries 0). The
  period is `entities.ConsumptionPeriodRequest` (`From`/`To`, `YYYY-MM-DD`, inclusive;
  a nil period or an empty date takes the API default — the first day of the current
  month, today); its `Validate()` rejects a malformed date and `To` earlier than `From`
  before any request is sent. Every response carries `From`, `To`, `TimeZone`,
  `Currency`, `Total` and `IsFinal`. `Service` and `Type`
  (`entities.ConsumptionResourceType`) are closed sets that grow by addition; `ID` and
  `Name` of a resource are `*string` and nil when the API leaves them out — a resource
  not addressable through the Public API, or one without a name of its own. The `meta`
  example reads all three.

## [1.3.1] - 2026-10-13

The tree of 1.3.0 under a new tag; nothing changed.

## [1.3.0] - 2026-10-08

Adds the **vStack server backup** and **one-click application** surfaces — backup
storages, the backup service of a server and its restore points; the application catalog
with parameters, applications in a server order, installations in the server response —
and raises the default wait for a task to one hour (see Changed). Nothing published is
removed.

### Added

- **vStack server backup**: the backup storages available to a server order
  (`GetBackupStorageList`) and to a server (`GetServerBackupStorages`) together with
  the partner's schedule limits; the backup service of a server — read
  (`GetServerBackup`), enable, update the schedule and disable (the copies are
  deleted with the service); restore points — list, a manual copy, restore over the
  server, restore into a new server nearby and delete. Every mutating operation has
  its `...AndWait` variant; `CreateServerBackupRestorePointAndWait` returns the new
  restore point.
- `Backup` on `CreateServerRequest`: a server order enables the backup service with
  the given schedule.
- `ErrBackupRestorePointFailed` and `IsBackupRestorePointFailed`: the task of a manual
  copy completes even when the platform fails to take the copy, and
  `CreateServerBackupRestorePointAndWait` reports such a copy with this error.
- **Application catalog with parameters.** `entities.Application` carries what an entry
  asks for and what it offers: `Parameters` (`[]entities.ApplicationParameter` — `Name`,
  `Required`, `Default`, `Secret` and `LLMKind`, the role of the parameter in language
  model access), `CredentialsMode` (the class of sign-in: `ServicePassword`,
  `NoPasswordInTemplate`), `RecommendedCPU`, `RecommendedRamMB`, `RecommendedStorageMB`,
  `LLMKeyEnabled` (the platform can issue a language model key for this application),
  `Category` and `DocumentationURL`. `Images` and `GetApplications` are unchanged;
  a response that carries no collection decodes to an empty list.
- **Applications with parameters in a server order.**
  `entities.CreateServerRequest.Applications` (`[]entities.ApplicationSpec`) carries a
  catalog entry id, the parameter values by name and `IssueLLMKey`, the request for a
  platform language model key. It supersedes the flat `ApplicationIDs`, which stays
  published: while `Applications` is not empty, `application_ids` is not applied.
  `Validate()` rejects a position without an id and a parameter with an empty name, and
  names the position in the message.
- **Installations in the server response.** `entities.Server.ApplicationInstallations`
  (`[]entities.ApplicationInstallation`) is the outcome of every application ordered with
  the server: `State` (`Installing`, `Installed`, `Failed`), `OutcomeReason`,
  `InstalledAt`, `Addresses`, `Components` (name, `Kind`, the platform's
  `ObservedStatus`, address), the application sign-in (`AppLogin`, `AppPassword`) and
  `LLMKeyID`. A failed installation is an outcome of a successful order: the create task
  completes once every install has reached a terminal state, whichever it is. The field
  is `nil` when the response carries no such block and non-nil empty when it carries an
  empty one.
- Error codes and predicates for the refusals a server order with applications can get:
  `APICodeApplicationNotFound` (-19053), `APICodeApplicationLLMKeyDisabled` (-19968),
  `APICodeApplicationRequiredParameterNotSet` (-19969) and
  `APICodeApplicationParameterNotDeclared` (-19988), with `IsApplicationNotFound`,
  `IsApplicationLLMKeyDisabled`, `IsApplicationRequiredParameterNotSet` and
  `IsApplicationParameterNotDeclared`. All four are 400s, so `IsNotFound` does not cover
  the first; the parameter name of the last two is in `RequestError.ErrorParams` under
  the name `Parameter`.
- `DefaultPollingTimeout` (one hour), the exported default behind
  `Config.PollingTimeout` (see Changed).
- The `application` example (`make example RESOURCE=application`): it reads the catalog
  of a location, orders a server with an entry, the values of its parameters and a
  language model key where the entry offers one, prints the installations of the server
  response and removes the server afterwards. `APPLICATION_LOCATION` and `APPLICATION_ID`
  choose where and what to order.
- Unit tests for the catalog and server domains: the parse of a real catalog response and
  of a server response with installations, the `Validate()` refusals of an order with
  applications, the wire shape of that order, and the four new error predicates.

### Changed

- **The default wait for a task is one hour, up from 2 minutes.** This is a change of
  behaviour for every consumer of the SDK, not only for orders with applications: an
  `...AndWait` / `Wait*` call left on the default now spends up to an hour on a single
  task before reporting a timeout, where it used to give up after 2 minutes. Code that
  relied on the shorter wait to fail fast has to set `WithPollingTimeout` itself. The new
  value is the budget the panel gives a vStack task, inside which the machine is built
  and, when applications are ordered, installed: the SDK waits for the task, so its
  patience is that of the task. The default now sits above the VMware floor
  `VmwareTaskWaitDefaultTimeout` (30 minutes), so VMware waits left on the default run up
  to an hour too, where they used to stop at 30 minutes. The same default bounds the
  deletion polling of `DeleteDomainAndWait` and `DeleteDomainRecordAndWait`, which waits
  for a 404 rather than for a task: left on the default it now polls for up to an hour
  before reporting the domain or record still there.
- **The two defaults of the same setting are now one.** `NewConfig` applied 2 minutes and
  the normalization of a zero or negative `PollingTimeout` applied 5, so the wait a caller
  got depended on which of the two paths built the config; both now take
  `DefaultPollingTimeout`. `WithPollingTimeout` and the VMware floor
  `VmwareTaskWaitDefaultTimeout` (30 minutes) are unchanged: a `PollingTimeout` below that
  floor is still raised for VMware waits.


## [1.2.0] - 2026-09-10

Adds support for the **VMware Cloud** service and brings the base task model up to
the unified model the API publishes.

The release is additive: nothing published is removed, and the declarations that
describe routes the Public API does not serve are marked deprecated instead (see
Deprecated).

### Added

- **VMware Cloud servers**: order (with a dry-run `VerifyVmwareServer`), read, resize,
  rename, change the guest hostname, copy, rebuild, delete, and the five power actions
  (on, off, graceful shutdown, reboot, reset).
- **VMware Cloud server sub-resources**: data volumes, the per-server snapshot, network
  interfaces, and the server firewall.
- **Nested hypervisor on a VMware Cloud server.** `nested_hypervisor` on
  `VmwareServer` (list and get) and on `VmwareCreateServerRequest` (the type
  `VerifyVmwareServer` takes as well), plus `EnableVmwareServerNestedHypervisor` and
  `DisableVmwareServerNestedHypervisor` with their `...AndWait` variants. The switch
  is applied by a backend saga that power-cycles a running server; a server that is
  already off stays off. Switching to the state the server is already in is answered
  with no task at all: the raw methods return `(nil, nil)` and the `...AndWait` forms
  return the current server without waiting for anything.
- `NestedHypervisorSupported` on `VmwareLocation` (`GetVmwareLocationList`, and through
  the deprecated `VMwareLocation` alias). The capability belongs to a VDC, so the
  catalog reports it per location as "some VDC available to this project supports it",
  and two projects can see different values for the same location.
- Error codes and helpers for the refusals ordering and switching can hit:
  `APICodeVmwareOperationNotSupportedForGpuServer` (-8149 — nested hypervisor and a
  GPU allocation are mutually exclusive), `APICodeVmwareServerIsSuspended` (-8154) and
  `APICodeVmwareNestedHypervisorNotSupportedInLocation` (-8155), with the matching
  `IsVmwareOperationNotSupportedForGpuServer`, `IsVmwareServerSuspended` and
  `IsVmwareNestedHypervisorNotSupportedInLocation`.
- **VMware Cloud networks**: isolated, routed and public networks, editing, deletion,
  and attaching servers in a batch.
- **VMware Cloud edge gateway** (routed networks): firewall, NAT, IPsec VPN and the
  uplink bandwidth (`UpdateVmwareEdgeBandwidth`, `UpdateVmwareEdgeBandwidthAndWait`,
  `entities.VmwareUpdateEdgeBandwidthRequest`).
- **VMware Cloud catalogs**: locations (each carrying its disk types and their size
  limits), OS images with a GPU filter, and GPU slicing profiles.
- `...AndWait` variants for every VMware mutator that starts a background task. They
  return the resulting entity where the API makes it identifiable and a plain error
  otherwise. `DeleteVmwareServerAndWait` and `DeleteVmwareNetworkAndWait` additionally
  wait for the object to disappear, because the task alone can complete while it is
  still readable.
- Resource-state waiters for callers that need the resource itself to be ready rather
  than just the task: `WaitVmwareServerState`, `WaitVmwareServerActive`,
  `WaitVmwareServerGone`, `WaitVmwareNetworkState`, `WaitVmwareNetworkActive`,
  `WaitVmwareNetworkGone`.
- `VmwareTaskID`, a task reference distinct from the base `TaskID`, plus
  `WaitVmwareTaskRef`, `IsVmwareTaskID` and `VmwareTaskIDPrefix`. VMware tasks and base
  tasks share the `GET /tasks/{id}` endpoint but answer with structurally different
  bodies, so the two families are kept apart by type.
- `VmwareTask` follows the unified Task model: the status is in `State` (wire field
  `is_completed`, PascalCase enum), and the resources it touched are listed in
  `Resources` (`[]VmwareTaskResource`) instead of dedicated id fields. `NetworkID()`
  and `ServerID()` read the created resource id out of `Resources`; `ResourceID` is
  the general accessor.
- `VmwareTaskWaitDefaultTimeout` (30 minutes), the floor `WaitVmwareTask` applies
  instead of the 2-minute `PollingTimeout`. VMware operations are long and vary widely
  in duration — the same server order has been measured at 4.5 and 21.5 minutes, and
  two rebuilds of the same server at 4.5 and 24.5 minutes. `WithPollingTimeout` raises
  the wait above the floor but cannot lower it; use `WaitVmwareTaskWithTimeout` for
  that.
- `RequestError.ErrorParams`, the parsed `error_params` block the API attaches to an
  error to point at the field or list element that failed. This is the only way to tell
  which element of a batch operation was rejected.
- Error helpers and codes: `IsInvalidLocation` and `APICodeDCLocationDoesNotExist`
  (`IsNetworkInUse`, `IsVmwareNoFreePublicNetwork`, `APICodeVmwareNoFreePublicNetwork`
  and `APICodeVmwareInvalidPublicNetworkCapacity` arrived in `[1.1.3]`).
- `entities.VmwareNetwork.EdgeExternalIP` (`edge_external_ip`), the external address of
  the network's edge gateway. It is what a DNAT rule's `original_ip` is normalized to,
  and the network read is the only operation of the contract that publishes it.
- Constants for the VMware enums: server and network states, network types, server and
  edge firewall actions and traffic directions, NAT rule types, VPN encryption types and
  Diffie-Hellman groups, image GPU filter values.
- Runnable examples covering every exported `Vmware*` method: `vmware_meta`,
  `vmware_server`, `vmware_network`. Each provisions what it needs, removes it
  afterwards, and prints a pass/fail tally.
- Unit tests for the VMware task-id handling, path building, input validation and all
  request `Validate()` methods.
- **VMware Cloud nested virtualization**: `EnableVmwareServerNestedHypervisor` and
  `DisableVmwareServerNestedHypervisor` with their `...AndWait` pairs, the
  `NestedHypervisor` field on `VmwareServer` and `VmwareCreateServerRequest`, and
  `VmwareLocation.NestedHypervisorSupported`, which says where the feature is offered.
  An idempotent call creates no task and answers with an empty `*VmwareTaskID`.
- The unified task model on `entities.TaskResponse`: `Type`, `ProgressPercent`,
  `Completed` and `Resources` (`[]TaskResource`). `Resources` is the complete list of
  what a task touched and the only place some resources appear at all — a DNS `ptr`
  record and a K8s cluster have no field of their own. `ResourceID` reads one out.
- `TaskState*` and `TaskResource*`, the single registry of task states and resource
  types. The `VmwareTaskState*` / `VmwareTaskResource*` names are defined as these
  constants, and `entities.VmwareTaskResource` now names `entities.TaskResource`.
- `TaskResponse.IsTerminal`, `IsSucceeded` and `IsFailed`. `is_completed` is a
  five-member enum, not a boolean.
- `AlreadyCompletedTaskID` and `IsAlreadyCompletedTaskID`: the synthetic
  `already_completed_task` id that a synchronous vStack delete returns with
  `?return_task=true`. The wait answers it without a request.

### Changed

- `GetTask` accepts a task id of **any** family, VMware (`vmw{N}`) included, and
  `entities.TaskResponse` decodes all of them: the unified part of the model is the same
  for every service, and the legacy per-resource fields a service does not send stay
  empty. The reason the VMware id used to be rejected does not hold on the current
  contract — a VMware task carries no numeric `server_id`/`network_id`, and
  `is_completed` is always a PascalCase string. `GetVmwareTask` still returns the
  VMware-typed model, whose `ServerID`/`NetworkID` hand back ints. This is a widening;
  no previously working call changes behaviour.
- **Waiting** for a VMware task through the base helpers is still refused, now by the
  wait itself rather than as a side effect of `GetTask`: VMware tasks routinely outrun
  the base `PollingTimeout`. Use `WaitVmwareTask`.
- The base wait leaves its loop on **any** terminal state. `TaskState` has five members
  and `Canceled` is terminal, so a canceled task used to be polled until the wait timed
  out instead of being reported. The error wraps `ErrTaskFailed` and names the state.
- `entities.TaskResponse.KubernetesClusterID` reads `k8s_cluster_id`. The tag was
  `cluster_id`, which no task DTO publishes, so the field was never filled.
- The per-resource `TaskResponse` id fields are marked deprecated, matching the API,
  which marks them `[Obsolete("use resources[]")]`. They are still filled and still
  published. `KubernetesNodeGroupID` is deprecated outright: no task of any service
  carries a node group id, so the field never had a wire counterpart.
- `GetVMwareImages` sends the real GPU filter, `gpu=required`. It sent
  `gpu_only=true`, which is not a declared parameter of the endpoint and was dropped:
  asking for GPU-only images answered with every image.
- `WaitVmwareTask` logs when a configured `PollingTimeout` below the VMware floor is
  raised, so the effective wait is discoverable from the log.
- Documented previously undocumented exported declarations (`RetryReason.String`,
  `DefaultRetryPolicy`, `ValidationError`, `NewValidationError`, `CreateNetworkRequest`,
  `UpdateNetworkRequest`, `CreateServerTagRequest`).

### Deprecated

Nothing is removed — every declaration below stays published and keeps compiling.

- `GetVMwareLocations`, `GetVMwareImages` and `GetVMwareGPUModels`, in favour of
  `GetVmwareLocationList`, `GetVmwareImageList` and `GetVmwareGPUModelList`.
- `GetVMwareDiskTypes` and `GetVMwareStorageProfiles`, with
  `ListVMwareDiskTypesResponse`, `ListVMwareStorageProfilesResponse` and
  `entities.VMwareStorageProfile`. `/vmware/disk-types` and `/vmware/storage-profiles`
  exist only under the AdminV2 prefix; through the Public API both answer 404. Disk
  types travel inside the location (`VmwareLocation.DiskTypes`); storage profiles are
  not published at all.
- `entities.VMwareDiskType`, in favour of `entities.VmwareLocationDiskType`. Its fields
  (`ID`, `MinGB`, `MaxGB`, `StepGB`, `StartValueGB`) do not match the wire — the
  contract publishes disk types inside a location, without an id and in megabytes — so
  they decode to zero.
- `entities.VMwareLocation` now names `VmwareLocation`, so it gains `DiskTypes` and
  `NestedHypervisorSupported`; its three previous fields are unchanged.

### Notes for VMware Cloud users

Behaviour of the service API that the SDK cannot paper over, and that a control loop
such as a Terraform provider has to account for:

- **Edge bandwidth is the network's bandwidth.** `UpdateVmwareEdgeBandwidth` and
  `EditVmwareNetwork` write the same field, and it is read from
  `VmwareNetwork.BandwidthMbps` — the edge endpoint publishes no read. Against a
  platform deployment older than the release that fixed `PUT /edge/bandwidth`, that
  endpoint completes its task without persisting anything; use `EditVmwareNetwork`
  there.
- **A completed task is not a settled resource.** After a rebuild the replaced server
  stays readable in state `deleting` for minutes. Use the resource-state waiters.
- **A create has happened even if the wait fails.** `CreateVmwareServerAndWait`,
  `CopyVmwareServerAndWait` and `RebuildVmwareServerAndWait` name the new server in
  their error for that reason. When losing track of a server would matter, use the
  two-step form, which returns the id directly.
- **Some mutations are answered synchronously**, with no task — editing an isolated
  network, for one. Those methods return `(nil, nil)`; a nil `*VmwareTaskID` means
  "done, nothing to await", not an error.
- **Round-trip asymmetries.** `computer_name` is stored upper-cased;
  `diffie_hellman_group` is written lower case and read back upper case; a DNAT rule's
  `original_ip` is replaced with the edge external address; `peer_network` is written as
  one subnet and read back as the `peer_subnets` list. Compare these
  case-insensitively, or do not treat the written value as the expected state.
- **`bandwidth_mbps` on a NIC** can only be changed for a NIC on a shared/public
  network; on a client-network NIC the field is refused. There, `ip` is the editable
  field, and only when the network has DHCP disabled.
- **The API serializes changes per object.** A second mutation on the same server or
  network while the first is still running is rejected with `APICodeConflict` (-4000),
  which the client retries automatically.

## [1.1.3] - 2026-08-20

### Fixed

- **`v1.1.2` does not build; this release is the fix.** Four error declarations were
  lost in a merge before `v1.1.2` was tagged while their callers stayed: on that tag
  `go build ./...` fails with `undefined: sdk.IsVmwareLocationNotFound`,
  `undefined: sdk.IsNetworkInUse` and `undefined: sdk.IsVmwareNoFreePublicNetwork`
  in `examples/`. Restored here as `IsNetworkInUse`, `IsVmwareNoFreePublicNetwork`,
  `APICodeVmwareNoFreePublicNetwork` (-12043) and
  `APICodeVmwareInvalidPublicNetworkCapacity` (-12042); the dangling
  `IsVmwareLocationNotFound` reference was pointed at the helper that does exist,
  `IsInvalidLocation`. Pin `v1.1.3` or later — `v1.1.2` is unusable.

## [1.1.2] - 2026-08-19

Adds support for the **VMware Cloud** service. This is new surface only — no
previously published type or method was removed or renamed.

> **Do not pin this tag.** `go build ./...` fails on it; use `v1.1.3`. The version
> number is also irregular for the content: a whole new service arrived in a patch
> bump from `1.1.0`, and `1.1.1` was never released. Both are recorded rather than
> rewritten — the tag is published.

## [1.1.0] - 2026-08-14

### Added

- `WaitGatewayActive`, `WaitGatewayActiveWithTimeout` and `WaitGatewayTaskCompletion`:
  a gateway stays busy for a while after its task has completed, so the task alone is
  not a safe point to start the next change from.
- `ErrTaskFailed` and `IsTaskFailed` — a backend task that finished in a failed state,
  told apart from a transport error.

### Changed

- A failed rule-set task is retried once, and the rule-set payload is validated
  before the request goes out.
- Every gateway `...AndWait` method now waits for the gateway to become active, not
  just for its task to complete. Documented after the fact: this changelog was
  introduced later, and the release carried no entry — the entry was reconstructed
  from `v1.0.1..v1.1.0` (`a5c4f9a`).

## [1.0.1]

See the repository history for releases before this changelog was introduced.
