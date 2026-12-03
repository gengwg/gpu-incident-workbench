# GPU Incident Workbench

A clean-room, read-only incident-evidence explorer for GPU and neocloud operators.

It shows linked and telemetry-only incidents together, preserves valid evidence when one item fails, and makes source coverage explicit. **Missing, failed or uncovered evidence is unknown, never healthy.**

![GPU Incident Workbench collection with linked and telemetry-only incidents](diagrams/workbench-collection.png)

![Read-only architecture](diagrams/architecture.png)

## Why

Operators need to know what is actually known about an incident before they repair anything. This project separates evidence from action:

- no cordon, drain, reboot, reset or automatic lifecycle transition;
- no inferred customer impact, workload ownership or GPU-to-pod attachment;
- per-item errors that do not hide valid sibling evidence;
- source coverage, observation time and raw values instead of inferred health;
- no company, vendor, cloud or ticketing-product dependency.

Read [the concept and public industry references](docs/concept.md).

## Run locally

Prerequisite: Go 1.26 or newer. There are no external Go or browser dependencies.

```sh
go run ./cmd/gpu-incident-workbench
```

Open <http://127.0.0.1:8080>. To choose another loopback port or input bundle:

```sh
go run ./cmd/gpu-incident-workbench \
  -addr 127.0.0.1:18082 \
  -input examples/incidents.json
```

The server validates the entire bundle before listening and binds only to loopback. The committed scenarios contain a linked incident, a telemetry-only incident with one failed item, and absent-versus-unknown boundary evidence.

## JSON input

The input contract is `schemaVersion: 1`, `generatedAt`, `coverage[]` and `incidents[]`. See `examples/incidents.json` for the complete structure.

Evidence uses three explicit states:

![Evidence states and failure isolation](diagrams/evidence-model.png)

- `reported`: a raw value and no error;
- `absent`: no value and no error;
- `unknown`: no value and an error explaining the failure.

Every evidence item has `kind`, `observedAt` and `source`. Optional incident fields include `linkedRecord`, `pods`, `relatedEvidence`, `links`, `owner`, `assignees` and per-incident `coverage`.

Links require HTTPS without credentials, query strings or fragments. All text is rendered as text; notes and summaries never become markup.

## API

| Method | Path | Purpose |
|---|---|---|
| `GET` | `/health` | Fixed JSON status |
| `GET` | `/v1/incidents` | Collection, coverage and server `asOf` |
| `GET` | `/v1/incidents/{id}` | One incident |

Other methods return `405`. Unknown IDs return `404`. There are no write, watch, delete or synchronization endpoints.

## Verification

```sh
go vet ./...
go test ./...
go test -race ./...
go build -trimpath ./cmd/gpu-incident-workbench
node --test web/logic.test.mjs
scripts/check-disclosure_test.sh
scripts/check-disclosure.sh
```

Node.js is needed only for browser-logic tests. Real-browser acceptance uses Chromium separately from the unit suites.

## Limitations

- Local demo only; no production authentication or deployment claim.
- No live Prometheus, Kubernetes, issue-tracker or vendor adapter. The validated JSON bundle is the integration boundary.
- No database, background synchronization or persistent writes.
- No remediation, customer-impact inference or GPU-to-pod attribution.
- No real operational data; all examples use `example-*` identities and reserved `.example` hosts.

See [the disclosure rules](docs/disclosure.md) and [Repair Ledger](https://github.com/gengwg/repair-ledger) for the separate repair-lifecycle project.

## License

MIT. See [LICENSE](LICENSE).
