# Architecture

This plugin is a CloudQuery source. The interesting part is not the CloudQuery
shell — that is a thin `serve.Plugin` around a scheduler — but how MWS models
become columns, and how one list of projects becomes the multiplexer for
everything else.

## Resource shape

Every MWS resource is a Kubernetes-style envelope: `kind`, `metadata`, `spec`,
`status`. `metadata.id` is the primary key and an absolute path
(`rm/projects/my-project`, `compute/projects/my-project/virtualMachines/vm-1`).

The generated Go models wrap almost every interesting field:

- identifiers and references keep the path in an unexported field
- quantities (`ByteSize`, `Throughput`, …) keep amount and unit unexported
- addresses (`IPAddress`, `CIDRAddress`) do the same
- `optional.Optional[T]` would otherwise expand into `value` / `set` / `null`

`client.TransformResource` walks the struct, hoists metadata to top-level
columns, prefixes everything else with `spec_` / `status_`, and maps those
wrappers onto Arrow types. Slices of structs stay JSON: that is where a child
table belongs, not a column. Fields the SDK marks as secrets
(`sensitive.Sensitive`, detected via `slog.LogValuer`) get no column at all.

References and identifiers are stored as the SDK's absolute path
(`IDPath()` / `ID()`): `vpc/projects/my-project/networks/net-1/addresses/addr-1`,
never the relative `Path()` the server may have written. That applies to
scalar `*_ref` columns and to refs nested inside JSON, so a NIC blob joins
`mws_vpc_addresses.id`. A name-only ref is completed from the project the
row was multiplexed for when the SDK can fill the rest; otherwise the wire
value is kept. Plain strings that happen to look like paths (for example
`usages.resource`) are left as the API sent them.

## Hierarchy

`ListProjectsV3` discovers organizations and the parent folder of each
accessible project. The spec filters select projects and their ancestors.
The folder inventory calls `ListFolders` once per discovered organization
and filters the results before resolving folder role bindings. With a
`project_ids` filter, it includes only the selected projects' folders.
Otherwise, `folder_ids` can also select empty folders. User federations
belong to organizations and workload federations belong to projects.
Both list their providers as child tables.

A project that never enabled a service answers 403 or 404. `Client.Skip`
treats those as empty rather than fatal, otherwise a full sync would never
finish. The cost is that a missing IAM role looks the same as an unused
service; every skip is logged.

## Adding a table

A listable SDK type is one file under `resources/<service>/`:

```go
func Disks() *schema.Table {
    return &schema.Table{
        Name:        "mws_compute_disks",
        Description: "Disks of every synced project",
        Resolver:    fetchDisks,
        Multiplex:   client.ProjectMultiplex(),
        Transform:   client.TransformResource(&computemodel.DiskOptionalResponse{}),
        Columns:     client.ProjectHierarchyColumns(),
    }
}
```

Register it in `plugin/tables.go`. Nested listings take the parent name from
`client.ParentResourceName` and use `client.ChildColumns("cluster_id")` (or
`network_id`, `secret_id`, …). Listings without a page token use
`client.Fetch` instead of `client.List`.

A table whose model has no `metadata.id` — Kubernetes release channels and
versions, Kafka versions, queue topic partitions — spells its columns out
by hand and puts `project_id` (and the parent, where there is one) in the
primary key.

## What this plugin does not cover

Object Storage lacks a listable SDK client. Artifact Registry exposes role
bindings without a way to enumerate their parent registries and repositories.
The same limitation applies to Metastore namespace, table and view bindings.

The SDK cannot list organizations or their members directly. IAM settings
and organization role bindings depend on discovery through accessible
projects. Billing accounts and monitoring metrics also lack inventory lists.

ALB requests accept a page size, but the v0.34.0 response types omit the
next-page token. Each ALB resolver requests one page of 1,000 items.

Endpoints that only `Get` a single object, or that perform an action
(switchover, decrypt, issue a token), are not tables.
