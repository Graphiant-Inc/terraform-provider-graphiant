# Graphiant Terraform Provider

[![Go Version](https://img.shields.io/badge/go-1.26.11+-blue.svg)](https://golang.org/dl/)
[![Terraform](https://img.shields.io/badge/terraform-1.0+-844FBA.svg)](https://developer.hashicorp.com/terraform/downloads)
[![Terraform Plugin Framework](https://img.shields.io/badge/terraform--plugin--framework-1.19-844FBA.svg)](https://developer.hashicorp.com/terraform/plugin/framework)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![Documentation](https://img.shields.io/badge/docs-latest-brightgreen.svg)](https://docs.graphiant.com/docs/graphiant-terraform-provider)
[![Tests](https://github.com/Graphiant-Inc/terraform-provider-graphiant/actions/workflows/test.yml/badge.svg)](https://github.com/Graphiant-Inc/terraform-provider-graphiant/actions/workflows/test.yml)
[![Lint](https://github.com/Graphiant-Inc/terraform-provider-graphiant/actions/workflows/lint.yml/badge.svg)](https://github.com/Graphiant-Inc/terraform-provider-graphiant/actions/workflows/lint.yml)

Infrastructure as Code for [Graphiant Network-as-a-Service (NaaS)](https://www.graphiant.com),
built on [`terraform-plugin-framework`](https://developer.hashicorp.com/terraform/plugin/framework)
and backed directly by the [`graphiant-sdk-go`](https://github.com/Graphiant-Inc/graphiant-sdk-go)
client and models.

Refer to [Graphiant Docs](https://docs.graphiant.com) to get started with Graphiant NaaS offerings.

> [!TIP]
> **Start with Automation Workflows.** For network configuration, use
> [`graphiant_playbook_config`](docs/resources/playbook_config.md) and
> [`graphiant_playbook_job`](docs/resources/playbook_job.md). Each catalog
> bundle (System, Network, Services, Gateway Services, Policies, Routing,
> System Objects, Data Exchange, Data Exchange Local) runs the
> [graphiant-playbooks](https://github.com/Graphiant-Inc/graphiant-playbooks)
> modules as a managed service, and those modules already handle the
> underlying device, policy and routing APIs. You describe the change in YAML.
> Graphiant validates it, runs a mandatory dry-run and deploys only after you
> approve, with every run recorded in one audit log. That covers far more of
> the platform than the individual resources below, including the BGP,
> interface, NAT/security/traffic policy, site-to-site VPN and other device
> config domains that `graphiant_device_config` doesn't expose. Use the
> lower-level resources only for objects no bundle covers yet. See
> [How-to: run an automation workflow](#how-to-run-an-automation-workflow).

## Graphiant API Authentication

This provider authenticates to the Graphiant API using an **access token** or
**username/password** — the same credentials used across Graphiant's
[Ansible collection](https://github.com/Graphiant-Inc/graphiant-playbooks) and SDKs.

```bash
# Set the Graphiant API endpoint URL (optional — defaults to https://api.graphiant.com)
export GRAPHIANT_API_HOST="https://api.graphiant.com"
```

### Option 1: Set a Graphiant API access token

```bash
# Fetch a Graphiant API access token using the graphiant CLI
graphiant login
source ~/.graphiant/env.sh

# Verify the variable is set without printing its value
[ -n "$GRAPHIANT_ACCESS_TOKEN" ] && echo "GRAPHIANT_ACCESS_TOKEN is set"
```

The provider accepts `access_token` in the provider block and honors
**`GRAPHIANT_ACCESS_TOKEN`** when set — it takes precedence over
username/password (see [Authentication resolution](#authentication-resolution)
below).

### Option 2: Set Graphiant portal user login credentials

```bash
# Add to your shell profile (~/.zshrc, ~/.bashrc, etc.) or export for the session
export GRAPHIANT_USERNAME="your_username"
export GRAPHIANT_PASSWORD="your_password"

# Verify the variables are set without printing their values. Avoid echoing them
# or piping env through grep — that exposes secrets.
[ -n "$GRAPHIANT_USERNAME" ] && echo "GRAPHIANT_USERNAME is set"
[ -n "$GRAPHIANT_PASSWORD" ] && echo "GRAPHIANT_PASSWORD is set"
```

Pass `username`/`password` (or your secrets-manager equivalents) into the
provider block as needed.

### Authentication resolution

The provider resolves credentials in this order (see
[`internal/provider/provider.go`](internal/provider/provider.go) and
[`internal/provider/client.go`](internal/provider/client.go)):

1. `access_token` (provider block) — used as-is as a bearer token.
2. `username`/`password` (provider block) — exchanged for a token via the
   Graphiant login endpoint.
3. `GRAPHIANT_ACCESS_TOKEN`, or `GRAPHIANT_USERNAME` + `GRAPHIANT_PASSWORD`
   (environment) — same resolution, read from the environment via the SDK's
   own `graphiant_sdk.AuthorizationBearerFromEnvOrLogin`.

| Provider attribute | Environment variable                    | Sensitive |
|---------------------|------------------------------------------|-----------|
| `host`              | `GRAPHIANT_API_HOST` or `GRAPHIANT_HOST` | no        |
| `access_token`      | `GRAPHIANT_ACCESS_TOKEN`                 | yes       |
| `username`          | `GRAPHIANT_USERNAME`                     | no        |
| `password`          | `GRAPHIANT_PASSWORD`                     | yes       |

See [SECURITY.md](SECURITY.md) for credential-handling guidance.

## 📚 Documentation

- **Official documentation**: [Graphiant Docs](https://docs.graphiant.com) —
  product context for the NaaS offerings this provider manages.
- **Provider guide**: [Graphiant Terraform Provider](https://docs.graphiant.com/docs/graphiant-terraform-provider)
- **REST API reference**: [Graphiant Portal REST API](https://docs.graphiant.com/docs/graphiant-portal-rest-api)
- **Go SDK**: [graphiant-sdk-go](https://github.com/Graphiant-Inc/graphiant-sdk-go) —
  the client this provider is built on.
- **Terraform Plugin Framework**: [developer.hashicorp.com](https://developer.hashicorp.com/terraform/plugin/framework)
- **Terraform Registry**: [Graphiant Provider on the Terraform Registry](https://registry.terraform.io/providers/Graphiant-Inc/graphiant/latest) —
  install instructions, version history, and generated docs.
- **Provider reference docs**: generated under [`docs/`](docs/) via
  `tfplugindocs` — see [Full documentation](#full-documentation) below.
- **Changelog**: [CHANGELOG.md](CHANGELOG.md) — version history and release notes.
- **Security policy**: [SECURITY.md](SECURITY.md) — security best practices
  and vulnerability reporting.

## Features

### Key features

- **Automation Workflows first** — `graphiant_playbook_config` and
  `graphiant_playbook_job` give you the graphiant-playbooks modules as a managed
  service, covering most configuration domains through one validated,
  dry-run-then-approve workflow instead of one resource per API. This is the
  recommended way to manage network configuration with this provider.
- **No codegen** — every resource/data source is hand-written directly
  against `graphiant-sdk-go` request/response structs, verified field by
  field rather than generated from a spec.
- **Composite import IDs where needed** — resources whose `Read` needs more
  than the primary id (e.g. `graphiant_device_config`,
  `graphiant_alert_integration`) implement a documented `"<a>:<b>"` import
  id instead of silently breaking `terraform import`.
- **Explicit scope boundaries** — every domain this provider doesn't cover
  (yet) is called out in the relevant resource's schema description, not
  silently dropped.
- **Full acceptance-test coverage** — every resource and data source has a
  `TestAcc*` test exercising create/read/update/import against a live
  tenant, gated on `TF_ACC=1` and credentials (see [Testing](#testing)).
- **Flexible auth** — a static bearer token or a username/password pair,
  configurable via the provider block or environment variables (see
  [Graphiant API Authentication](#graphiant-api-authentication) above).

### Resource & data source coverage

The SDK covers roughly a thousand Graphiant REST endpoints; this provider
currently exposes a core CRUD set, chosen for having well-defined
create/read/update/delete endpoints:

- **Sites** (`graphiant_site`) — name, notes, location, route tag.
- **IAM users** (`graphiant_user`) — the API has no general profile-update
  endpoint, so every configurable field forces recreation on change.
- **IAM groups** (`graphiant_group`) — permissions and member management.
- **Global app lists** (`graphiant_app_list`) — named groups of apps for policies.
- **Custom apps** (`graphiant_custom_app`) — URL/IP/port-based app matches.
- **Global content filters** (`graphiant_content_filter`) — domain-category
  blocking rules scoped to all sites or a site list.
- **Global site lists** (`graphiant_site_list`) — reusable groups of sites or route tags.
- **Enterprise/MSP** (`graphiant_enterprise`) — enterprise and MSP tenants,
  including credits/billing (`credit_limit`, `enterprise_contract`) — the API
  has no standalone credits resource.
- **Gateway service** (`graphiant_gateway`) — region/VRF-scoped gateways:
  site-to-site IPsec VPN (multi-peer `ipsec_gateway_peers` or single-peer
  `ipsec_gateway`, with BGP or static routing) and cloud connections (AWS,
  Azure, GCP, OCI).
- **Data exchange — public VIF** (`graphiant_public_vif`) — gateway Public VIF
  services.
- **Data exchange — local** (`graphiant_extranet`) — intra-tenant route-sharing
  policies between segments/sites.
- **Data exchange — partner** (`graphiant_b2b_producer_service`,
  `graphiant_b2b_customer`, `graphiant_b2b_match`, `graphiant_b2b_consumer`) —
  the B2B peer-to-peer/client-to-server workflow: producer service → customer
  invite → match → consumer accept.
- **Software rollouts** (`graphiant_software_rollout`) — upgrade rollout
  campaigns.
- **Device activation & decommission** (`graphiant_device_bringup`,
  `graphiant_device_decommission`) — action-shaped resources (see their
  descriptions for what "delete" does and doesn't do).
- **Data assurance** (`graphiant_assurance_global`,
  `graphiant_assurance_classified_application`) — SLA assurance config and
  custom app classification rules. ~20 time-windowed analytics report
  endpoints in this domain are intentionally not exposed (see below).
- **Alerts** (`graphiant_alert_integration`, `graphiant_alert_notification`) —
  delivery integrations (Zendesk/Slack webhook/PagerDuty/Opsgenie/Opsramp) and
  notification routing config.
- **Route tags** (`graphiant_route_tag`) — enterprise route tags; create+delete
  only, no update endpoint exists.
- **Device config** (`graphiant_device_config`) — pushes device configuration
  via the same generic endpoint (`V1DevicesDeviceIdConfigPut`) that
  graphiant-playbooks' Ansible modules use for BGP/interfaces/NAT policy/
  traffic policy/site-to-site VPN/etc. This resource only covers
  `maintenance_mode` and, on edge devices, the `*_enabled` toggles — the
  fields that round-trip cleanly on read. It does not cover those other
  config domains; see its schema description for why.
- **LAN segments** (`graphiant_lan_segment`) — global LAN segments;
  create+delete only, no update endpoint exists.
- **Automation Workflows** (`graphiant_playbook_config`,
  `graphiant_playbook_job`) — Graphiant's managed playbook service: stage a
  catalog bundle plus module YAML, run its mandatory dry-run, and deploy only
  after an explicit `approve = true` (the Manual Approval gate). Read-only
  companions: `graphiant_playbook_bundles`, `graphiant_playbook_module_slots`,
  `graphiant_playbook_templates`, `graphiant_playbook_configs`,
  `graphiant_playbook_jobs`, `graphiant_playbook_job`,
  `graphiant_playbook_job_logs`, `graphiant_playbook_job_snapshot`. See
  [How-to: run an automation workflow](#how-to-run-an-automation-workflow).
- **Devices (read-only)** — `graphiant_device` data source for a single
  onboarded edge device by ID. This provider does not manage device
  network configuration.
- **Edge/site monitoring (read-only)** — `graphiant_edges` (fleet summary),
  `graphiant_site_devices` (per-site device list with maintenance/VRRP
  state — the closest real proxy for "site health", which doesn't exist as
  a distinct endpoint).
- **Alerts (read-only)** — `graphiant_alert_records`, `graphiant_alert_rules`.
- **Troubleshooting/diagnostics (read-only)** — `graphiant_troubleshooting_device`,
  `graphiant_troubleshooting_site`. Diagnostic actions that are async
  (ping/traceroute/speedtest/packet-capture) or fire-and-forget (BGP reset,
  reboot, etc.) are not exposed — see below.
- **Routing (read-only)** — `graphiant_routing_policy`, `graphiant_prefix_set`
  (lookup by id — the API has no write path for either object at all).
- **Data assurance (read-only)** — `graphiant_assurance_flex_algos`,
  `graphiant_assurance_dnsproxy_entries` (the latter is read-only rather than
  a resource because its delete endpoint has no way to target a specific
  entry — see its schema description).
- **Reference lookups (read-only)** — `graphiant_domain_categories` (pairs
  with `content_filter`'s `rules[].domain_category_id`), `graphiant_regions`
  (pairs with `gateway`/`public_vif`/`device_config`'s region fields),
  `graphiant_ipsec_profiles`.

## Quick start

### Prerequisites

- [Go](https://go.dev/dl/) 1.26.11+ (only needed to build the provider yourself;
  see [Local development](#local-development))
- [Terraform](https://developer.hashicorp.com/terraform/downloads) 1.0+

### Example

```hcl
terraform {
  required_providers {
    graphiant = {
      source = "Graphiant-Inc/graphiant"
    }
  }
}

provider "graphiant" {
  # host, access_token, username, and password can also be set via
  # GRAPHIANT_API_HOST, GRAPHIANT_ACCESS_TOKEN, GRAPHIANT_USERNAME, and
  # GRAPHIANT_PASSWORD instead of being hardcoded here.
  host         = "https://api.graphiant.com"
  access_token = var.graphiant_access_token
}

resource "graphiant_site" "hq" {
  name  = "Headquarters"
  notes = "Managed by Terraform"

  location {
    address_line1 = "123 Main St"
    city          = "San Jose"
    state_code    = "CA"
    country_code  = "US"
  }
}

resource "graphiant_group" "network_admins" {
  name        = "network-admins"
  description = "Full network configuration access"

  permissions {
    network_configuration = "readWrite"
  }
}

resource "graphiant_user" "jane" {
  email      = "jane@example.com"
  first_name = "Jane"
  last_name  = "Doe"
  group_id   = graphiant_group.network_admins.id
}
```

> **Note:** to build against an unreleased change instead of the published
> version, use a [dev override](#local-development) pointing at a local build.

## Resources & data sources

| Type | Name | Notes |
|------|------|-------|
| Resource | `graphiant_site` | Create/update/delete sites |
| Resource | `graphiant_user` | Create/delete users; all configurable fields are force-new (no update endpoint) |
| Resource | `graphiant_group` | Create/update/delete IAM groups, permissions, and members |
| Resource | `graphiant_app_list` | Create/update/delete global app lists |
| Resource | `graphiant_content_filter` | Create/update/delete global content filters |
| Resource | `graphiant_custom_app` | Create/update/delete custom apps |
| Resource | `graphiant_site_list` | Create/delete global site lists; `name` is force-new (no update endpoint field) |
| Resource | `graphiant_enterprise` | Create/update/delete enterprise/MSP tenants, including credits/billing |
| Resource | `graphiant_gateway` | Create/update/delete gateways (site-to-site IPsec, multi- or single-peer; AWS/Azure/GCP/OCI cloud connections) |
| Resource | `graphiant_public_vif` | Create/update/delete Public VIF data exchange services |
| Resource | `graphiant_extranet` | Create/update/delete local (intra-tenant) data exchange policies |
| Resource | `graphiant_b2b_producer_service` | Create/update/delete a B2B partner producer service |
| Resource | `graphiant_b2b_customer` | Create/update/delete a B2B partner customer invite |
| Resource | `graphiant_b2b_match` | Create/update/delete a B2B partner match (customer ↔ producer service) |
| Resource | `graphiant_b2b_consumer` | Create/update/delete a B2B partner consumer accept; not importable (see its description) |
| Resource | `graphiant_software_rollout` | Create/update/delete software upgrade rollout campaigns |
| Resource | `graphiant_device_bringup` | Action-shaped: trigger a bulk device bringup/activation status |
| Resource | `graphiant_device_decommission` | Action-shaped: drive the hardware-return decommission workflow |
| Resource | `graphiant_assurance_global` | Create/update/delete a global SLA assurance config |
| Resource | `graphiant_assurance_classified_application` | Create/update/delete a data-assurance app classification rule |
| Resource | `graphiant_alert_integration` | Create/update/delete an alert delivery integration |
| Resource | `graphiant_alert_notification` | Create/update/delete alert notification routing config; `rule_id_list` is force-new |
| Resource | `graphiant_route_tag` | Create/delete an enterprise route tag; no update endpoint exists |
| Resource | `graphiant_device_config` | Push device config (maintenance_mode + edge `*_enabled` toggles) via the generic device-config endpoint |
| Resource | `graphiant_lan_segment` | Create/delete a global LAN segment; no update endpoint exists |
| Resource | `graphiant_playbook_config` | Create/update/delete an Automation Workflows playbook config (validated + staged) |
| Resource | `graphiant_playbook_job` | Run a playbook config: dry-run on create, deploy only once `approve = true` |
| Data source | `graphiant_device` | Look up one onboarded device by `id` (read-only) |
| Data source | `graphiant_edges` | Current edge device summary list, optionally filtered |
| Data source | `graphiant_site_devices` | Per-site device list with maintenance/VRRP state |
| Data source | `graphiant_alert_records` | Current top-level alert records |
| Data source | `graphiant_alert_rules` | The fixed alert rule catalog with enabled state |
| Data source | `graphiant_assurance_flex_algos` | Flex algo reference list |
| Data source | `graphiant_assurance_dnsproxy_entries` | Current DNS proxy filter entries (read-only — see its description) |
| Data source | `graphiant_troubleshooting_device` | Device health snapshot |
| Data source | `graphiant_troubleshooting_site` | Site status snapshot with per-edge state |
| Data source | `graphiant_routing_policy` | Global routing policies, looked up by `ids` |
| Data source | `graphiant_prefix_set` | Global prefix sets, looked up by `ids` |
| Data source | `graphiant_domain_categories` | Content-filter domain category catalog |
| Data source | `graphiant_regions` | Graphiant region catalog |
| Data source | `graphiant_ipsec_profiles` | Global IPsec profiles and their reference counts |
| Data source | `graphiant_playbook_bundles` | Automation Workflows catalog bundles |
| Data source | `graphiant_playbook_module_slots` | Module slots (module keys) of a catalog bundle |
| Data source | `graphiant_playbook_templates` | Starter playbook and sample module YAML for a bundle |
| Data source | `graphiant_playbook_configs` | Playbook configs (Pending Executions) with latest job status |
| Data source | `graphiant_playbook_jobs` | Playbook job history |
| Data source | `graphiant_playbook_job` | One playbook job, by `job_id` or latest for a `config_id` |
| Data source | `graphiant_playbook_job_logs` | Masked ansible logs for a job, optionally by phase |
| Data source | `graphiant_playbook_job_snapshot` | Config inputs (module files, playbook, tags) a job ran with, frozen at job creation |

## Examples

Every resource and data source has a runnable example under
[`examples/`](examples/), laid out the way `terraform-plugin-docs` (and the
Terraform Registry) expect:

```
examples/
├── provider/provider.tf
├── resources/graphiant_site/{resource.tf,import.sh}
├── resources/graphiant_user/{resource.tf,import.sh}
├── resources/graphiant_group/{resource.tf,import.sh}
├── resources/graphiant_app_list/{resource.tf,import.sh}
├── resources/graphiant_content_filter/{resource.tf,import.sh}
├── resources/graphiant_custom_app/{resource.tf,import.sh}
├── resources/graphiant_site_list/{resource.tf,import.sh}
├── resources/graphiant_enterprise/{resource.tf,import.sh}
├── resources/graphiant_gateway/{resource.tf,import.sh}
├── resources/graphiant_public_vif/{resource.tf,import.sh}
├── resources/graphiant_extranet/{resource.tf,import.sh}
├── resources/graphiant_b2b_producer_service/{resource.tf,import.sh}
├── resources/graphiant_b2b_customer/{resource.tf,import.sh}
├── resources/graphiant_b2b_match/{resource.tf,import.sh}
├── resources/graphiant_b2b_consumer/resource.tf
├── resources/graphiant_software_rollout/{resource.tf,import.sh}
├── resources/graphiant_device_bringup/resource.tf
├── resources/graphiant_device_decommission/resource.tf
├── resources/graphiant_assurance_global/{resource.tf,import.sh}
├── resources/graphiant_assurance_classified_application/{resource.tf,import.sh}
├── resources/graphiant_alert_integration/{resource.tf,import.sh}
├── resources/graphiant_alert_notification/{resource.tf,import.sh}
├── resources/graphiant_route_tag/{resource.tf,import.sh}
├── resources/graphiant_device_config/{resource.tf,import.sh}
├── resources/graphiant_lan_segment/{resource.tf,import.sh}
├── resources/graphiant_playbook_config/{resource.tf,import.sh}
├── resources/graphiant_playbook_job/{resource.tf,import.sh}
├── data-sources/graphiant_device/data-source.tf
├── data-sources/graphiant_edges/data-source.tf
├── data-sources/graphiant_site_devices/data-source.tf
├── data-sources/graphiant_alert_records/data-source.tf
├── data-sources/graphiant_alert_rules/data-source.tf
├── data-sources/graphiant_assurance_flex_algos/data-source.tf
├── data-sources/graphiant_assurance_dnsproxy_entries/data-source.tf
├── data-sources/graphiant_troubleshooting_device/data-source.tf
├── data-sources/graphiant_troubleshooting_site/data-source.tf
├── data-sources/graphiant_routing_policy/data-source.tf
├── data-sources/graphiant_prefix_set/data-source.tf
├── data-sources/graphiant_domain_categories/data-source.tf
├── data-sources/graphiant_regions/data-source.tf
├── data-sources/graphiant_ipsec_profiles/data-source.tf
├── data-sources/graphiant_playbook_bundles/data-source.tf
├── data-sources/graphiant_playbook_module_slots/data-source.tf
├── data-sources/graphiant_playbook_templates/data-source.tf
├── data-sources/graphiant_playbook_configs/data-source.tf
├── data-sources/graphiant_playbook_jobs/data-source.tf
├── data-sources/graphiant_playbook_job/data-source.tf
├── data-sources/graphiant_playbook_job_logs/data-source.tf
└── data-sources/graphiant_playbook_job_snapshot/data-source.tf
```

These are the same snippets `tfplugindocs` embeds in generated docs and on
the [Terraform Registry page](https://registry.terraform.io/providers/Graphiant-Inc/graphiant/latest) —
copy one directly into a `.tf` file to get started, or adapt the
[Quick start](#quick-start) example above.

## Full documentation

Per-attribute reference docs are generated from the resource/data-source
`Description` strings in `internal/provider/*.go` and the examples in
`examples/`, via [`tfplugindocs`](https://github.com/hashicorp/terraform-plugin-docs):

```bash
make docs
```

This writes `docs/index.md`, `docs/resources/*.md`, and `docs/data-sources/*.md`
— don't hand-edit those files. CI (`docs` job in
[lint.yml](.github/workflows/lint.yml)) fails a PR if `docs/` is out of sync.

## Testing

- **Unit tests** (`go test ./...`, no credentials needed) — validate every
  resource/data source's schema (`TestResourceSchemas`/
  `TestDataSourceSchemas`).
- **Acceptance tests** (`TestAcc*` in `internal/provider/*_test.go`) exercise
  every resource's create/read/update/import cycle (where importable) and
  every data source, against a live Graphiant tenant. See
  [How-to: run the acceptance tests](#how-to-run-the-acceptance-tests) below.
- **Sanity checks** (no `.tf` config or CI wiring needed) — two lightweight,
  local-only smoke tests confirm credentials/connectivity and the provider
  binary work before you reach for the full acceptance suite. See
  [How-to: run the sanity checks](#how-to-run-the-sanity-checks) below.

## How-tos

### How-to: import an existing resource

Most resources support `terraform import`:

```bash
terraform import graphiant_site.hq 12345
```

A few resources need more than the primary id to read themselves back, and
use a composite `"<a>:<b>"` import id instead — check the resource's schema
description (`terraform providers schema` or the generated docs) if a plain
numeric id doesn't work:

```bash
# graphiant_device_config: "<device_id>:<device_type>"
terraform import graphiant_device_config.edge1 12345:edge

# graphiant_alert_integration: "<enterprise_id>:<integration_id>"
terraform import graphiant_alert_integration.pagerduty 1:98765
```

`graphiant_b2b_consumer`, `graphiant_device_bringup`, and
`graphiant_device_decommission` aren't importable at all — see their schema
descriptions for why (no get-by-id endpoint, or the resource is action-shaped
rather than a real object).

### How-to: run the sanity checks

Before reaching for the full acceptance suite, two lightweight, local-only
checks confirm credentials/connectivity and the provider binary work.
Neither needs `TF_ACC=1`, and neither writes or deletes anything in your
tenant — both only read the edge summary.

**`make sanity`** — talks to the SDK directly (`cmd/sanity`), with no
Terraform involved at all. Fastest way to confirm your credentials and
network access to the Graphiant API work:

```bash
export GRAPHIANT_ACCESS_TOKEN="..."   # or GRAPHIANT_USERNAME + GRAPHIANT_PASSWORD
export GRAPHIANT_API_HOST="https://api.graphiant.com"   # optional, this is the default

make sanity
```

It resolves auth exactly like the provider's own `Configure` does, logs in,
and prints a table of the current edge summary (device ID, hostname, status,
role, site). Fails fast with a clear message if no credentials are set.

**`make sanity-tf`** — goes through the real provider binary and the real
Terraform plugin protocol instead (`scripts/terraform-sanity.sh`), confirming
the compiled provider itself behaves correctly end to end, not just that
credentials/connectivity work:

```bash
export GRAPHIANT_ACCESS_TOKEN="..."   # or GRAPHIANT_USERNAME + GRAPHIANT_PASSWORD

make sanity-tf
```

Requires `terraform` on your `PATH`. It builds the provider binary, wires up
a **throwaway** CLI config with a
[dev override](https://developer.hashicorp.com/terraform/cli/config/config-file#development-overrides-for-provider-developers)
pointing at that binary (never touches your real `~/.terraformrc`), then runs
`terraform apply` against `scripts/terraform-sanity/main.tf` (a
`graphiant_edges` data source plus outputs) — skipping `terraform init`,
since dev overrides make it unnecessary. All `.terraform/`, lock file, and
state artifacts it creates are removed automatically on exit, even on
failure.

### How-to: run the acceptance tests

Acceptance tests are gated on `TF_ACC=1` and credentials — without both, they
skip cleanly (`go test ./...` alone never talks to a real tenant):

```bash
export TF_ACC=1
export GRAPHIANT_ACCESS_TOKEN="..."   # or GRAPHIANT_USERNAME + GRAPHIANT_PASSWORD
export GRAPHIANT_API_HOST="https://api.graphiant.com"

go test ./internal/provider/... -run TestAccSiteResource -v
```

Never run these against a production tenant: they create and delete real
objects. Most tests are fully self-contained (random names, and any needed
foreign-key id — a LAN segment, a site, a region — is created or looked up
within the test itself), so they're also safe to run more than once in
parallel. A handful reference an object this provider has no way to create
on demand (a physical device, a prefix set/routing policy, an enterprise
identity) — these use `testAccPreCheckHardcoded` instead of the standard
`PreCheck` and never run in CI. To run one locally: point it at a real id
from your own test tenant, then set `GRAPHIANT_ACC_HARDCODED_IDS=1` in
addition to the credentials above. The device-related tests read that id
from an environment variable instead of a hardcoded literal, so you can set
it without editing the test file: `GRAPHIANT_ACC_DEVICE_ID` (device/
troubleshooting_device data sources), `GRAPHIANT_ACC_DEVICE_BRINGUP_ID`
(`graphiant_device_bringup`), `GRAPHIANT_ACC_DEVICE_CONFIG_ID`
(`graphiant_device_config`), `GRAPHIANT_ACC_DEVICE_DECOMMISSION_SERIAL`
(`graphiant_device_decommission`), and `GRAPHIANT_ACC_ENTERPRISE_ID`
(`graphiant_site`, for an MSP-scoped token with access to more than one
enterprise). Everything else in this category (the `alert_integration`
enterprise, prefix set/routing policy ids) still requires editing the
placeholder in its test file directly. `graphiant_site_devices`/
`graphiant_troubleshooting_site`/`graphiant_extranet` no longer need any of
this — they create their own throwaway `graphiant_site` now that site
creation works and run under the standard `testAccPreCheck`.

### How-to: look up reference/platform ids before writing config

Several resources take an id that comes from a fixed, platform-defined list
rather than something you create — look it up with the matching data source
instead of guessing a number:

```hcl
data "graphiant_regions" "all" {}

resource "graphiant_gateway" "primary" {
  region_id = [for r in data.graphiant_regions.all.regions : r.id if r.name == "us-west"][0]
  # ...
}
```

The same pattern applies to `graphiant_domain_categories` (for
`graphiant_content_filter`'s `rules[].domain_category_id`) and
`graphiant_ipsec_profiles` (for `graphiant_gateway`'s
`ipsec_gateway.vpn_profile`).

### How-to: wire up a B2B ("partner") data exchange

The B2B resources form a 4-step chain — producer service, then a customer
invite, then a match linking the two, then the customer's consumer accept —
each referencing the previous step's `id`:

```hcl
resource "graphiant_b2b_producer_service" "svc" {
  service_name = "partner-peering-service"
  service_type = "peering_service"
  policy = {
    service_lan_segment = 100
  }
}

resource "graphiant_b2b_customer" "partner" {
  name = "Partner Co"
  type = "non-graphiant"
  invite = {
    admin_emails = ["admin@partner.example"]
  }
}

resource "graphiant_b2b_match" "match" {
  customer_id = graphiant_b2b_customer.partner.id
  match = {
    service_id  = graphiant_b2b_producer_service.svc.id
    lan_segment = 100
  }
}

resource "graphiant_b2b_consumer" "accept" {
  customer_id = graphiant_b2b_customer.partner.id
  match_id    = graphiant_b2b_match.match.id
  service_id  = graphiant_b2b_producer_service.svc.id
  policy = {
    consumer_lan_segments = {
      "200" = { consumer_prefixes = ["10.50.0.0/16"] }
    }
  }
}
```

To build the site-to-site VPN to the consumer's own VPN devices as part of the
accept, add `policy.site_to_site_vpn` (region, notification emails and
`ipsec_gateway_peers`, the same block `graphiant_gateway` uses). When the
consumer is a separate tenant, give its resources their own aliased provider
block (`provider = graphiant.consumer`). See
[the resource example](examples/resources/graphiant_b2b_consumer/resource.tf).

`graphiant_b2b_consumer` isn't importable, so once applied, manage it only
through this same Terraform config going forward.

### How-to: push device config safely

`graphiant_device_config` writes through the same generic endpoint the
Graphiant Ansible collection uses for many config domains, but this resource
only exposes the handful of fields that reliably round-trip on read
(`maintenance_mode`, `region`, edge `*_enabled` toggles, `description`,
`local_web_server_password`). Create/update push the change and then poll the
resulting job until it completes or fails:

```hcl
resource "graphiant_device_config" "edge1" {
  device_id        = 12345
  device_type      = "edge"
  maintenance_mode = true
}
```

The nested device config payload (BGP, interfaces, circuits, NAT/security/
traffic policy, site-to-site VPN, LAG, DHCP relay, NTP, OSPFv2, static routes,
VRRP, MACsec, prefix/port lists and so on) is deliberately **not** exposed in
this resource, and won't be: it is one very large schema covering all
device-level configuration. Use the corresponding config modules in
Automation Workflows instead, through
`graphiant_playbook_config`/`graphiant_playbook_job` (see
[How-to: run an automation workflow](#how-to-run-an-automation-workflow)):

| Config area | Bundle | Module keys |
|---|---|---|
| Interfaces and circuits | `network_bundle` | `interface_config_file`, `circuit_config_file` |
| Site-to-site IPsec, static routes, BGP | `routing_bundle` | `site_to_site_vpn_config_file`, `static_routes_config_file`, `bgp_config_file` |
| Traffic/security/NAT policy, prefix/port lists | `policies_bundle` | `traffic_policy_config_file`, `security_policy_config_file`, `nat_policy_config_file`, `prefix_port_list_config_file` |
| Edge services, DHCP relay, device NTP | `services_bundle` | `edge_services_config_file`, `dhcp_relay_config_file`, `ntp_config_file` |

Those modules build the payload, compare it with the device's current config,
and run the dry-run, approval and post-deploy checks for you. For a setting no
module covers yet, the fallback is to push the raw payload yourself to
`PUT /v1/devices/{deviceId}/config` with the
[Go SDK](https://github.com/Graphiant-Inc/graphiant-sdk-go/blob/main/docs/V1DevicesDeviceIdConfigPutRequest.md)
(see graphiant-playbooks'
[sample_device_config_payload.yaml](https://github.com/Graphiant-Inc/graphiant-playbooks/blob/main/ansible_collections/graphiant/naas/configs/sample_device_config_payload.yaml)
for the payload shape); you then own the payload and the state checks.

### How-to: manage system objects

The system object APIs (SNMP, syslog, IPFIX, global NTP, prefix sets, BGP and
Graphiant filters, VPN profiles, and attaching them to sites) will be
decommissioned at the end of Q1 2027, so this provider won't add native
resources for them. Manage
them with the System Objects bundle (`system_objects_bundle`) through
`graphiant_playbook_config`/`graphiant_playbook_job`, e.g. the
`snmp_services_config_file`, `syslog_services_config_file`,
`ipfix_services_config_file`, `vpn_profiles_config_file` and
`attach_objects_config_file` modules.

### How-to: run an automation workflow

This is the recommended way to manage network configuration with this
provider: the bundle's playbook modules handle the underlying APIs, so you
don't have to model each one as a Terraform resource.

`graphiant_playbook_config` and `graphiant_playbook_job` drive the same
Automation Workflows pipeline as the Portal: Edit & Validate → Save & Stage →
Dry Run → Manual Approval → Live Deployment. Every run is recorded in the
Portal's job history and audit log, whoever started it.

- `graphiant_playbook_config` holds your YAML for one catalog bundle.
- `graphiant_playbook_job` runs it: a dry-run on every apply that changes the
  YAML, and a deploy when `approve = true`.
- Data sources list the catalog, configs, runs and run logs.

![Nothing reaches a device until you approve a reviewed dry-run](docs/images/automation-workflows.png)

Each change takes two applies: the first stages the YAML and runs the dry-run;
after you review the log, the second deploys it. If the dry-run isn't right,
you edit the YAML and the next apply starts a new dry-run.

#### Step 1: Install and configure the provider

Declare the provider, set credentials in the environment, and run
`terraform init`. Terraform downloads the provider from the Terraform Registry.

1. Create a working directory with a `main.tf`:

   ```hcl
   terraform {
     required_version = ">= 1.0"
     required_providers {
       graphiant = {
         source  = "Graphiant-Inc/graphiant"
         version = ">= 26.9.0"
       }
     }
   }

   # Credentials and host are read from the environment (see below).
   provider "graphiant" {}

   variable "approve" {
     type    = bool
     default = false
   }
   ```

2. Set credentials. Use **one** of these:

   ```bash
   # Option A: access token
   export GRAPHIANT_ACCESS_TOKEN="<token>"

   # Option B: username and password
   export GRAPHIANT_USERNAME="<user@example.com>"
   export GRAPHIANT_PASSWORD="<password>"
   ```

   If both are set, the access token wins. The API host defaults to
   `https://api.graphiant.com`; set `GRAPHIANT_API_HOST` only if Graphiant gave
   you a different endpoint. Keep credentials out of `.tf` files and version
   control.

3. Install the provider:

   ```bash
   terraform init
   ```

   `terraform init` should report that it installed `graphiant-inc/graphiant`
   26.9.0 or later.

#### Step 2: Find your bundle, module and sample YAML

The catalog tells you which bundle covers your change, which module slot your
YAML fills, and gives a sample file to start from.

- A **bundle** groups related modules, for example `system_bundle`,
  `network_bundle`, `services_bundle` and `policies_bundle`.
- A **module slot** is one kind of change within a bundle, for example
  `interface_config_file` or `ntp_config_file`. Module keys always end in
  `_config_file`.
- A **template** is a sample YAML file for a module.

Add these data sources to `main.tf`, changing `bundle_key` to the bundle you
need:

```hcl
data "graphiant_playbook_bundles" "all" {}

data "graphiant_playbook_module_slots" "this" {
  bundle_key = "services_bundle"
}

data "graphiant_playbook_templates" "this" {
  bundle_key = "services_bundle"
}

output "bundles" { value = data.graphiant_playbook_bundles.all }
output "module_slots" { value = data.graphiant_playbook_module_slots.this }
output "templates" { value = data.graphiant_playbook_templates.this }
```

Then run:

```bash
terraform apply
terraform output -json templates > templates.json
```

These are read-only lookups; nothing is created. In `templates.json`, each
entry under `files` has a `module_key`, a `filename` and the sample `content`.

| Bundle | Example module keys |
|---|---|
| `system_bundle` | `system_config_file`, `site_config_file` |
| `network_bundle` | `interface_config_file`, `circuit_config_file`, `vrrp_config_file`, `lag_config_file` |
| `services_bundle` | `edge_services_config_file`, `ntp_config_file`, `dhcp_relay_config_file` |
| `policies_bundle` | `prefix_port_list_config_file`, `traffic_policy_config_file`, `security_policy_config_file`, `nat_policy_config_file` |

Modules whose key starts with `deconfigure_` remove configuration; use them to
undo a change.

#### Step 3: Write the module YAML

Copy the sample for your module into its own file and edit it for your
devices. The example below sets static DNS servers on one edge with the
`edge_services_config_file` module, saved as `edge_services.yaml`:

```yaml
edge_services:
  - my-edge-01:
      dns:
        mode: DNSModeStatic
        static:
          primaryIpv4: "8.8.8.8"
          secondaryIpv4: "8.8.4.4"
```

- Each device key (`my-edge-01` above) must be the device's **current hostname
  as shown in the Graphiant Portal**.
- Include only the settings you want to manage. Most modules merge what you
  list onto the device's current settings; the comments at the top of each
  sample say how that module behaves.
- Keep YAML files in version control next to your `.tf` files, so each change
  is reviewed like code.

#### Step 4: Create the config and run a dry-run

The first `terraform apply` validates and stages your YAML, then runs a dry-run
that reports what would change. Nothing is pushed to devices yet.

Add to `main.tf`:

```hcl
resource "graphiant_playbook_config" "dns" {
  name        = "edge-dns"
  description = "Static DNS for edge sites"
  bundle_key  = "services_bundle"

  files = [{
    module_key = "edge_services_config_file"
    filename   = "edge_services.yaml"
    content    = file("${path.module}/edge_services.yaml")
  }]
}

resource "graphiant_playbook_job" "dns" {
  config_id = graphiant_playbook_config.dns.id
  approve   = var.approve

  # Start a new dry-run whenever the YAML changes.
  triggers = {
    files = sha256(jsonencode(graphiant_playbook_config.dns.files))
  }
}

data "graphiant_playbook_job_logs" "dns" {
  job_id = graphiant_playbook_job.dns.id
}

output "job_status" { value = graphiant_playbook_job.dns.status }
```

Run:

```bash
terraform apply
```

When it finishes, `job_status` is `DRY_RUN_COMPLETE`, and the config appears in
the Graphiant Portal under Automation Workflows.

- If the YAML has a syntax error, the apply fails before anything is created.
- If the dry-run fails (for example, a device name that doesn't exist), the
  apply fails with the job's error. Fix the YAML and run `terraform apply`
  again; Terraform starts a new dry-run.
- The apply waits up to 30 minutes for the dry-run. Change this with
  `wait_timeout_minutes` on the job. Set `verbose_logs = true` for more
  detailed logs.

#### Step 5: Review the dry-run

The dry-run log is your change review: `terraform plan` shows changes to the
config and job, not to devices.

Read the log in either place:

- **Graphiant Portal:** Automation Workflows, then your config, then the latest
  run.
- **Terraform:** print the log lines from the data source:

  ```bash
  terraform console <<< 'join("\n", data.graphiant_playbook_job_logs.dns.lines)'
  ```

What to check:

- The diff lines (`-` old, `+` new) show exactly the settings you expect, on
  the devices you expect.
- The `PLAY RECAP` line ends with `failed=0`. `changed=` counts the changes
  that would be made; `changed=0` means the devices already match your YAML.

If something is wrong, edit the YAML and run `terraform apply` again. A new
dry-run replaces the old one.

#### Step 6: Approve and deploy

Setting `approve` to true deploys the reviewed dry-run, then runs a post-deploy
check that confirms the devices match.

```bash
terraform apply -var approve=true
```

Terraform updates the job in place and waits for it to finish. When it does,
`job_status` is `COMPLETE`. The post-deploy check repeats the dry-run and
expects `changed=0`.

You can also approve the run in the Graphiant Portal instead. If you do, leave
`approve = false` in Terraform for that run.

## Project Structure

```
terraform-provider-graphiant/
├── main.go                      # Provider entrypoint (providerserver.Serve)
├── cmd/sanity/                  # Terraform-independent smoke test (make sanity)
├── scripts/terraform-sanity/    # Terraform-level smoke test (make sanity-tf)
├── internal/provider/           # Provider schema, resources, data sources — hand-written, no codegen
│   ├── provider.go               #   schema, auth resolution, Resources()/DataSources() registries
│   ├── client.go                 #   API client + token resolution helpers
│   ├── *_resource.go              #   one file per managed resource
│   ├── *_data_source.go           #   one file per read-only data source
│   └── *_test.go                  #   unit tests + TestAcc* acceptance tests
├── examples/                    # Runnable .tf config per resource/data source (tfplugindocs layout)
├── docs/                        # Generated attribute reference (tfplugindocs) — do not hand-edit
├── .github/workflows/            # CI: build/test/acceptance, lint, release (GoReleaser + GPG)
├── CHANGELOG.md
├── CONTRIBUTING.md
├── SECURITY.md
├── CODE_OF_CONDUCT.md
└── LICENSE
```

## Local development

```bash
git clone https://github.com/Graphiant-Inc/terraform-provider-graphiant.git
cd terraform-provider-graphiant
make build
```

Point Terraform at your local build instead of the registry with a
[dev override](https://developer.hashicorp.com/terraform/cli/config/config-file#development-overrides-for-provider-developers)
in `~/.terraformrc`:

```hcl
provider_installation {
  dev_overrides {
    "Graphiant-Inc/graphiant" = "/absolute/path/to/terraform-provider-graphiant"
  }
  direct {}
}
```

With the override in place, skip `terraform init` and run `terraform plan`/
`apply` directly — Terraform will use your local binary. See
[CONTRIBUTING.md](CONTRIBUTING.md) for the full development workflow,
project layout, and testing guidance.

## 🤝 Contributing

Contributions are welcome — see [CONTRIBUTING.md](CONTRIBUTING.md) for the
development workflow, project layout, and pull request checklist. Please
also review our [Code of Conduct](CODE_OF_CONDUCT.md).

## 📄 License

Licensed under the [MIT License](LICENSE).

## 🆘 Support

- **Official documentation**: [Graphiant Docs](https://docs.graphiant.com)
- **Changelog**: [CHANGELOG.md](CHANGELOG.md) — version history and release notes
- **Security**: [SECURITY.md](SECURITY.md) — security policy and vulnerability reporting
- **Issues & feature requests**: [GitHub Issues](https://github.com/Graphiant-Inc/terraform-provider-graphiant/issues)
- **Email**: support@graphiant.com

## 🔗 Related Projects

- [Graphiant SDK Go](https://github.com/Graphiant-Inc/graphiant-sdk-go) — the client this provider is built on
- [Graphiant SDK Python](https://github.com/Graphiant-Inc/graphiant-sdk-python)
- [Graphiant Playbooks](https://github.com/Graphiant-Inc/graphiant-playbooks) — Ansible collection and Terraform modules for cloud gateway connectivity

---

**Made with ❤️ by the Graphiant Team**
