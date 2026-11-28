# VALENTINA dependency license inventory

Status: automated build evidence, not legal clearance. Stage 7B is additive to the accepted Stage 7A CI #139 (c77260a5fa21a944a5495aaa4a284914cce4d6db). The pinned upstream BSL license is unchanged and remains byte-identical.

## Design

- The existing Windows build invokes scripts/license-inventory.mjs after the pinned archive, overlays, npm installation and Vite production build. It uses only Node standard libraries, the existing Go toolchain and prepared dependency files. No extra dependency, live service or external license lookup.
- Go enumeration uses go list -mod=vendor -deps -tags embed_frontend; record target/version, toolchain notices and imported module notices from the exact vendor tree. After compilation, go version -m must match every linked module/version against the generated index. All legacy tracked vendor notices are preserved separately, including those from unlinked modules.
- npm uses package-lock.json v3 and actual installed package metadata; version mismatches or unsafe paths fail. Development/build candidates are separate from production candidates; absent optional platform packages are identified, not represented as distributed. This conservative index is not precise Vite bundle attribution.
- Collect only recognized UTF-8 notice filenames, not arbitrary package contents or symlinks. Deduplicate original notice bytes by SHA256 and record relative paths. Unknown or absent notices remain review items; do not infer SPDX for Go from text alone.
- The same generated THIRD-PARTY-NOTICES.txt is packaged alongside VALENTINA.exe, embedded in the Full binary, returned by the bearer-protected /api/v1/valentina/licenses/third-party route and shown on request in About/Licenses. The existing small /licenses response and browser readiness probe are unchanged.
- The build manifest records notice digest, counts, linked-module and legacy-vendor coverage. Setup verifies and copies the exact file; installed acceptance verifies its hash. The existing explicit NSIS file list and data-preservation contract are unchanged. Generated reports, EXEs and test profiles are not committed.

## Independent Windows local evidence, 2026-11-28

- 512 index entries: 106 linked Go modules, one toolchain entry, 405 npm lock entries. 50 npm optional entries not installed; no missing required npm package. 293 distinct notice texts, all 126 previous vendor notice files preserved. Nine missing-text review items remain.
- Report 893,482 bytes; SHA256 FF5B2660F64A57811A526F3DCA9CA56BC06B9355E8C9B3417FC221864A35E6F6; generated twice with identical bytes. No known secret patterns or local profile paths in report.
- Fresh pinned archive and five patches, 56 first-party input files checked, Go 1.25.0 package tests/vet/launcher/server compile, 46 targeted Vitest tests, Vue typecheck, Vite, Windows EXE, authenticated synthetic runtime including inventory digest/401/package hash and headless browser E2E PASS. After supplemental vendor coverage fix, regenerated, rebuilt and repeated API/runtime/browser checks.
- Final local embedded EXE 68,253,696 bytes; SHA256 43E679631820AA3B048FF847BC1395428F0BE6B872A5946EC78D95BFF3426B4D. Local fixture NSIS compilation with verified 3.11 archive and negative notice tampering test PASS; fixture is not a distributable installer.
- Exact-commit GitHub Actions Full build and hosted install/upgrade/uninstall remain pending at publication. Interactive Windows 11 default-browser launch is still owner-only acceptance.

## Outstanding review

This inventory is not a claim that every license obligation, third-party bundled asset, font, embedded resource, or redistribution condition has been cleared. The following nine installed dependency entries lacked a separate recognized notice file in the local prepared inputs; do not substitute a guessed license text.
- github.com/mattn/go-localereader@v0.0.1
- @esbuild/win32-x64@0.27.3
- @rollup/rollup-win32-x64-gnu@4.59.0
- @rollup/rollup-win32-x64-msvc@4.59.0
- dlv@1.1.3
- eastasianwidth@0.2.0
- saxes@6.0.0
- stackback@0.0.2
- @vue/devtools-api@6.6.4

Review official exact-version source notices and applicable asset/distribution obligations before any legal completion claim. No new distribution rights are asserted.
