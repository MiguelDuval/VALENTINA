# VALENTINA — work queue

This queue is the product-level source of task priority. Status changes require repository evidence.

## P0 — audit baseline
- VAL-P0-001 Phase 0 feature inventory and safe cleanup audit — DONE, owner accepted.
- VAL-P0-002 Reconcile PR #1 / #2 dependency sequence — BLOCKED, owner decision required.
- VAL-P0-003 Verify local workspace, Git authentication and project rules — READY_FOR_REVIEW.

## P1 — product simplification
- VAL-P1-001 Task-first navigation — LOCAL QA PASS 2026-12-02; nine business-first destinations, real CRM overview and AI/settings hubs verified in compiled Windows runtime. CI and owner acceptance pending.
- VAL-P1-002 Hide unrelated developer/team/cloud surfaces — LOCAL QA PASS 2026-12-02 for the task-first UI contract; removed new developer/cloud/team creation surfaces and restricted new grant/catalog UI. Historic data and existing permissions remain. Runtime authorization and owner acceptance remain separate.
- VAL-P1-003 Enforce local-only single-operator behavior — BLOCKED.
- VAL-P1-004 Least-privilege agent permissions — BLOCKED.

## P2 — renovation CRM and hot inbound intake (owner authorized)
- VAL-P2-001 Domain contracts/persistence — DONE; backup/restore and deduplication verified.
- VAL-P2-002 In-process API/SQLite — PARTIAL; opportunity evidence/history and inbound lead detail/review are implemented; external intake security acceptance remains open.
- VAL-P2-003 CRM UI — DONE for opportunity detail and inbound lead detail/review.
- VAL-INTAKE-001 Secure hot-lead intake vertical slice — LOCAL CHECKS PASS 2026-11-23. HMAC-v2 authenticates version/timestamp/body with 300-second skew; legacy v1 requires explicit local opt-in. Signed concurrent retries, changed-body conflict, retention, SQLite reopen and v11/v12/v13 compatibility tested. Local Windows HTTP runtime smoke PASS after correcting the route wrapper: HMAC-v2 first 201, duplicate 200, changed body 409, invalid/stale/future 401, SQLite persistence after restart, other CRM routes 401, loopback-only. A new automatic Windows CI smoke gate now tests the compiled EXE before artifact upload. Production remains blocked on owned-channel privacy/secret configuration, newly corrected CI evidence and owner acceptance; never expose a public webhook.

## P3 — internet opportunity discovery (owner explicitly authorized 2026-11-18)
- VAL-P3-001 Source registry and technical policy gateway — PARTIAL; source approval gate (approved status + terms review timestamp + human reason), scheme/host/path/standard-port policy, redirect hop revalidation, all-address DNS checks, direct IP-pinned dialing, no environment proxy, bounded response bodies, and registry deep-copy isolation have regression tests. Manual RSS/Atom admission now enforces persisted minimum intervals, UTC-day attempt caps and one active run per source atomically; no source is pre-approved. Unattended tools remain outside this acceptance scope.
- VAL-P3-002 Search/provider and public-source adapters — PARTIAL; RSS/Atom synthetic fetch is connected to the manual research API through a source-scoped policy gateway and tested offline. Official API and other adapters remain unconnected. No public source approval or live retrieval has been verified.
- VAL-P3-003 Manual research pipeline — admission/recovery implemented 2026-11-24 on `feature/valentina-research-admission-recovery-20261124`: atomic all-source SQLite reservation, duplicate rejection, durable attempt quotas, startup interruption recovery and bounded cancellation persistence. Synthetic concurrent HTTP/store, quota, rollback, UTC midnight, reopen and cancellation tests added. Final verification evidence is in AGENT-HANDOFF; real approved external source and desktop acceptance remain open.
- VAL-P3-004 Research operations UI — LOCAL CHECKS PASS 2026-11-24. Research shows sanitized busy/quota errors, stored status/counts/completion time, manual refresh and cancellation-request acknowledgement. Sources preserves approval reasons and displays nested limits. Nine Research/Sources tests pass within the 30-test targeted Vue suite. Evidence-only candidates remain unverified; real-source and desktop acceptance remain open.

- VAL-P3-005 First-source onboarding — corrective implementation 2026-12-02: registry form, pending registration, explicit review and approval, official Atom template, direct search link, synthetic first-candidate and runtime/browser regression tests. Frontend 2028/2028 and targeted Go onboarding tests PASS (including first candidate persisted from synthetic RSS). Full build and runtime/browser verification pending. Live source and inference acceptance remain separate.

- VAL-P3-006 Scout multi-provider discovery — implementation underway 2026-12-02: fixed official search endpoints, AI query planning for GDELT/Brave, TED active local works search, scoped admission and evidence persistence, editable scope and source selection. Prior scout base da1b3e39: local full build and TED/FreeSerp live integration passed; GitHub Actions run 46924310393 success verified 2026-12-04. Original-page verification, broad autonomous discovery and recurring operation not accepted.

## P4 — AI enrichment and controlled automation
- VAL-P4-001 NVIDIA NIM compatibility — BLOCKED until a local key is configured and live test approved.
- VAL-P4-002 Scoped MCP tools — BLOCKED until source gateway is enforced.
- VAL-P4-003 Recurring research — BLOCKED until manual pipeline, source compliance, idempotency and recovery pass acceptance.

## Gate 2 - project business operations (owner authorized)
- VAL-GATE2-001 Projects and human-qualified lead conversion - LOCAL QA PASS 2026-11-25; migration v14, Go API, Vue UI, authenticated runtime and browser verified.
- VAL-GATE2-002 Versioned EUR-cent estimates - LOCAL QA PASS; immutable revisions, grouped VAT rounding, separate approval and history verified.
- VAL-GATE2-003 Document register - LOCAL QA PASS; metadata only, same-project estimate reference. Attachments outside scope.
- VAL-GATE2-004 Publication and acceptance - WINDOWS CI PASS: run #135, commit `7cfa08c844dd57badb51bbac323bb588a6f50baf`, signed-intake runtime smoke and SHA-labelled EXE artifact confirmed 2026-11-26. Live RSS/NIM and Windows 11 owner acceptance still require authorization; no production acceptance claimed.

## Stage 6 — per-user installer (2026-11-26)
- VAL-INSTALLER-001 - WINDOWS CI PASS: exact commit `f1de0befced902f6b54098516a8d360f986ceee4`, Actions run #136 `45816694900`; SHA-labelled Setup and EXE artifacts confirmed. Verified hosted Windows install/upgrade/uninstall with synthetic retained data. Owner-machine Windows 11 acceptance and complete third-party licenses remain pending.

## Stage 7A - owner readiness (2026-11-26)
- VAL-READINESS-001 Start Menu repeated local browser launch: WINDOWS CI #139 PASS (double installed shortcut readiness, same daemon, loopback and separate headless UI). Actual default Chrome opening on interactive owner Windows 11 remains unverified.
- VAL-READINESS-002 About/Licenses: Stage 7B LOCAL QA PASS 2026-11-28, build-specific Go/npm inventory, same report embedded and installed, 512 entries / 293 distinct notices / all 126 previous vendor notices. Nine missing notice texts and asset/legal review remain open; see LICENSE-INVENTORY.md.
- VAL-READINESS-003 Private CRM SQLite snapshot: IMPLEMENTED, local SQLite/WAL/concurrency/cleanup and authenticated runtime smoke PASS; size/integrity/SHA256 headers verified. This is CRM-only export, NOT credentials/settings backup or online restore.
- VAL-READINESS-004 Publication: Stage 7A WINDOWS CI #139 PASS, run 46188860243, commit c77260a5fa21a944a5495aaa4a284914cce4d6db; both SHA-labelled EXE and Setup artifacts confirmed. Stage 7B local QA PASS, exact new commit CI pending. No live feeds/NIM without source/key approval.
## Execution rules
- Owner explicitly authorizes P2 hot inbound intake and P3 internet opportunity discovery as of 2026-11-18.
- This authorization does not approve any particular source, terms, crawling scope, credential, public endpoint, recurring schedule or external write action.
- One active task branch; do not use main.
- Never stage all files, delete user artifacts, force-push, reset, rebase, clean or rewrite history.
- A local build is not GitHub CI success. Record actual Actions evidence after push.
- Do not claim all-internet coverage. Prefer source diversity and verified contactability, not raw result count.

- VAL-CRM-20261204 — usability corrective pass: actual Chrome reproduced clipping in opportunities and leads. Add bounded scroll containers to opportunities, detail, leads, companies; add persistent company registration, duplicate protection, and company selection in manual intake/projects; correct lead server pagination and nested contact/location display; remove broken lead-to-public-opportunity action (mandatory evidence was absent; linked project workflow remains). LOCAL CHECKS PASS: 2028 frontend tests, Vue typecheck, Vite, all four Go domain packages, launcher test, server compile, Windows EXE, isolated runtime and Chrome browser acceptance including wheel scrolling, pagination, company creation and duplicate rejection, persistence and project linkage. Exact CI artifact and installed upgrade acceptance separate.

- VAL-P4-004 Business-agent workbench — 2026-12-04: native profiles through existing persistence/provider cache, four explicit roles (Scout, stored-evidence Auditor, Assessor, Custom), manual bounded execution, named Scout planning through approved provider gateway, SQLite local analysis history (v15), task/consent UI, preserved native editor. No raw publisher fetch, automatic qualification, unrestricted agent tools, recurring jobs or UFO execution. LOCAL QA PASS: 2030 frontend tests, typecheck/build, four CRM Go packages, launcher/server compile, embedded EXE, isolated runtime and Chrome native profile + local SSE inference + persisted history/auth, prior CRM regression checks. Owner install/live and exact-commit CI separate.

- VAL-P4-005 / VAL-P2-CHANNELS (2026-12-04): manual sequential discovery, exact approved publisher retrieval, bounded audit/assessment and durable stage history; private owned-channel registry, manual normalized import, registered signed push, authenticated exact JSON polling, channel-scoped durable deduplication and filter. Schema v16, no native platform OAuth/IMAP or background schedule, no UFO. LOCAL QA AND OWNER UPGRADE PASS 2026-12-07: 2032 frontend tests, four CRM Go packages, embedded EXE, installer, isolated runtime and Chrome channel import/dedup/filter/pipeline navigation; installed live NIM/FreeSerp pipeline discovery, audit and assessment succeeded with original retrieval correctly blocked pending separate approval. Actual external inbound adapters, legal review and exact-commit CI remain open.

- VAL-P2-NATIVE-INBOUND (2026-12-07): separate feature branch from verified demo, native Telegram Bot API and password/app-password IMAP TLS; website JSON adapter and local signed relay preserved; explicit Meta/WhatsApp adapter-only status. Schema v17; manual polling, dedicated accounts, bounded batches, durable per-channel dedup and transactional IMAP cursor. No scheduler, OAuth, personal-chat history, automated replies, attachment processing, external website deployment or live account credentials. Verification and publication evidence in AGENT-HANDOFF.
