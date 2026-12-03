# GPU Incident Workbench — clean-room design

**Status:** Draft for written-spec review
**Audience:** GPU and neocloud operators, and other teams investigating physical
hardware incidents
**License:** MIT
**Project:** `gpu-incident-workbench`

## Intent

GPU Incident Workbench is an independent, read-only incident-evidence explorer.
It helps an operator answer "what do we actually know about this GPU incident?"
when some evidence comes from a linked ticket and other evidence comes directly
from telemetry.

The central safety rule is: **missing, failed or uncovered evidence is unknown,
never healthy.** The UI preserves partial evidence instead of hiding a whole
incident or downgrading unrelated valid items when one source fails.

This is a new clean-room project. No proprietary code, schema, documentation,
diagram, fixture or operational data may be copied into it.

## Why this is separate from Repair Ledger

[Repair Ledger](https://github.com/gengwg/repair-ledger) owns repair cases:
ownership, maintenance work, verification and return to service. GPU Incident
Workbench owns evidence gathering and diagnosis before or during that work.

Combining them would introduce monitoring, ticket and Kubernetes dependencies
into Repair Ledger's deliberately small, no-synchronization model. The projects
therefore remain independent. A future external-reference link may connect an
incident to a repair case without either project requiring the other at runtime.

Tools such as [NVIDIA NVSentinel](https://docs.nvidia.com/nvsentinel/getting-started/overview)
detect and remediate faults. This project is a human-readable evidence surface,
not a replacement for detection or remediation systems.

## Lessons preserved without implementation reuse

The public model explicitly supports:

1. linked and telemetry-only incidents in the same collection;
2. source coverage and per-source errors alongside the evidence they qualify;
3. per-item error isolation, so one failed query does not erase valid XID, ECC,
   NVLink or other readings;
4. observed time and source on every evidence item;
5. a distinction between an absent value and a failed source;
6. read-only presentation with no action controls or automatic lifecycle change;
7. a pod/workload list that never infers GPU attachment, attribution or impact;
8. bounded input and request handling, with deterministic synthetic verification.

These are product requirements, not a copied implementation.

## Deliberate non-goals

- No cordon, drain, reboot, reset, remediation or automatic issue transition.
- No inference of customer impact, workload ownership or GPU-to-pod attachment.
- No production authentication, deployment or availability claim.
- No proprietary Prometheus, Kubernetes, issue-tracker or vendor integration.
- No real customer, company, facility, cluster, node, serial, UUID, ticket or
  employee data.
- No database, event stream, watch loop or background synchronization.
- No shipping, billing, SLA, warranty or capacity planning.

A later production adapter requires its own design and security review.

## Architecture

The initial project is deliberately small:

```
JSON incident bundle ──validation──> Go read-only API ──JSON──> Static web UI
     synthetic files                 in-memory model          no framework
```

- **Go:** standard `net/http` and `encoding/json`; no web framework or external
  Go dependency.
- **Input:** a versioned JSON document loaded once at startup and validated
  before serving. Invalid input fails startup with an actionable record path.
- **UI:** HTML, CSS and browser JavaScript modules. No package manager, frontend
  framework, build step or third-party browser assets.
- **Runtime:** loopback only. No outbound calls, credentials or production
  service discovery. No database or persistent writes.
- **Diagrams:** original generic SVG assets with no copied shapes or branding.

The JSON bundle is the initial integration boundary. Operators can generate it
from their own systems without the demo prescribing a provider API.

## Data model

A `Bundle` has `schemaVersion`, `generatedAt` and `incidents[]`.

An `Incident` has:

- `id`, `title`, `fleet`, `nodeHint`, `gpuId`, `summary`;
- `owner` and `assignees[]`, which may be empty and render as not recorded;
- `evidence[]` entries with `kind`, `state` (`reported`, `absent`, `unknown`),
  optional `value`, `observedAt`, `source`, and `error`;
- `linkedRecord`, optional: `system`, `ticketId`, `state`, `owner`, optional
  HTTPS `url`, and `notes[]` with `author`, `body`, `createdAt`, `systemOwned`;
- `pods[]`: `namespace`, `name`, `workloadKind`, `workloadName`;
- `relatedEvidence[]`: `title`, `detail`, `observedAt`, `source`, `error`;
- `links[]`: `kind` (`runbook`, `postmortem`, `external_case`), `title`, HTTPS
  `url`.

A bundle also has `coverage[]`: `source`, `covered`, and `detail`.

Evidence values are raw reported values, not health scores. An item with an
error is presented as unknown with that error. An absent value is explicitly
`absent`, which is different from a source failure. An uncovered source is
shown as not covered; its absence cannot render as "none reported" or healthy.

## Validation and presentation rules

- Reject unsupported schema versions, duplicate incident IDs, missing incident
  identity, duplicate evidence kinds within one incident, invalid timestamps,
  malformed notes and invalid links before startup.
- Evidence kinds are extensible strings; the UI does not maintain a vendor
  allowlist.
- URLs require HTTPS and a hostname, with no credentials, query or fragment.
  A literal `#`, including an empty trailing delimiter, is rejected; encoded
  `%23` is path data.
- Notes and incident text render as text. No Markdown, HTML or instruction
  content is executed.
- Every note and evidence item shows its own time/source/error where present.
- One item error changes only that item. Valid sibling items remain visible.
- A linked record is shown only when present; otherwise the UI says
  `No linked incident record`, never claims an external lookup succeeded.
- Runbook and postmortem links are claimed only when supplied. Missing input
  yields `not recorded`, not a presumed absence in an external system.
- The pod section always states: `GPU attachment, attribution and impact are
  not inferred.`
- No buttons, forms or editable controls exist in an incident detail view.

## HTTP surface

| Method and path | Behavior |
|---|---|
| `GET /health` | Fixed JSON status and standard security headers |
| `GET /v1/incidents` | Return the validated collection and coverage |
| `GET /v1/incidents/{id}` | Return one incident |
| `GET /` and static assets | Serve the embedded dependency-free UI |

Other methods return a consistent JSON error and `405`. Unknown IDs return
`404`. Input and collection sizes are bounded; no delete, write, watch or sync
endpoint exists.

## User interface

The static UI has two views:

1. **Collection:** fleet/incident filter, linked-state filter, source coverage
   banner, and cards for linked and telemetry-only incidents.
2. **Detail:** the six evidence sections listed above, with accessible headings,
   text-safe external links and explicit unknown/absent/error states.

The layout works at desktop and a 390px mobile viewport, supports keyboard
navigation, uses system fonts and includes visible focus states. Screenshots
contain application content only, never browser tabs or the address bar.

## Synthetic acceptance scenarios

The committed bundle uses only `example-*` identities and reserved `.example`
URLs:

1. **Linked incident:** a multi-source GPU fault with a linked incident record,
   owner and assignees, human/system notes, Deployment/StatefulSet/DaemonSet
   workload examples, a runbook and a postmortem.
2. **Telemetry-only incident:** no linked record, a valid XID reading, one
   failed NVLink item, and explicit source noncoverage. The XID remains valid
   while only NVLink is unknown.
3. **Boundary examples:** an absent optional value, an old observation time,
   and a source with no data rather than a query failure.

No scenario implies a real vendor, company or production cluster.

## Testing and acceptance

1. Bundle validation tests for schema, duplicate IDs, timestamps, unsafe URLs,
   empty fragment delimiters and malformed records.
2. Browser presenter/logic tests using Node's built-in runner for
   linked/telemetry-only rendering, coverage, absent versus unknown, per-item
   error isolation and text-safe rendering.
3. API tests for collection, detail, 404, 405, security headers and bounded
   input.
4. Real Chromium checks for both incident types, per-source failure, pod
   caveat, no action controls, external-link safety, keyboard use and mobile
   layout.
5. Runtime request logs prove only loopback application requests and no
   unexpected external traffic. The server exposes no write endpoint.
6. `go test ./...`, `go test -race ./...`, `go vet ./...`, a reproducible build,
   disclosure scans and independent review.
7. App-only screenshots and original diagrams are inspected before release.

## Intended repository contents

- `README.md`, `LICENSE`, `docs/concept.md`, `docs/disclosure.md`
- `cmd/gpu-incident-workbench/`
- `internal/incident/`, `internal/httpapi/`
- `web/`
- `examples/incidents.json`
- `diagrams/`
- `.github/workflows/ci.yml`

## Publication boundary

Implement and review locally first, then use a **private** GitHub repository for
hosted review. The MIT license and the same disclosure rules apply while
private. Public visibility requires a separate explicit human approval after
file/history disclosure checks, tests, browser evidence and independent review.

No real infrastructure is enabled or changed by this project.
