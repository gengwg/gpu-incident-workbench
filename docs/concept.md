# Evidence before action

GPU Incident Workbench is a read-only evidence explorer for GPU and neocloud operators. It answers a narrow question: **what do we know about this incident, and what is missing or failing?**

It is deliberately separate from [Repair Ledger](https://github.com/gengwg/repair-ledger), which owns maintenance work, verification and return to service. An incident can later link to a repair case through a generic external link; neither application needs the other at runtime.

## The model

A collection can contain a ticket-linked incident and a telemetry-only incident side by side. A missing ticket does not prove that an issue tracker was checked, and a failed telemetry query does not erase valid evidence collected earlier or from another item.

Every evidence item keeps its own:

- raw state: `reported`, `absent` or `unknown`;
- value when reported;
- observation time and source;
- error when unknown.

Coverage is shown globally and per incident. An uncovered source is not a healthy source, and "not recorded" is not a claim that an external system has no matching record.

## Industry context

These public sources were reviewed on **2 December 2026**. They inform the separation of concerns; they are not dependencies, endorsements or claims of interoperability.

| Public practice | Source | Workbench decision |
|---|---|---|
| NVSentinel detects GPU faults and can cordon, drain and remediate them, with health monitoring available independently of remediation. | [NVIDIA NVSentinel overview](https://docs.nvidia.com/nvsentinel/getting-started/overview) | This project is a human-readable evidence surface. It does not detect or remediate faults and has no NVSentinel dependency. |
| Lambda records remediation actions in an incident, distinguishes action execution from `NodeReady`, and closes only when the node recovers. | [Lambda’s Managed Kubernetes auto-remediation system](https://docs.lambda.ai/managed-kubernetes/auto-remediation) | Evidence, action and recovered health remain different facts. The workbench exposes evidence only; Repair Ledger owns repair verification separately. |
| Crusoe describes recurring "lemon nodes" and correlated multi-node failures. Circuit breakers are live; systematic lemon-node detection appears in the roadmap section. | [AutoClusters: Minimizing the impact of hardware failures in large GPU clusters](https://www.crusoe.ai/resources/blog/autoclusters-minimizing-hardware-failures-in-large-gpu-clusters) | Durable identity and related evidence support investigation without inventing recurrence detection or automated correlation. Current and proposed external capabilities are not conflated. |

A bounded review of these sources does not establish that no other incident workbench exists. The project claims no first or only status.

## Why per-item errors matter

A single failed NVLink query should not hide a valid XID reading. Likewise, an absent ECC value is not the same event as a failed source. Rendering these states independently is more useful than a green/red incident badge and safer than guessing.

The UI therefore uses no health score, no automatic lifecycle transition and no customer-impact inference. Operators see the raw evidence and decide what to do next.

## Read-only by construction

The API exposes only collection, detail, health and static GET routes. There are no mutation endpoints, provider calls, background workers or production credentials. The input is a validated JSON bundle, making the demo useful without company-specific integrations.

A production adapter can be designed later with explicit authentication, timeout, tenancy and disclosure reviews. It is not smuggled into this demo.
