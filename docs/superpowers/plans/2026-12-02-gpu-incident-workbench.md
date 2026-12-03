# GPU Incident Workbench Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a clean-room, read-only GPU incident evidence explorer with explicit source coverage, per-item errors, linked and telemetry-only records, and a dependency-free browser UI.

**Architecture:** A versioned JSON bundle is validated once into an in-memory Go model. A standard-library HTTP server exposes read-only JSON and embedded static assets. Browser modules render raw evidence without inferring health, impact or remediation.

**Tech Stack:** Go 1.26 standard library, HTML/CSS/JavaScript modules, Node.js built-in tests, Chromium and SVG.

**Spec:** `docs/superpowers/specs/2026-12-02-gpu-incident-workbench-design.md`

## Global Constraints

- Industry-neutral: no company, customer, vendor, cluster, internal URL, credential or proprietary implementation dependency.
- No proprietary code, docs, diagrams, fixtures or data copied into this project.
- Read-only: no remediation, infrastructure mutation, automatic lifecycle transition or customer-impact inference.
- Missing, failed or uncovered evidence is unknown, never healthy.
- One item error affects only that item; valid siblings remain visible.
- No production authentication, deployment claim, database, watch loop or outbound synchronization.
- Runtime binds to loopback and uses only synthetic `example-*` data and reserved `.example` URLs.
- Browser has no package manager, framework, build step or third-party assets.
- Private GitHub review first; public visibility requires separate explicit human approval.

## Review Focus

- A failed NVLink item must remain unknown while a valid XID item on the same incident stays visible.
- An uncovered source must not become "none reported", "healthy" or a successful external lookup.
- An empty trailing `#` in an external link must be rejected while encoded `%23` remains valid path data.
- Script-like incident or note text must render as text with no DOM elements created from it.
- Every non-GET API method and every runtime mutation path must fail closed with no state change.

---

### Task 1: Incident model, validation and synthetic bundle

**Files:**
- Create: `go.mod`
- Create: `internal/incident/types.go`
- Create: `internal/incident/validate.go`
- Create: `internal/incident/load.go`
- Test: `internal/incident/validate_test.go`
- Test: `internal/incident/load_test.go`
- Create: `examples/incidents.json`

**Interfaces:**
- Produces: `Bundle`, `Incident`, `Evidence`, `Coverage`, `LinkedRecord`, `Pod`, `RelatedEvidence`, `Link`; `Validate(Bundle) error`, `Load(io.Reader) (*Bundle, error)`, `(*Bundle).Find(id string) (Incident, bool)`.

- [ ] **Step 1: Initialize the module and write failing validation tests**

Run `go mod init gpu-incident-workbench` and `go mod edit -go=1.26`. Build a valid two-incident fixture, then independently test duplicate IDs, unsupported schema, missing identity, invalid evidence states, duplicate evidence kinds, malformed timestamps, unsafe links and an empty trailing fragment:

```go
func TestValidateRejectsBareFragment(t *testing.T) {
	bundle := validBundle()
	bundle.Incidents[0].Links[0].URL = "https://runbooks.example/gpu#"
	if err := incident.Validate(bundle); err == nil {
		t.Fatal("expected bare fragment to be rejected")
	}
}
```

- [ ] **Step 2: Run tests to prove the expected missing implementation failure**

Run `GOWORK=off go test ./internal/incident`.
Expected: compilation fails because model and validation are absent.

- [ ] **Step 3: Implement the model and strict validation**

Use string enums `reported`, `absent`, `unknown`. Reported evidence requires a value and no error; absent has neither value nor error; unknown has no value and requires an error. Require evidence kind/source/time, incident ID/title/fleet/node/GPU identity, and unique IDs/kinds. Validate linked records, notes, related evidence and pods. Bound bundles to 1 MiB and 1000 incidents.

Use `net/url` plus raw-string checks to require HTTPS without credentials, query or any literal `#`. Accept `%23` as path data. Reject trailing JSON after the bundle.

- [ ] **Step 4: Add synthetic scenarios and loader tests**

Create three incidents: a linked XID example with notes, three workload kinds and external links; a telemetry-only example with valid XID, unknown NVLink and explicit noncoverage; and a boundary example with absent evidence. Use only reserved hosts. Test that the real file loads, `Find` works, the second incident has no linked record, and its XID remains reported while NVLink is unknown.

- [ ] **Step 5: Run tests and commit**

Run `GOWORK=off go test ./internal/incident` and `GOWORK=off go vet ./internal/incident`.

```bash
git add go.mod internal/incident/types.go internal/incident/validate.go internal/incident/load.go internal/incident/validate_test.go internal/incident/load_test.go examples/incidents.json
git commit -S -m "feat(incident): add validated evidence model"
```

### Task 2: Read-only HTTP API and embedded static serving

**Files:**
- Create: `internal/httpapi/server.go`
- Create: `internal/httpapi/respond.go`
- Test: `internal/httpapi/server_test.go`
- Create: `web/web.go`
- Create: `web/index.html`
- Create: `web/favicon.svg`

**Interfaces:**
- Consumes: Task 1 `Bundle` and `Find`.
- Produces: `httpapi.New(*incident.Bundle, http.Handler, func() time.Time) http.Handler`, `web.Assets() http.Handler`.

- [ ] **Step 1: Write failing API tests**

Use a loaded synthetic bundle and `httptest`. Assert collection coverage and server `asOf`, detail lookup, 404 JSON, every write method returning 405, and CSP/Referrer-Policy/nosniff on API, health and static responses. Verify `/` serves HTML and `/favicon.svg` exists.

- [ ] **Step 2: Run tests and confirm handlers are absent**

Run `GOWORK=off go test ./internal/httpapi`.
Expected: compilation fails because `New` and static assets do not exist.

- [ ] **Step 3: Implement strict read-only routing**

Expose exactly `GET /health`, `GET /v1/incidents`, `GET /v1/incidents/{id}` and static GET/HEAD. Return `{incidents,coverage,asOf}` from collection. Use a consistent `{error:{code,message}}` envelope, 1 MiB request-body bounds, and no state mutation.

Set `Content-Security-Policy: default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data:; connect-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'`, `Referrer-Policy: no-referrer`, and `X-Content-Type-Options: nosniff` on every response.

- [ ] **Step 4: Embed the static shell and favicon**

Create a semantic, accessible app shell with collection/detail regions, filter controls and a live status region. No inline script or external asset. Use `embed.FS` and an original SVG favicon.

- [ ] **Step 5: Run API tests and commit**

Run `GOWORK=off go test ./internal/httpapi` and `GOWORK=off go test -race ./internal/httpapi`.

```bash
git add internal/httpapi/server.go internal/httpapi/respond.go internal/httpapi/server_test.go web/web.go web/index.html web/favicon.svg
git commit -S -m "feat(api): serve read-only incident evidence"
```

### Task 3: Browser presentation and collection/detail workflows

**Files:**
- Create: `web/logic.mjs`
- Create: `web/app.js`
- Create: `web/styles.css`
- Test: `web/logic.test.mjs`

**Interfaces:**
- Consumes: both Task 2 GET endpoints.
- Produces: `presentEvidence(Evidence)`, `incidentMatches(Incident, filters)`, `validateExternalURL(string)`, and accessible collection/detail rendering.

- [ ] **Step 1: Write failing browser-logic tests**

Use Node's `node:test` and `assert/strict`:

```js
test('one failed item does not hide a valid sibling', () => {
  assert.deepEqual(presentEvidence({ kind: 'xid', state: 'reported', value: '79' }), { value: '79' })
  const failed = presentEvidence({ kind: 'nvlink', state: 'unknown', error: 'query failed' })
  assert.equal(failed.value, 'unknown')
  assert.equal(failed.error, 'query failed')
})
```

Also test absent versus unknown, linked-state filtering, raw `#` rejection versus `%23`, and the exact pod caveat text.

- [ ] **Step 2: Run Node tests to confirm failure**

Run `node --test web/logic.test.mjs`.
Expected: module-not-found or missing-export failure.

- [ ] **Step 3: Implement pure presentation helpers and safe DOM rendering**

Return explicit `reported`/`absent`/`unknown` labels with per-item errors. Render all six sections: identity/ownership, current evidence, pods, lifecycle notes, related evidence, and runbooks/postmortems/external links. Use only `textContent`/`createTextNode` for external data and `noopener noreferrer` on external links.

- [ ] **Step 4: Implement collection filters and detail navigation**

Filter by fleet, linked state and free text. Show source coverage and per-source errors. Linked and telemetry-only cards coexist. Detail has no buttons, inputs, forms or editable controls; navigation lives outside the detail article. Never print `healthy` or infer customer impact.

- [ ] **Step 5: Add responsive original styling and verify**

Use system fonts, high contrast, visible focus and a 390px layout without document-level horizontal overflow. Run `node --test web/logic.test.mjs`, `node --check web/app.js`, and Go API tests.

```bash
git add web/logic.mjs web/app.js web/styles.css web/logic.test.mjs
git commit -S -m "feat(web): render incident evidence safely"
```

### Task 4: Runnable loopback server

**Files:**
- Create: `cmd/gpu-incident-workbench/main.go`
- Test: `cmd/gpu-incident-workbench/main_test.go`

**Interfaces:**
- Consumes: Task 1 `Load`, Task 2 handler and assets.
- Produces: flags `-addr` (default `127.0.0.1:8080`) and `-input` (default `examples/incidents.json`).

- [ ] **Step 1: Write failing listener and startup tests**

Accept `localhost` and loopback IPs; reject empty hosts, `0.0.0.0`, external IPs/hostnames and malformed addresses. Test startup failure on an invalid bundle and that a valid bundle reaches health/collection handlers.

- [ ] **Step 2: Run tests to prove missing startup implementation**

Run `GOWORK=off go test ./cmd/gpu-incident-workbench`.
Expected: compilation fails because startup is absent.

- [ ] **Step 3: Implement safe startup and graceful shutdown**

Load and validate the bundle before listening. Use `http.Server` read-header/read/write/idle timeouts and SIGINT/SIGTERM graceful shutdown. Bind only loopback and log no secrets or input contents.

- [ ] **Step 4: Run a real HTTP smoke test**

Build the binary, start it on `127.0.0.1:18082` with the synthetic bundle, assert health, collection and HTML, then stop that exact PID. Run the full Go and Node suites.

```bash
git add cmd/gpu-incident-workbench/main.go cmd/gpu-incident-workbench/main_test.go
git commit -S -m "feat(demo): run the incident workbench locally"
```

### Task 5: Concept, public industry references and original diagrams

**Files:**
- Create: `README.md`
- Create: `LICENSE`
- Create: `docs/concept.md`
- Create: `docs/disclosure.md`
- Create: `diagrams/architecture.svg`
- Create: `diagrams/evidence-model.svg`

**Interfaces:**
- Produces: accurate quick start, limitations, sourced industry context and generic diagrams.

- [ ] **Step 1: Write the concept and industry context**

Cite NVSentinel for detection/remediation separation, Lambda's public auto-remediation docs for incident history and executed-versus-recovered states, and Crusoe's AutoClusters article for recurrence/correlation and live-versus-roadmap distinctions. Do not imply affiliation, interoperability, endorsement or uniqueness.

- [ ] **Step 2: Write README, MIT license and disclosure rules**

Include prerequisites, quick start, JSON input contract, tests, screenshots, limitations and private-first/public-approval rules. Use `Copyright (c) 2026 GPU Incident Workbench contributors` in MIT.

- [ ] **Step 3: Draw original diagrams and inspect them**

Architecture shows JSON input → validation → read-only API → static UI with no outbound calls. Evidence model shows reported/absent/unknown and one-item failure isolation. Export PNGs through system Chromium and inspect once for clipping.

- [ ] **Step 4: Check docs against implementation and commit**

Verify every command, field and claim. Run unfinished-prose and private-term scans.

```bash
git add README.md LICENSE docs/concept.md docs/disclosure.md diagrams/architecture.svg diagrams/evidence-model.svg diagrams/architecture.png diagrams/evidence-model.png
git commit -S -m "docs: explain the incident evidence workbench"
```

### Task 6: CI and disclosure automation

**Files:**
- Create: `.github/workflows/ci.yml`
- Create: `.gitignore`
- Create: `scripts/check-disclosure.sh`
- Create: `scripts/allowed-public-urls.txt`
- Test: `scripts/check-disclosure_test.sh`

**Interfaces:**
- Produces: repeatable local/hosted formatting, vet, test, race, build, Node and disclosure checks.

- [ ] **Step 1: Write and test the disclosure scanner**

Scan tracked content, filenames and commit messages for private keys, common token formats, non-example URLs and a caller-supplied denylist. Exact reviewed public citations use the allowlist. Test clean content plus fake URL/token/private-key/denied-term rejection without printing matched values.

- [ ] **Step 2: Add CI and ignore rules**

Use `actions/checkout@v7.0.1`, `actions/setup-go@v7.1.0`, `actions/setup-node@v7.2.0` with read-only contents permission. Run gofmt check, vet, tests, race, trimpath build, Node tests and both disclosure scripts.

- [ ] **Step 3: Run every local gate and commit**

Run all CI commands locally plus shell syntax checks and `git diff --check`.

```bash
git add .github/workflows/ci.yml .gitignore scripts/check-disclosure.sh scripts/check-disclosure_test.sh scripts/allowed-public-urls.txt
git commit -S -m "ci: verify the incident workbench"
```

### Task 7: Real-browser acceptance, independent review and private hosting

**Files:**
- Create outside the repository under `tmp/`: browser runner, screenshots, request logs, results and review packet.

**Interfaces:**
- Consumes: the real compiled server and UI.
- Produces: evidence bound to the exact reviewed commit.

- [ ] **Step 1: Run all browser workflows**

Use `puppeteer-core` with system Chromium and `networkidle0`. Verify collection/coverage, linked incident, telemetry-only incident, per-item failure isolation, absent versus unknown, six sections, pod caveat, safe links, script-like text, no detail action controls, keyboard navigation and 390px mobile layout. Assert zero page errors, unexpected console errors and external requests.

- [ ] **Step 2: Prove read-only behavior and evidence binding**

Attempt POST/PUT/PATCH/DELETE against API paths and assert 405 without state change. Record the reviewed HEAD and UTC timestamp in results. Inspect app-only screenshots.

- [ ] **Step 3: Run full disclosure and independent review**

Scan files, filenames, commit messages, release text and generated assets. Run a private denylist without committing it. Dispatch a fresh Opus reviewer on the full diff; fix every Critical/Important finding with red-first regression coverage.

- [ ] **Step 4: Create the private GitHub repository and verify CI**

After citation PASS and zero Critical/Important findings, create `gengwg/gpu-incident-workbench` as **private**, push reviewed signed commits to `main`, and require hosted CI success. Report file/commit inventory, test/browser evidence, sources and remaining limitations. Public visibility remains blocked until separate human approval.
