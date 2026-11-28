# VALENTINA Stage 7A — Browser Launch Acceptance (CI recovery)

## CI #138 / #137 failure and probable cause

**Failure:** `Browser launch acceptance: Shortcut did not open a ready local browser tab`
from `scripts/test-browser-launch.ps1`, at SHA `731ed100a84658a467979aaeea179bac2e3d5e8e`.

**Probable cause (not conclusively proven by CI logs):** The previous test script mutated
`HKCU\Software\Classes\$ProgId\shell\open\command` to force Edge headless with Chrome
DevTools Protocol (CDP) remote debugging, then relied on `cmd /C start URL` (via
`traypkg.OpenURL` in patch 005) for OS default-browser dispatch. On GitHub-hosted
Windows, the Windows UserChoice hash validation can ignore that registry override, so
Edge headless with CDP never launched and the CDP polling (`/json/list`) found no
pages matching the localhost URL. The `start URL` command also depends on an
interactive user session, which is not guaranteed on a headless CI runner.

## Fix

Removed the registry shell/open/command mutation from `scripts/test-browser-launch.ps1`
(safety gate: no dangerous per-user association changes). Replaced with a
deterministic, non-faked acceptance gate that separates concerns:

| Phase | What is verified | How |
|-------|-----------------|-----|
| 1 | Installed shortcut contract | Shortcut target = `VALENTINA.exe`, args = `serve --open-browser` |
| 2 | Server readiness via shortcut | Launch shortcut twice; poll authenticated `GET /api/v1/valentina/licenses` with bearer token; verify `upstream_commit` matches pinned SHA |
| 3 | Same daemon / loopback / persistence | Same `serve.pid` across both launches; single loopback listener; CRM lead created on cycle 1 retained on cycle 2 |
| 4 | Real headless Edge UI smoke | Launch Edge headless directly to `http://127.0.0.1:<port>`; verify page loads via CDP `/json/list` |

## What is NOT verified (pending owner Windows 11 interactive test)

- OS default-browser dispatch via `cmd /C start URL` from the running server
- A visible browser window opening on the operator's desktop
- The end-to-end "Start Menu → browser opens" flow on an interactive Windows 11 session

These require a real interactive Windows 11 session and are explicitly deferred. The CI
test validates the component contract (shortcut launches server, server is ready,
browser can reach the server) but does not claim the OS-level default-browser launch
works.

## Safety gates preserved

- No mutation of `HKCU\Software\Classes\*` or `UserChoice` — no dangerous registry changes
- No tokens or private data logged in diagnostics
- Isolated profile under `RUNNER_TEMP`, never touches the runner's app profile
- Test only runs on disposable GitHub-hosted Windows (`GITHUB_ACTIONS=true`,
  `RUNNER_ENVIRONMENT=github-hosted`, `RUNNER_OS=Windows`)
- Only the test profile's own processes are stopped in cleanup

## Files changed

- `scripts/test-browser-launch.ps1` — rewritten acceptance script (no registry mutation,
  authenticated server readiness, headless Edge UI smoke, bounded diagnostics)
- `scripts/test-installer-contract.ps1` — now parses the browser-acceptance script; `INSTALLER_CONTRACT=PASS`
- `docs/STAGE7A-BROWSER-LAUNCH-ACCEPTANCE.md` — this document

## Files verified unchanged (no modification needed)

- `patches/upstream-ui/005-valentina-browser-launch.patch` — production code unchanged;
  applies cleanly to pristine pinned Huginn (`git apply --check` exit 0)
- `installer/valentina.nsi` — shortcut already uses `serve --open-browser`
- `scripts/test-installer.ps1` — unchanged interface (`-ShortcutPath` parameter)

## Go tests (from previous verification, no Go code changed)

| Test | Result |
|------|--------|
| `go test ./internal/valentina/domain/` | PASS — includes `TestSnapshotConcurrentWAL`, `TestSnapshotFailures`, `TestSnapshotCorruptSourceAndCleanup` |
| `go test -run 'TestReadinessRoutes' ./internal/valentina/api/` | PASS |
| `TestValentinaBrowserLaunch` (launcher_test.go) | NOT RUN locally — requires Go 1.25 toolchain (GOTOOLCHAIN=go1.25.0); local Go 1.27.3 incompatible with `cockroachdb/swiss` shim. Runs in CI. |

## Vue tests (NOT RUN locally)

| Test | Reason |
|------|--------|
| `AboutView.test.ts`, `navLayout.test.ts` | No `package.json`/`node_modules` under `valentina/web/`; `npm ci` blocked per project rules (EACCES inside agents). Runs in CI. |

## Local verification performed

- `pwsh -NoProfile -File scripts/test-installer-contract.ps1` → `INSTALLER_CONTRACT=PASS`
- PowerShell parser syntax of `scripts/test-browser-launch.ps1` → OK
- `git apply --check` of patch 005 against pristine Huginn archive → exit 0
- `git diff --check` → exit 0 (no whitespace/conflict markers)
- No secrets, credentials, or personal data in changed files
- `upstream/huginn` submodule pin unchanged at `f01c1d84c08b1de972d8cc268da25602598adff8`