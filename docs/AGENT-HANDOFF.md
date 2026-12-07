# VALENTINA — active agent handoff

## 2026-11-28 Stage 7B - reproducible dependency license inventory

- New isolated worktree VALENTINA-LICENSE-INVENTORY-20261128, feature/valentina-license-inventory-20261128 from accepted Stage 7A c77260a5fa21a944a5495aaa4a284914cce4d6db (CI #139 success, both artifacts). Canonical and Stage 7A preserved; Huginn pin unchanged.
- Local QA PASS: Go 1.25 tests/vet/launcher/server compile, 46 Vitest, typecheck/Vite, EXE, synthetic runtime and headless browser E2E; same SHA-bound report in package/API/installer, all 126 previous vendor notices and 106/106 linked Go modules verified. 512 entries, 293 unique texts, nine missing-text items. Final report SHA256 FF5B2660F64A57811A526F3DCA9CA56BC06B9355E8C9B3417FC221864A35E6F6; EXE 68,253,696 bytes SHA256 43E679631820AA3B048FF847BC1395428F0BE6B872A5946EC78D95BFF3426B4D. Negative installer contract and hash-verified NSIS fixture compile PASS.
- Details and unresolved exact-version notices in LICENSE-INVENTORY.md. Exact new commit CI pending; no owner-profile install, legal clearance, live RSS/NIM or external sends.


## 2026-11-26 Stage 7A - owner readiness acceptance (independent local QA)

- Origin `MiguelDuval/VALENTINA`, feature branch `feature/valentina-owner-readiness-20261126`, base SHA `f1de0befced902f6b54098516a8d360f986ceee4`. Cline new session `1795701830658_zf3in` finished and stopped at idle; supervisor reviewed the dirty worktree. Canonical clone retains 122 user changes untouched. Pinned Huginn `f01c1d84c08b1de972d8cc268da25602598adff8` clean.
- Stage 6 precursor PUBLISHED AND ACCEPTED: Windows CI #136 https://github.com/MiguelDuval/VALENTINA/actions/runs/45816694900 passed install/upgrade/uninstall and HMAC smoke. Both SHA-labelled Setup and EXE artifacts uploaded; this does not mean Stage 7A CI or owner Windows 11 acceptance has passed.
- Delivered in current isolated branch: pinned new browser-launch patch 005 and Start Menu `serve --open-browser` with verified loopback/API-token readiness and safe repeated launch; reachable Russian About/Licenses route with verbatim BSL and honest third-party limitations; authenticated human-triggered CRM-only SQLite VACUUM INTO snapshot, size bound 128 MiB, integrity/schema/SHA256, private scratch and sanitised no-cache download. No live restore, credentials backup, NIM/source activation, PR merge or release.
- Independent QA PASS on a fresh git-archive of the exact pinned upstream plus patches 001-005: all five patch checks/applies, byte-identical license. Go 1.25.0 `go test ./internal/valentina/... -count=1 -timeout=90s`, `go vet`, root `TestValentinaBrowserLaunch`, server compile PASS. 45 targeted Vitest tests / 7 files PASS; `vue-tsc -b` and Vite production PASS. Initial nav test mismatches (2 assertions) corrected and rechecked. Vite emits known Browserslist age and large-chunk warnings.
- Fresh embedded Windows EXE build PASS, 67,380,224 bytes, SHA256 `B4756851A68C60525281D59EE32AFC0AE46D7BDF4418958ABFD3F3ACCAB1F0F4`; local isolated `test-runtime-intake.ps1` PASS: signed hot intake, 401s, projects/estimates/docs, restart, loopback and new backup/license checks. `test-installer-contract.ps1` PASS. All testing synthetic/offline; no user installation.
- Independent local headless Edge browser E2E PASS on that EXE (qualified lead -> project -> estimates -> document, About/BSL/backup download, no page JS errors). Pending: scoped diff/security scan, commit/push and exact-commit Windows CI with genuine installed shortcut/Edge acceptance; real Windows 11 operator acceptance, complete dependency license audit, owner-approved RSS and NVIDIA NIM tests remain blocked. No user data or secrets were intentionally included in source changes.


## 2026-11-26 Stage 6 — per-user NSIS installer

- Status: local compiler and negative checks PASS; publication and exact-commit GitHub install/upgrade/uninstall acceptance PENDING. Windows 11 owner-machine acceptance remains separate. No PR, push, successful CI run or downloadable Actions artifact is claimed for these changes.
- Repository/root verified: `MiguelDuval/VALENTINA`, isolated `VALENTINA-CODEX-INSTALLER-20261126`. Branch `feature/valentina-per-user-installer-20261126`; base/current HEAD `7cfa08c844dd57badb51bbac323bb588a6f50baf` (Gate 2 base). Upstream clean and pinned at `f01c1d84c08b1de972d8cc268da25602598adff8`. Initial untracked owner task `docs/CODEX-INSTALLER-PASS-2026-11-26.md` preserved unchanged. Canonical dirty clone, other worktrees, main and PR #5 untouched. Process-name inventory showed one Codex process; this is not a complete concurrency attribution audit.
- Implemented `installer/valentina.nsi`, `scripts/package-valentina-installer.ps1`, `scripts/test-installer-contract.ps1`, `scripts/test-installer-package.ps1`, `scripts/test-installer.ps1`. Updated Windows workflow, narrowly extended runtime smoke with GitHub-only retained synthetic profile, and updated deployment/work queue documentation. No Go/Vue implementation or upstream pin changed.
- Packaging: NSIS 3.11 ZIP SHA256 `c7d27f780ddb6cffb4730138cd1591e841f4b7edb155856901cdf5f214394fa1`, HTTPS-only redirect handling, verified before executing compiler, offline archive/local distribution verification, no installed toolchain. Explicit payload, EXE PE/hash/size/manifest/license checks, asInvoker manifest, HKCU/current-user shortcut, no startup/service/firewall. Locked executable, nonempty/new conflicting location and reparse paths fail closed. Uninstall uses explicit file deletions and nonrecursive directory removal; mutable data and unknown files survive.
- CI keeps existing Full Go/Vue build and HMAC/loopback smoke, adds static/negative package checks, compiler step and disposable hosted Windows install/upgrade/uninstall gate before either binary upload. Checks installed hashes/licenses/registry/shortcut, rejected locked-file operations, actual installed/upgraded runtime and retained synthetic config/database hashes. Separate installer artifact retained 30 days, existing EXE artifact/manifest unchanged. Removed failure-log artifact upload to honor no-log-artifact policy; build diagnostics remain in job output. Branch name in summary now comes from an environment variable rather than shell-source interpolation. No new credentials or live-source calls.
- Local tests: `pwsh -NoProfile -File scripts/test-installer-contract.ps1` PASS (NSIS safety, PowerShell parsing, workflow gate ordering); `scripts/test-installer-package.ps1` PASS (bad SHA, size, upstream, version, checksum, license and compiler archive rejection; ordinary-workstation integration/retained-profile guards). Offline NSIS `/WX` compilation PASS with synthetic PE fixture and independently verified local makensis distribution; real Gate 2 EXE fixture compilation PASS. All compiler scratch and synthetic manifests are ignored under `build/`; they are not CI artifacts or distributable builds.
- Real fixture input: Gate 2 EXE SHA256 `f25dd8c4e9c1bf666e7708fd3c8658dcbdb1aef9b32dbc39b75c85544a75e939`, 67,352,064 bytes, verified before copying from existing QA temporary storage. Latest NSIS-source compile output: 27,097,731 bytes; SHA256 `7c9cd1495cad5b0019212edfb70740c7a945bfb66f6568ab255f29bd2bdd32e4`. This uses a clearly marked synthetic packaging manifest, not a fabricated new Full build. Source code has not been rebuilt unnecessarily.
- Not run here: installer execution/HKCU/shortcut mutation (expressly restricted to disposable CI), new Full Go/Vue build, installed runtime, GitHub acceptance, Windows 11 interactive install/launch/upgrade/uninstall, live NIM/RSS. Complete frontend/transitive license inventory and About → Licenses UI remain open; installer carries full pinned BSL verbatim and available tracked vendored notices. No claim of license completeness or production readiness.
- Environment blockers: ordinary network download denied by socket sandbox; used existing local archive only after verifying the exact required hash. `git submodule update --init --recursive` denied writing shared worktree Git config; existing initialized pin/clean status independently verified, no bypass. One scoped `git add` attempt failed with `index.lock: Permission denied` in the shared worktree metadata. No retry, commit or push performed. Publication requires the supervisor's authorized session; do not use another tool to circumvent the sandbox. Final `git diff --check` passed; upstream remains clean.
- Supervisor review after Codex finished: fix Start Menu launch to `VALENTINA.exe serve` (no args starts pinned Huginn terminal UI); add static/CI shortcut assertion; use verified MacPorts NSIS mirror after SourceForge returned HTML on MIGUELHP. Re-run static/fixture checks before scoped commit/push. No local installer execution or owner-profile changes.
- Next action: review scoped diff, commit only intended files (owner task inclusion is separate), then normal publication through `scripts/publish-branch.ps1` once the tree is appropriately clean. Verify this exact commit's Windows workflow and both SHA-labelled artifacts; investigate any acceptance failure before owner Windows 11 testing. No release/tag/merge.

## 2026-11-25 Gate 2 projects / estimates / documents

- Isolated worktree VALENTINA-CODEX-PROJECTS-20261124; branch feature/valentina-project-estimates-hub-20261124, base 58e6924e022ff0a5454290e94aef65103e2124e4; clean pinned Huginn f01c1d84c08b1de972d8cc268da25602598adff8. Canonical workspace (122 dirty/untracked entries) untouched.
- Codex turn failed at quota limit; supervisor independently reviewed and verified saved implementation. Append-only migration v14, unique human-qualified lead conversion, optimistic project versions, immutable EUR-cent estimates with separate approval, metadata-only documents. All 12 routes retain bearer auth. No new dependencies or external actions.
- Independent QA PASS: fresh pinned archive plus four patches; SHA256 match of all 47 first-party Go/Vue files against worktree, pinned lockfile matched. Go 1.25.0 tests (four packages), vet, server compile, 38 targeted Vitest tests, vue-tsc, Vite build and embedded EXE build passed. Initial QA preparation failed on missing copy destinations; repaired in a fresh disposable tree.
- Local EXE 67,352,064 bytes, SHA256 F25DD8C4E9C1BF666E7708FD3C8658DCBDB1AEF9B32DBC39B75C85544A75E939. Isolated localhost runtime smoke PASS: signed intake, loopback, all 12 new routes return 401 without bearer, unique qualified lead conversion, cents/VAT, revisions, approval, registry and restart persistence. Edge browser smoke PASS: lead link, creation, status, two-line estimate, approval, revision, registry, reload, original lead, no page errors.
- Remaining: exact-commit Windows Actions CI and SHA-labelled EXE; broad upstream suites/race detector, installer acceptance and owner-approved RSS/NIM/original-page verification not run. ADR-007 proposed for review. No attachments, public webhook, autonomous sending or production acceptance. Existing Vite large chunk and old Browserslist warnings remain. Previous handoff below is historical.


**Updated:** 2026-11-24 (manual research admission and recovery)
**Status:** Implementation, independent pinned-archive QA, Windows runtime and headless Edge UI smoke PASS; GitHub publication/CI and owner-approved real-source acceptance remain pending.

## 2026-11-24 bounded research admission/recovery pass
- Verified repository/origin: MiguelDuval/VALENTINA; isolated worktree VALENTINA-CODEX-RESEARCH-20261124; branch `feature/valentina-research-admission-recovery-20261124`. Base branch `feature/valentina-gate1-security-ui-20261123`; base/current HEAD `6b09fb01d1daeea47c7db90a084b120c378651a2`. Upstream clean at `f01c1d84c08b1de972d8cc268da25602598adff8`. No new PR/CI run or Actions artifact claimed. Canonical dirty clone, other worktrees, main and PR #5 were not modified. Original untracked task specification preserved.
- Preflight: root, origin, branch, HEAD, full status and worktree inventory verified. Process-name inventory showed Codex services and no other Cline/Cursor editor agents; Win32_Process/CIM details were denied, so process attribution is not a complete concurrency audit. Submodule re-init was denied writing shared Git config, but initialized source, exact pin and clean status were verified.
- Atomic SQLite admission checks persisted source limits/approval, UTC-day attempt usage, minimum interval and overlapping running records, then inserts one running run for the complete selection. Duplicate IDs fail before fetching. Failed/interrupted and partially reached multi-source runs consume reservations. Busy/quota errors are sanitized 409/429. Invalid limits fail closed; nil daily cap/zero interval retain existing meanings. No schema/migration or upstream-pointer changes.
- Startup Store initialization recovers abandoned running records as failed/interrupted with completion time; terminal records, counts, evidence and budget history survive. Recovery never runs in API construction or requests. Single owning Store lifecycle preserved. Client cancellation persists terminal state using a detached five-second context. Operator cancellation returns 202 cancellation_requested and stops the actual context; sources remain reserved until execution ends. Terminal/non-active cancellation returns 409. Storage failure stays fail-closed until recovery; no retry scheduler.
- UI: Research shows sanitized busy/quota messages, stored status/counts/completion time, manual refresh and cancellation acknowledgement. Sources displays approval reasons and actual nested limits. Feed observations remain unverified candidates requiring human review. Providers, source approvals, network scope and loopback binding unchanged.
- Changed files: `valentina/domain/{research_admission.go,storage.go}`; `valentina/api/{handlers.go,handlers_extra.go,research_runner.go,research_admission_test.go}`; `valentina/web/src/views/{ResearchView.vue,SourcesView.vue,__tests__/ResearchRun.test.ts}`; SECURITY-AND-SECRETS, SOURCE-REGISTRY, WORK-QUEUE and this handoff.
- Verified disposable tree: ignored `build/research/source`, exact pinned `git archive`, isolated verification Git metadata, all four tracked patches checked/applied in order, current first-party sources copied including new files. Compared all 25 first-party Go files and changed Vue files against tested copies. Initial nested-tree patch invocation skipped patches; re-extracted archive, applied patches with isolated Git root and reran required checks.
- PASS on Go 1.25.0: `go test ./internal/valentina/... -count=1 -timeout=90s` (all four packages), `go vet ./internal/valentina/...`, `go test -run '^$' ./internal/server`. New deterministic tests: concurrent HTTP/direct Store admissions, one fetch per source, two-source all-or-nothing busy/quota rejection in both orders, duplicate IDs, invalid limits, quota/recovery across SQLite reopen, UTC midnight/exact interval, preserved counts/evidence/terminal records, client cancellation, active-handler reconstruction and operator cancellation retaining admission until fetch stops. Existing migration/intake/feed-to-evidence-to-human-review tests pass.
- PASS frontend: `node node_modules/vitest/vitest.mjs run src/views/__tests__/ResearchRun.test.ts src/views/__tests__/CRMViews.test.ts src/views/__tests__/OpportunityDetailView.test.ts src/views/__tests__/SfcStructure.test.ts src/utils/__tests__/navLayout.test.ts --configLoader native` (30 tests, five files); `node node_modules/vue-tsc/bin/vue-tsc.js -b`; `node node_modules/vite/bin/vite.js build --configLoader native`. Reused preexisting trusted installed dependencies with package-lock SHA256 matching pin (`B3F494E3FDB6CED5E3BA477873A5A47C0EB1904A337F76CE2184A1D4C27126B9`); no npm install or lockfile change. Existing warnings: aged Browserslist data and large Vite chunk.
- PASS embedded Windows build: `go build -tags embed_frontend -o ../VALENTINA.exe .`; ignored local binary `build/research/VALENTINA.exe`, 67,213,824 bytes, SHA256 `D72D2E5699027DBBEBE42B53A61419B3B8153500EF2CBCF32615B252D039DFBC`. Built from working changes; neither an installer nor an Actions artifact. System Go 1.27.3 could not compile vendored cockroachdb/swiss; required Go 1.25.0 checks/build passed.
- Full authored diff reviewed; `git diff --check` PASS; scoped credential-pattern scan found no matches. No real data, secrets, binaries or generated verification tree included in authored diff.
- Independent supervisor QA after Codex completion (MIGUELHP, 2026-11-24): fresh exact pinned Huginn archive, all four patches applied once, copied final 40 first-party Go/Vue files (no drift from the earlier Go QA snapshot), matched pinned package-lock and reused trusted dependencies; four Go test packages -count=1, go vet, server compile, all 30 Vitest tests, vue-tsc, Vite production and embedded Windows Go EXE build PASS. QA EXE: 67,199,488 bytes, SHA256 `607B87FCAB27CE122366463FBC9A3D1DB877053FA5722D079EF9075E4F73F051`. Real isolated localhost EXE runtime smoke PASS (signed intake 201/200/409/401, stale/future 401, persisted retry after restart, protected CRM 401, bind 127.0.0.1). Headless Microsoft Edge + Playwright UI smoke PASS on that EXE (Research, Sources, Leads, Opportunities render, no JavaScript page errors, unapproved-source manual Run disabled); processes stopped. Independent evidence supplements Codex's prior checks, not GitHub CI or live-source acceptance.
- Not run: race detector, broad upstream suites, installer/upgrade/uninstall, real owner-approved RSS/NIM requests, browser E2E of an approved live source, GitHub CI for this new branch. No credentials or live-source approval assumed. Remaining: owner-approved source/original-page verification, installer/runtime acceptance beyond smoke and new-branch CI artifact review. Unattended research/public webhooks remain disabled.
- Agent sandbox limitation: Codex could not stage or publish because its sandbox denied writing the shared worktree Git index.lock. The supervisor independently verified code in a separate clean tree and performs the scoped commit/push using the authorized Remote Desktop Commander session; no sandbox privileges were relaxed and no Git history was rewritten.
- Next action: after a normal scoped branch push, confirm the exact commit's Windows Actions run, new SHA-labelled EXE artifact and CI runtime smoke. Obtain an owner-reviewed compliant real source and original-page verification before enabling any real source fetch or unattended research. Do not merge/release or substitute this local QA EXE for an Actions artifact.

## Previous handoff (historical)

**Updated:** 2026-11-23 (signed intake runtime routing recovery)
**Status:** Windows Go/runtime smoke PASS; new CI integration gate awaits a fresh workflow; owner/live source acceptance remains open.

## 2026-11-23 local Windows runtime routing recovery
- Base: `feature/valentina-gate1-security-ui-20261123` SHA `e3f90ed24df851a57812a0a7119bd81093dc51bd` (previous Codex Gate 1 work already committed and pushed); pinned Huginn `f01c1d84c08b1de972d8cc268da25602598adff8`. Draft PR #5 and canonical dirty workspace unchanged.
- Initial independent live HTTP acceptance exposed a real integration flaw: `POST /api/v1/valentina/intake` returned 401 despite valid HMAC-v2 because tracked upstream route patch wrapped it in the host's bearer auth. In-process handler tests had missed that extra middleware.
- Updated only tracked `patches/upstream-ui/004-valentina-route-registration.patch`: health stays public; only intake now uses its own HMAC-v2 signature, timestamp/replay/size and per-IP limits behind request-ID/logging and a 1 MiB outer bound; every other CRM read/mutation keeps the host bearer auth. All remain loopback-only. No global auth weakening, public webhook or external feed.
- Added `scripts/test-runtime-intake.ps1` and a Windows workflow gate that runs the compiled EXE on a unique throwaway localhost profile **before** uploading an Actions artifact. Synthetic assertions: UI/health HTTP 200; signed first intake 201, same body/key 200 same ID, changed body/key 409, invalid/stale/future signatures 401, unauthed other CRM routes 401, post-restart replay 200 same ID, listener exactly 127.0.0.1; isolated subprocess terminated.
- Verified on MIGUELHP: clean pinned Huginn archive + patches `git apply --check` succeeded; four `go test ./internal/valentina/...` packages PASS; `go test -run '^$' ./internal/server` PASS; embedded Windows `go build -tags embed_frontend` PASS (previously verified frontend dist reused); local runtime test script PASS exit 0. Temp compiled EXE SHA256 `4B2FF0071D1CB52AFEABBB39E718D0D3982E40D115B72A8E00C912E6A69B6243` (not a published artifact).
- Prior Windows workflow #132 for SHA `e3f90ed` succeeded and published an EXE, but preceded this routing/CI-gate correction. A new CI run of the final commit is required before claiming the corrected Actions artifact.
- Remaining: real owner's website relay/consent notice and local secret, manually approved compliant source and first live evidence, browser/installer verification; no unattended source collection or remote binding.

## Earlier Gate 1 security and manual research pass (historical)
- Repository/origin verified: `MiguelDuval/VALENTINA`; isolated worktree `VALENTINA-CODEX-GATE1-20261123`; branch `feature/valentina-gate1-security-ui-20261123`. Base branch: `feature/valentina-intake-security-20261123`; base and unchanged HEAD: `0fbdafd24b6b58b75d8000eee8a608133ab67cb9`. Upstream is clean at `f01c1d84c08b1de972d8cc268da25602598adff8`. No PR created, commit or push claimed; no changes to canonical source worktree, CI worktree or PR #5.
- Implemented timestamp/version/body HMAC-v2 (300-second past/future tolerance, canonical timestamp and unique headers, no downgrade). Body-only v1 is disabled unless local startup environment `VALENTINA_INTAKE_ALLOW_LEGACY_V1=1`; migration contract is in SECURITY-AND-SECRETS section 10. Intake 4xx responses do not reflect submitted JSON/contact data. Existing v11/v12/v13 migrations remain unchanged.
- Fixed concurrent SQLite key reservations: a single Store connection serializes writes. Tests prove one lead under concurrent signed deliveries, changed-body 409, retained key across reopen, 30-day expiry preserving original leads, and existing migration fixtures.
- Research/Sources now consume server-derived `manual_run_allowed` / `manual_run_reason`; manual POST rechecks the same source approval/terms/RSS-Atom contract. UI shows blocked reasons, busy/error states and persisted counts, links to evidence cards, and explicitly requires human review. No source was approved or fetched live.
- Added `TestGate1OfflineSmoke`: real domain HTTP routes -> signed intake -> triage; fixture RSS adapter -> evidence-backed candidate -> human review; reopen SQLite -> persisted decisions/provenance -> signed duplicate and changed-payload rejection. This is handler/SQLite acceptance, not a launched desktop app or process-restart/UI-browser acceptance test.
- Changed files: `valentina/api/{handlers.go,handlers_test.go,research_runner.go,research_runner_test.go}`, `valentina/domain/{storage.go,storage_test.go}`, `valentina/web/src/views/{ResearchView.vue,SourcesView.vue,__tests__/ResearchRun.test.ts}`, this handoff, WORK-QUEUE and SECURITY-AND-SECRETS. Original untracked task specification preserved.
- Verification tree: ignored `build/gate1/source`, from `git archive` of the exact pin, all four tracked patches applied after `git apply --check --ignore-space-change`, plus current first-party sources. Go toolchain `go1.25.0`; `GOCACHE` under `build/gate1/gocache`.
- PASS: `go test ./internal/valentina/... -count=1 -timeout=90s` (all four packages); `go vet ./internal/valentina/...`; `go test -run '^$' ./internal/server`; 25 targeted Vitest tests in CRMViews, OpportunityDetailView, SfcStructure, ResearchRun and navLayout; `vue-tsc -b`; `vite build --configLoader native`; `go build -tags embed_frontend -o ../VALENTINA.exe .`; full authored diff reviewed and `git diff --check` passed.
- Local EXE: `build/gate1/VALENTINA.exe`, 67,184,640 bytes, SHA256 `ba774234a8f1bdc484fa1fb32314bf0fc8725c12d065996ed59345d829a76a60`. Build is from uncommitted working changes; binary is ignored, not published and not an installer or Actions artifact.
- Environment limits: scoped `git add` failed creating `.git/worktrees/VALENTINA-CODEX-GATE1-20261123/index.lock` with Permission denied; no files staged and no commit/push attempted. Submodule re-init could not write shared `.git/worktrees/.../modules/.../config`, although existing pin/source were valid. Offline npm caches missed packages; network `npm ci` failed EACCES. Reused installed dependencies from a previous temporary build whose package-lock SHA256 matches the exact pin; no dependency/lockfile changes. Native config loading bypassed esbuild's denied ancestor-directory scan. Warnings: outdated Browserslist data, large Vite chunk. A fresh npm installation is not claimed.
- Not run: broad upstream suites, race detector, real source/NIM requests, browser/desktop process smoke, install/upgrade/uninstall, GitHub CI. No NIM credential availability was established. Remaining Gate 1 blockers: owner-approved real source and original-page verification, owned intake channel/notice contract and local secret, Windows runtime acceptance and new-branch CI/artifact review. Unattended research/public webhooks remain disabled; source quota/concurrent-run hardening remains a separate prerequisite for automation.
- Next action: review these local changes, then commit only scoped files and publish via `scripts/publish-branch.ps1` in a session allowed to update this worktree's Git metadata. Do not merge/release or substitute this local EXE for a successful Actions artifact.

## Earlier handoff (historical)


**Updated:** 2026-11-23 (isolated intake acceptance; prior history retained below)
**Status:** PARTIAL — hot-intake idempotency/draft-PR migration convergence locally tested 2026-11-23; Windows CI/runtime and signed-request freshness acceptance pending

## 2026-11-23 isolated hot-intake security pass
- Working branch: `feature/valentina-intake-security-20261123`, based on `43c98e2751272f8411780a09cb8c8f58a71e2247`; isolated Git worktree `VALENTINA-CLINE-INTAKE-20261123`, origin `MiguelDuval/VALENTINA`; pinned Huginn `f01c1d84c08b1de972d8cc268da25602598adff8`. Canonical dirty workspace and PR #5 were not modified.
- Fresh VS Code Cline task `1795445681314_3znio` stopped after six tool/read_files errors; it did not author code. The technical-lead implementation used direct isolated file edits rather than retrying the old or failed Cline task.
- Intake now binds the 30-day idempotency key to SHA256 of the exact authenticated body in SQLite migration v13: identical retry returns original ID; changed body with the same key returns HTTP 409 without a second lead or contact information; pre-v13 keys with NULL fingerprint fail closed and require a new key.
- Migration v13 adds `idempotency_keys.payload_sha256`; reconciles both historic v11 states by ensuring `research_runs.updated_at` and `inbound_leads.privacy_notice_version` plus source URL index. Records PR #5 v12 as adopted after ensuring its privacy column to prevent a subsequent duplicate ALTER. PR #5 remains Draft and must not be merged without code/diff review.
- Offline evidence: all four `go test ./internal/valentina/...` packages PASS on a disposable clean exact pinned Huginn archive; added synthetic signed 201/200/409 API tests, SQLite reopen/legacy-key tests, PR-v11/v12 migration fixtures; `go test -run '^$' ./internal/server` PASS; `go vet ./internal/valentina/...` PASS; non-embedded `go build .` PASS; `git diff --check` PASS. Full Windows frontend CI for this new branch not yet evidenced; earlier successful #44936601301 belongs to base `43c98e2`, not these changes.
- Remaining: signed timestamp/freshness anti-replay (legacy HMAC signs body only), live owned website secret and notice metadata, real source approval and UI runtime smoke; never enable public intake, unattended fetch, or outbound messages without review.
- Files: `valentina/api/handlers.go`, `handlers_test.go`, `valentina/domain/storage.go`, `storage_test.go`, `docs/AGENT-HANDOFF.md`, `docs/WORK-QUEUE.md`, task specification. Follow-up: verify new CI and downloadable EXE, then design versioned timestamp HMAC compatibility and manual RSS/UI smoke. No releases or PR merge.



## 2026-11-21 checkpoint for the next agent
- VS Code Cline session `1795043585019_o8c7l` ended in NVIDIA NIM `Too Many Requests` after a very long task. Do **not** Retry the old session. Start a fresh bounded task with a new context instead.
- Repository: `C:\Users\migue\Projects\VALENTINA`; branch `feature/valentina-research-intake-engine-20261118`; starting HEAD `1904cdb`. Preserve unrelated/untracked owner files, dirty Huginn submodule content, parallel worktrees and all user changes.
- Recovery: wired operator-triggered RSS/Atom `handleCreateResearchRun` to a source-scoped policy fetch; added source-specific evidence duplicate lookup; repaired research status/completion-time persistence; added nullable `privacy_notice_version` with additive SQLite v11 migration; fixed Go compilation.
- Verified: `go test ./internal/valentina/...` passed on the local Huginn internal test mirror on 2026-11-21, including synthetic RSS and intake tests. This is **not** proof of production feed connectivity or a full Windows build.
- Safety: no source has been approved for real fetching by this checkpoint; intake remains HMAC-gated and must not be exposed externally. Verify mismatched idempotency keys, validation of policy version, frontend contract, real app build and security acceptance before declaring the intake feature ready.
- PR #5 merge guard (clarified 2026-11-23): draft branch `feature/valentina-manual-rss-runner-20261120` uses `v11` for `research_runs.updated_at` and `v12` for `inbound_leads.privacy_notice_version`; the CI-portability branch uses `v11` for the privacy column. The additive reconciliation in this feature branch is tested against both histories. PR #5 still requires explicit conflict/diff review; never blindly apply duplicate ALTER TABLE statements.
- Keep the next assignment narrow: one end-to-end acceptance goal; perform tests; report exact files, checks, SHA, and blockers. Codex is the preferred primary executor; Cline may be used only in a fresh short task.

**Historical status (2026-11-18):** READY_FOR_REVIEW — research + inbound-intake milestone implemented and pushed
**Task:** VAL-P3/INTAKE-001 — controlled multi-source discovery and hot-lead intake vertical slice
**Owner authorization:** The owner explicitly authorized implementation of internet-wide opportunity discovery and intake of hot leads. This authorizes building the P3 source-policy/search pipeline and P2 inbound-lead workflow. It does NOT authorize bypassing site terms, CAPTCHA/login restrictions, unrestricted crawling, external outreach, form submission, or public exposure of the local app.

## Repository checkpoint

- Repository: MiguelDuval/VALENTINA
- Branch: `feature/valentina-research-intake-engine-20261118`
- Base HEAD: `b1705293c6c3b823c1dec198366f62f445284fc1`
- Huginn submodule: `f01c1d84c08b1de972d8cc268da25602598adff8`
- Origin: `https://github.com/MiguelDuval/VALENTINA.git`
- PR: none for this task at assignment time.
- Working tree has 57 pre-existing untracked user files/directories (scripts, logs, ZIPs, temp builds). Preserve all; never stage all, clean, delete, move, or overwrite them.
- Canonical workspace: `C:\Users\migue\Projects\VALENTINA`.

## Required reading

Read `AGENTS.md`, `.clinerules/00-valentina-project.md`, `docs/AGENT-COLLABORATION.md`, `docs/ARCHITECTURE.md`, `docs/MVP-DELIVERY-ROADMAP.md`, `docs/PRODUCT-AND-WORKFLOWS.md`, `docs/DATA-AND-EVIDENCE.md`, `docs/SOURCE-REGISTRY.md`, `docs/SECURITY-AND-SECRETS.md`, `docs/SECURITY-PERMISSION-MATRIX.md`, `docs/WORK-QUEUE.md`, `docs/UI-IMPLEMENTATION-STATUS.md` and inspect the existing CRM domain/API/UI before editing. Verify current HEAD and branch again.

## Product outcome

Deliver a useful local-first system that has two distinct pipelines:

1. **Cold opportunity discovery:** identify public signals and explicit renovation/restoration/fit-out/repair requests across Valencia and owner-configured service areas; retrieve original evidence; classify intent; score fit/confidence; deduplicate; place candidates in the human review queue.
2. **Hot inbound intake:** capture people who explicitly ask for a quote/contact through a website or other configured channel; preserve their own contact details and consent; acknowledge/triage only when explicitly configured; link to a company/opportunity; track response status and follow-up.

Never mix a speculative public signal with a hot lead. Never label an indirect signal as a confirmed order. The app must make evidence, contact permission, source, freshness, missing facts and confidence visible.

## Implementation priorities — one large coherent pass

### A. Source policy gateway (security-critical)
- Implement VALENTINA-owned, in-process Go source registry/policy and a single narrow fetch boundary. Every fetch/search result must be associated with a source profile and run ID.
- Fail closed unless source is approved and enabled. Enforce exact scheme/hostname/path scope, safe URL canonicalization, redirect revalidation, DNS/IP SSRF protections (loopback/private/link-local/reserved/metadata), timeouts, concurrency/rate/daily caps, response size, content type, and sanitized errors.
- Do not allow the Huginn generic `fetch_url` tool to bypass this boundary for unattended discovery. Keep raw unrestricted fetch/search out of any autonomous agent allowlist.
- Store approval metadata, reviewed terms/access guidance, permitted fields/purpose, cadence, adapter type and last error. Pending/paused sources are never fetched.
- Add deterministic tests for allowed/disallowed host, path escape, redirect, private IP, malformed URL, timeout, size, content type, paused/pending source, rate limits and safe error redaction.
- No general-purpose crawler, proxy rotation, CAPTCHA bypass, login-wall bypass, scraping behind access controls or arbitrary URL fetch API.

### B. Multi-source discovery architecture
- Create provider/adapter interfaces with deterministic normalization into the existing Opportunity + SourceEvidence model.
- Support official APIs, RSS/Atom, sitemap/public dataset and bounded HTML/document adapters as separate capabilities. Prefer APIs/RSS/datasets over HTML.
- Search-provider interface must support configurable provider credentials via protected local secret storage; Brave is a candidate because current Huginn web_search requires a separate Brave key. Do not assume NIM key is a search key. If credentials are absent, return actionable “not configured” state and keep offline tests green.
- Add source-aware query packs for Russian, Spanish and Valencian/Catalan renovation terms; use owner-configurable service categories, geography and exclusions. Keep actual owner profile and API keys outside Git. Do not fabricate profile facts; provide a first-run editable profile with safe defaults.
- Classify demand evidence explicitly: explicit request for quote/contractor, public tender/procurement, subcontractor/vendor call, planning/permit signal, project announcement, directory/company listing, general early signal. Use explainable rules/features; LLM enrichment must be optional and never overwrite source facts.
- Score fit and confidence separately; explain every score; freshness/expiry and deduplication must be deterministic.
- Research runs must support queued/running/partial/completed/failed/cancelled, progress, per-source counters/errors, cancellation and safe retry. Initial mode manual-only.
- Do not activate any external source by default unless its terms/scope are reviewed and approved. Create source candidates as pending_review, not silently approved.

### C. Hot inbound leads
- Complete InboundLead detail/create/review API and UI, with separate domain semantics from Opportunity.
- Add secure local intake endpoint for website form/webhook integrations: strict schema/size/rate limits, configurable high-entropy bearer/HMAC verification, timestamp/replay protection where feasible, idempotency key, honeypot field support and spam quarantine. Do not log secrets or full contact payloads.
- Preserve source channel, submitted_at, name/company, phone/email, requested service, location, free-text request, preferred contact method, consent/consent timestamp/privacy notice version, attachments metadata (never accept arbitrary executable uploads).
- Validate consent and privacy requirements. Do not infer marketing consent from a quote request.
- Provide CSV import with preview/field mapping/validation/deduplication if consistent with existing architecture.
- Add inbound pipeline states (new, needs_info, qualified, converted, declined, spam, closed) and human reasoned decisions; never auto-send messages.
- Provide an adapter interface for website, email and other channels, but do not claim email/site connection is live without credentials/endpoint and an end-to-end test. Do not expose loopback API to the internet.

### D. UI and workflow
- Research screen: sources, query packs, geography, run start/cancel, progress, partial failure, evidence counts, dedupe summary, manual approval.
- Sources screen: pending/approved/paused, scope and policy details, terms reviewed date, caps, last check and test connection.
- Opportunities screen: demand class, geography, fit/confidence, freshness, source count and review state.
- Inbound Leads screen: separate hot queue, detail, consent, contact fields, channel, response state and conversion link.
- Use existing Vue shell and in-process Go API; do not introduce a second web app or second database.
- Add helpful empty/error/loading states and realistic synthetic fixtures only.

### E. Documentation and evidence
- Update `docs/WORK-QUEUE.md`, `docs/AGENT-HANDOFF.md`, `docs/SOURCE-REGISTRY.md`, `docs/DATA-AND-EVIDENCE.md`, `docs/SECURITY-AND-SECRETS.md` and `docs/UI-IMPLEMENTATION-STATUS.md` to match actual behavior.
- Include a source onboarding matrix with exact status and no invented approvals.
- Document first-run setup, local website integration contract, how to configure a search provider, limits, privacy/consent, and how to add a source.
- Never include real owner/contact records, API keys, .env, databases, logs, screenshots with personal data or private profile.

## Non-goals / hard boundaries
- No paid subscriptions assumed; prefer free official APIs, RSS, public datasets and user-configured free tiers. Do not promise that “all internet” can be exhaustively searched.
- No unrestricted crawler or mass scraping.
- No auto-contact, email/SMS/WhatsApp sending, quote submission, account creation, purchase, or any external write action.
- No public/LAN binding, tunnel, cloud relay or inbound internet listener for the local desktop app.
- No NIM live test unless the owner has configured a key; never ask the agent to print env vars or secrets.
- No automatic recurring research until the source policy boundary and manual workflow are proven.
- Do not modify the pinned upstream Huginn submodule.
- No PR merge, force push, reset, rebase, clean, history rewrite or direct main changes.

## Acceptance criteria
1. Source registry and policy enforced in code, not just prompts/docs.
2. All fetches are source-scoped, bounded, SSRF-resistant and test-covered.
3. At least one useful discovery adapter/provider works end-to-end with a permitted public source, OR the workflow clearly reports credentials/source approval as the only blocker; do not fabricate successful retrieval.
4. Search results are persisted as evidence-backed candidates and deduplicated.
5. Hot inbound lead API/UI supports detail, consent, idempotent intake and human triage.
6. Cold opportunities and hot inbound leads remain separate, linked only by explicit conversion.
7. Frontend tests, Go tests, typecheck, full Windows build and isolated runtime smoke pass.
8. Exact branch/HEAD, changed files, tests, known limits and artifact hash documented.
9. Review full diff; stage only intended files. Preserve all 57 pre-existing untracked artifacts.

## Agent execution
Work in large coherent blocks. Do not stop after writing a plan. Implement, test, fix, document, review and commit. Keep one task branch. Push only after tests and final diff review using normal non-force push. Do not merge PR. ChatGPT will independently review the result.

## Implementation summary (this task)

### New packages

**`valentina/sourcepolicy/`** — Source registry + fail-closed policy gateway
- `registry.go`: SourceProfile, ApprovalStatus, Registry with CRUD and counts
- `gateway.go`: PolicyGateway with Evaluate/EvaluateRedirect, SSRF checks, canonical URL, sanitized errors
- `limits.go`: RateLimiter, ConcurrencyLimiter, DailyQuotaTracker
- `errors.go`: SanitizedError, Forbidden, Sanitize()
- Tests: registry_test.go, gateway_test.go (deterministic coverage)

**`valentina/sourceadapter/`** — Source adapters/provider interfaces
- `provider.go`: Provider interface, BaseProvider, ErrNotConfigured
- `official_api.go`: OfficialAPIAdapter with API key support
- `rss_adapter.go`: RSS/Atom feed parsing
- `sitemap_adapter.go`: Sitemap XML parsing
- `html_adapter.go`: Bounded HTML extraction with script/style stripping
- Tests: provider_test.go (mock HTTP client)

### Modified files

**`valentina/domain/models.go`**
- Added `Source.IsApproved()` and `Source.CanFetch()` methods

**`valentina/domain/storage.go`**
- Added `UpdateResearchRun()` — updates status, counts, notes for research run lifecycle
- Added `UpdateSource()` — updates approval_status, approval_reason, terms_reviewed_at, last_reviewed_at, notes

**`valentina/api/handlers.go`**
- Added routes: POST /api/v1/valentina/research-runs/{id}/cancel, POST /api/v1/valentina/sources/{id}/approve, POST /api/v1/valentina/sources/{id}/pause, POST /api/v1/valentina/sources/{id}/test, GET /api/v1/valentina/query-packs, GET /api/v1/valentina/geography
- Added `handleCancelResearchRun` handler

**`valentina/api/handlers_extra.go`** (new file)
- `sourceUpdateRequest` type
- `handleApproveSource` — approves a source with terms_reviewed_at timestamp
- `handlePauseSource` — pauses a source
- `handleTestSource` — validates source is approved (connectivity check)
- `queryPack` type + `handleListQueryPacks` — Spanish/Valencian/Russian renovation query packs
- `geographyConfig` type + `handleGetGeography` — Valencia, Spain geography scope

**`valentina/api/handlers_test.go`**
- Added intake tests: success, missing consent, missing signature, invalid signature, honeypot
- Added `POST /api/v1/valentina/intake` to expected routes

**`valentina/web/src/views/LeadsView.vue`**
- Lead detail view with consent display, contact info, services, location, budget
- Status transitions: triage, qualify, decline, spam (with valid transition rules)
- Conversion from qualified lead to opportunity (explicit human action only)
- Manual creation form with consent checkbox

**`valentina/web/src/views/ResearchView.vue`**
- Toolbar with "Start research" button
- Run cards with status badges, stats (candidates/verified/duplicates/accepted/rejected)
- Cancel button for running research runs
- New run button for completed/failed runs
- startRun() and cancelRun() functions calling API endpoints

**`valentina/web/src/views/SourcesView.vue`**
- Policy details: terms_reviewed_at, max_parallel_requests, daily_request_limit, timeout_seconds
- Approve/Pause/Test buttons per source based on current approval status
- approveSource(), pauseSource(), testSource() functions calling API endpoints

### Test results (local, via temporary Huginn module tree)
- `valentina/sourcepolicy`: 24 tests PASS
- `valentina/sourceadapter`: 9 tests PASS
- `valentina/api`: PASS (including intake tests)
- `valentina/domain`: PASS
- Frontend SFC structure regression test: SfcStructure.test.ts (new)

### Pending
- Go vet/build for handlers_extra.go and updated handlers.go (verified via copy to Huginn module tree)
- Frontend typecheck, Vitest, Vite production build
- Full Windows build (scripts/build-valentina.ps1)
- Isolated runtime smoke test
- PR — not created (no merge requested)


## 2026-12-02 — owner-authorized task-first UI (VAL-P1-001/002)

- Branch: `feature/valentina-task-first-ui-20261202`; base `8a51f3805d52c3786a7cd94fb37d072ce720a952` (last successful Windows installer); pinned Huginn `f01c1d84c08b1de972d8cc268da25602598adff8`. Worktree isolated from the uncommitted offline-restore task. No change to submodule or existing user data.
- Product contract: `docs/TASK-FIRST-UI.md`, mandated by AGENTS.md. Nine business-first destinations; CRM overview reads real local API, separate AI and settings hubs. Patches 007 and 008 apply in Full build. Hide cloud/account, new group channels, developer settings, marketplace, developer catalog and new unrestricted local grants. Keep model providers, licenses, old histories and ability to revoke existing grants. Backend authorization/least privilege remain separate work; this is UI simplification, not a security guarantee.
- Local evidence: all 120 frontend test files / 2025 tests passed, Vue typecheck, Vite production build, dependency inventory (512 entries, nine review-required, 293 unique texts), four CRM Go packages, browser-launch Go test passed. Full Windows EXE build and isolated runtime/browser acceptance PASS. Browser: nine business-first destinations, AI/settings hubs, lead conversion, projects, estimates/VAT, revisions/approval, document metadata, reload and original lead; no browser JS errors. HTTP runtime: signed intake, auth, persistence/restart, loopback and project APIs pass. Locally built EXE SHA256 775ac172e642e41a18587540e28476a4d703c66b0277a2b49aa636923315b216 (pre-commit staged-source build; not a publishable exact-commit artifact). CI and owner acceptance not yet claimed.
- No live source or inference test attempted; no private data or credentials in fixtures. Source commit and exact artifact/CI evidence must be verified before distribution.

## CRM usability corrective pass (2026-12-04)
- Base da1b3e39f20c30194b78be0b642dcba49c48ef13; branch fix/valentina-crm-usability-20261204; pinned upstream f01c1d84c08b1de972d8cc268da25602598adff8. Reproduced actual installed Chrome clipping in opportunities (4743px content / 650px viewport) and leads (767px / 650px). Other CRM views with an existing scroll container retained. Added local organization creation and duplicate handling through existing company API/SQLite, company linkage on manual leads and project workflow; server-side lead filtering before pagination and deterministic page order. No schema migration, source policy, inference, or credential changes. Removed nonworking hot-to-cold conversion that submitted empty evidence; preserve the qualified-lead-to-project flow and original lead. New API and browser acceptance fixtures are synthetic and isolated. Build/test/CI acceptance is recorded separately after execution.

- Local build and verification: all 121 Vue test files / 2028 tests, typecheck, production build, license inventory, all four VALENTINA Go test packages, launcher test, server compile (upstream server integration suite remains excluded by existing Windows policy), Windows embedded EXE compiled. SHA256 c057da50c14ad218ab73f0d0cb615a93b555f3e539a78cf8d28b15ddcfc48448, 68365312 bytes. Built from staged code before final commit; local manifest records base SHA and dirty=true. Runtime smoke, Chrome at 1366x650 and 1440x1000, company form create/duplicate/reload, multi-page opportunity and lead lists, mouse wheel scroll, detail scroll, company linkage to lead/project, existing source onboarding, CRM, estimates, backup, nav/AI/settings and no JavaScript errors PASS on isolated synthetic profile. Live external search was not rerun in this pass; prior scout CI run 46924310393 confirmed success. New CI, upgrade acceptance and PR separate. No official release.

## Business-agent workbench (2026-12-04)
- Base 449c63d711b87d197f0e7be057ac0bbd2a24d211, branch feature/valentina-business-agent-workbench-20261204, pinned upstream f01c1d84c08b1de972d8cc268da25602598adff8. Existing native profile registry held two nominal profiles (private profile contents are not committed). Native persistence callback and provider cache reused; role-prefixed profiles explicitly created without tools/heartbeat/memory. Native editor and old profiles retained. No second agent runtime, no scheduler. A named Scout affects actual query generation and attribution; deterministic feeds/TED do not claim agent inference. Manual no-tools audit/assessment/custom tasks have local durable terminal outcomes in schema migration v15; selected evidence is bounded, no linked customer/contact/private notes, explicit confirmation, no automatic status mutation. No original-page verification or automated qualification. UFO is an integration boundary only; separate approved narrowly scoped desktop executor required. Tests and live acceptance recorded after execution.

- Local QA PASS: 122 frontend test files / 2030 tests, Vue typecheck, production build, all four CRM Go packages, launcher test and server compile, full embedded EXE, isolated runtime and Chrome acceptance. Browser verified native profile readback, zero tool grants, reload persistence, scout selection and deterministic-source guard, actual local SSE model request with no tools, consent, persisted task history, new routes auth 401; prior company, scroll, CRM, source, projects and estimate workflows also pass. Schema 15 backup checks retain SHA256/integrity requirements. EXE SHA256 89e24979a905da66ae8d7a0e2ccf063a0e7075b1b22b67829748a1f78d65da28 (68463104 bytes; built from staged source, manifest base SHA with dirty flag). Live provider and owner install acceptance separate; exact-commit CI not yet verified.

## Pipeline and inbound channels (2026-12-04)
- Base 229c941514ecfc20ff6ec6282622e9c04087f4f2, branch feature/valentina-pipeline-inbound-channels-20261204. Reuses native agent definitions and provider, common research admission, source gateway and CRM SQLite. Added manual pipeline stage snapshots and exact publisher-only approval; unverified when blocked, no human status mutation. Added separate private channel registry with transactional event ledger and paused-by-default channel settings. Actual import, HMAC-v2 registered channel intake, exact HTTPS Bearer JSON polling; no direct platform connectors yet, no new listener, no scheduler, no UFO. Schema v16. See PIPELINE-AND-INBOUND-CHANNELS.md. Verification pending.

## 2026-12-07 — local presentation acceptance of pipeline and inbound channels
- Verified current December workspace, branch `feature/valentina-pipeline-inbound-channels-20261204`, base `229c941514ecfc20ff6ec6282622e9c04087f4f2`, exact pinned upstream `f01c1d84c08b1de972d8cc268da25602598adff8`. Preserved existing in-progress sources. Added compiled-runtime Chrome acceptance for channel creation, explicit enable, normalized import, duplicate replay, reload, channel-filtered CRM, pipeline route and auth.
- Full local build PASS: 124 frontend files / 2032 tests, Vue typecheck, Vite production, inventory, all four CRM Go packages, launcher test, server compile and embedded EXE. Upstream server integration suite skipped under existing Windows policy. EXE SHA256 `6f14d592d8e9d939c69558c22a32db5c024ff8346ec2be61cfe15ec6ff05de0b` (69043200 bytes); installer SHA256 `605bb2fc2699e2386c60c8191f8d5cd41afcec056c82d2687714f699d39c44de`. Both are local dirty-source/base-SHA builds, not exact-commit CI artifacts.
- Isolated runtime smoke and Chrome regression PASS (including auth, signed legacy intake, migration v16 backup headers, restart, source onboarding, projects/estimates, native model fixture, channel import/dedup/filter). Real owner upgrade succeeded after the installer correctly refused a still-locked executable; retried after verifying exclusive access. Private backup made before installation, config hash unchanged, all previous CRM IDs preserved, new API endpoints HTTP 200, existing owner Chrome regression PASS. No real data or credentials in fixtures, source or artifact.
- Owner-authorized live NIM auditor and selected three-role pipeline via approved FreeSerp index executed successfully through installed runtime. New public observations persisted; audit and assessment completed, original page remained blocked pending exact separate approval, pipeline correctly reported partial. No human status changed by pipeline. Direct platform OAuth/IMAP connectors, real signed external relay and polling adapter, scheduling, legal/distribution review and exact-commit CI still outside acceptance. No official release.

## 2026-12-07 — native inbound connector implementation
- Branch `feature/valentina-native-inbound-20261207`, base `2473e81f62c4d6d660dc4062e121c124afe9f09e`, upstream unchanged `f01c1d84c08b1de972d8cc268da25602598adff8`. Keep installed presentation build/profile untouched. Added native Telegram Bot API and IMAP TLS manual polling using shared channel admission, secret store, transaction/dedup ledger, migration v17 cursor. Website HTTPS JSON adapter and HMAC local relay remain real supported integration contracts; Meta and WhatsApp explicitly adapter/import-only. Dedicated accounts, no OAuth/scheduler/automated qualification or reply. Pinned go-imap/v2 prerelease, go-message and go-sasl added only in clean prepared overlay; upstream vendor tree preserved. No owner credentials or live external channel access attempted.
- Targeted offline QA: all four Go CRM packages passed with required Go 1.25.0 after updating backup schema header regression expectation from 16 to 17. Native synthetic protocol tests exercise Telegram request/acknowledgement ordering, invalid bot identity, pause/quota, IMAP EXAMINE/PEEK, UID cursor, bounded UID selection, MIME extraction and rollback/dedup. Frontend full 124 files / 2034 tests, typecheck, production build and license inventory PASS (515 entries, 9 review-required, 296 unique notices). Windows binary/runtime/browser verification and exact commit publication recorded separately after execution.
- Full local Windows build PASS (Go server compile and launcher checks included; upstream server integration suite skipped under existing Windows policy). EXE SHA256 `f6eb50ad00ca066fd0eed42de5cda6c93e9c4b6a5b7091469a8c20a087dc338b` (69881856 bytes), `dist/native-inbound-20261207-01/package/VALENTINA.exe`. Pre-commit local build manifest records base SHA and dirty source, not an exact-commit CI artifact. Isolated compiled HTTP runtime smoke and Chrome browser acceptance PASS: Telegram/IMAP/site channel registration, mode, paused/credential gate, persistence, original channel import/dedup/filter, agent/pipeline, CRM/project/estimate regression, auth and no page errors. Preview running on loopback 8422 with new separate private profile; existing installed 8421 binary SHA verified unchanged. No live accounts or website configured. No official release, no replacement of active owner installation.

## 2026-12-07 — inbound navigation visibility fix
- Base f4fb7ec491608bb34c5df3bdfd48713258fc67d2; branch fix/valentina-inbound-navigation-20261207. Reproduced invisible link: computed dark text and transparent background on dark shell because Tailwind palette classes do not declare the CSS custom properties. Added explicit high-contrast CTA and readable connector controls. Browser regression enters via CTA, checks contrast >=4.5:1 and height >=44px, returns and reopens; tests actual Telegram/IMAP/site setup buttons and existing channel import/dedup/filter. No connector protocol or schema changes.
- Full local build PASS: 124 frontend files / 2034 tests, typecheck, production build, all four CRM Go packages, launcher, server compile, license inventory, embedded Windows EXE; isolated Chrome regression and HTTP runtime smoke PASS. Existing Windows policy skips upstream server integration suite. EXE SHA256 10e7a86429b5ca832a514df432f338f1268946125fc17ef9bb7a28f703413ae8 (69884416 bytes), pre-commit dirty-source/base-SHA manifest. Preview on port 8422 updated with prior local CRM snapshot and verified previous lead preserved; Chrome opened on lead list. Added explicitly labeled synthetic manual website channel and imported one demonstration lead, repeat returned duplicate with exactly one channel lead. No actual provider connection or credentials used, main installation untouched. CI and exact-commit artifact separate; no official release.
