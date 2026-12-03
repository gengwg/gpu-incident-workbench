# Disclosure and data rules

The private review repository and any later public repository follow the same rules.

Never commit real organization, customer, facility, cluster, vendor or employee identities; real hostnames, nodes, asset IDs, serials, UUIDs, ticket IDs or topology; credentials or non-public endpoints; proprietary source, docs, diagrams, logs or data; or private issue, review, chat or incident content.

These rules cover file contents, filenames, commit messages, repository metadata, issues, pull requests, screenshots, generated images and binary metadata.

## Synthetic convention

Use `example-*` identities and reserved `.example` hosts. Public industry citations and the public Repair Ledger link are intentional references, not operational data, integrations or endorsements.

## Screenshot convention

Capture application content only. Browser tab strips, address bars and unrelated tabs must not appear. Prefer fresh headless capture over cropping a personal browser screenshot.

## Review gates

Before private hosting: run unit/integration/race tests, real-browser acceptance, disclosure scans, generated-asset checks and independent review.

Before public visibility: re-run the file/history/generated-asset disclosure checks and hosted CI, then obtain explicit human approval. Private hosting is not a disclosure exemption.
