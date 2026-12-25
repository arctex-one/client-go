# Extraction provenance

This module was extracted from the public integration kit consumed by Sendico's
Arctex gateway and MCRM's crypto gateway. Business ledgers, immutable application
evidence, customer attribution, credentials and custody implementations are not
part of the extraction.

The reviewed base kit was generated from `arctex-one/crypto-processing` commit
`61f4ca42898fcb0e05520b199c1d68f5b0918ad2`, draft contract 0.5.0. Its original export
manifest SHA-256 was
`d12e55ab86f7a5edc06dadb51c0602294ad2933ddbbcfd075017701e619c2614`.
All export file checksums and tracked source hashes were verified, and generated
source/export were independently reproduced before extraction.

The published schema has the same request/response component and operation semantics as the reviewed preview (documentation is sanitized for public hosting). The schema is fetched externally and verified by SHA-256/version on every generation; its snapshot is not stored here. Wire-model generator semantics are preserved. The public
module path changes to `github.com/arctex-one/client-go`. Generic HTTP transport
was extracted from Sendico's `api/gateway/arctex/adapter/http.go` at Sendico main
`3ca3cad21d7677d659da99de225dbe18e1dd5e78`, combined with the reviewed preview's
redirect refusal and explicit truncated-response error behavior, and shared by
the typed client and raw gateway boundary. Standalone validation, safe error
messages and regression tests accompany that extraction.

Future producer contract updates must be reviewed and regenerated here. Consumers
pin a public source-only SDK release. Every build prepares that verified source
in an ignored directory and regenerates the wire API; generated Go is not tracked.
No private processing checkout is required. This provenance identifies source code only; it
does not attest production deployment or financial/custody migration readiness.

Contract 0.6.0 adds tenant-scoped webhook verification key lookup and the
detached Ed25519 callback verifier from Processing issue #32. The SDK uses the
versioned public schema URL and leaves the legacy 0.5.0 download available to
prior releases. Existing HMAC verification remains available for migrations.

Webhook signing-input and verification primitives are maintained in the public
Arctex protocol module. This SDK owns typed key lookup and keeps its existing
callback interfaces and contract revision.

SDK v0.5.0 shares its Go wire generator with the Arctex protocol module.
The OpenAPI 0.6.0 lock, HTTP transport and generated Go output are preserved.

## Asynchronous quotation

SDK v0.6.0 uses the 0.6.3 producer contract from the
[Arctex async quotation change](https://github.com/arctex-one/crypto-processing/pull/336).
Standalone and bulk submission return a durable request reference. The existing
quote and transfer identities remain available through their original methods.

## Receiving address changes

SDK v0.7.0 binds the [draft 0.9.0 producer contract](https://docs.arctex.one/contracts/0.9.0/openapi.json).
The typed links, change feed and event envelope come from that schema.
The detail helper and its portable tests come from the Arctex public
integration kit. Consumer-specific mapping, display and deposit recovery
remain with each gateway. Existing schema downloads remain available.
See the [migration notes](docs/integration.md#upgrading-from-v060) for
previously untyped fields recognized by this release.
