[CmdletBinding()]
param(
    [Parameter(Mandatory=$true)]
    [ValidateSet("Foundation","Full")]
    [string]$Profile,
    [string]$OutputDirectory = ""
)
$ErrorActionPreference = "Stop"
# Huginn pins Go 1.25; its vendored cockroachdb/swiss runtime shim excludes Go 1.27+.
$env:GOTOOLCHAIN = "go1.25.0"

trap {
    Write-Host "UNHANDLED ERROR: $_" -ForegroundColor Red
    if ($env:GITHUB_STEP_SUMMARY) {
        Add-Content -Path $env:GITHUB_STEP_SUMMARY -Value ""
        Add-Content -Path $env:GITHUB_STEP_SUMMARY -Value "### Build Error"
        Add-Content -Path $env:GITHUB_STEP_SUMMARY -Value ""
        Add-Content -Path $env:GITHUB_STEP_SUMMARY -Value "Error: $_"
        Add-Content -Path $env:GITHUB_STEP_SUMMARY -Value ""
        Add-Content -Path $env:GITHUB_STEP_SUMMARY -Value "Profile: $Profile"
        Add-Content -Path $env:GITHUB_STEP_SUMMARY -Value "Commit: $sourceCommitSha"
    }
    exit 1
}

$validationResults = @{}
function Throw-BuildError([string]$message) {
    Write-Host "BUILD ERROR: $message" -ForegroundColor Red
    Throw $message
}
$Repo = Split-Path $PSScriptRoot -Parent
$Upstream = Join-Path $Repo "upstream\huginn"
$Patch1 = Join-Path $Repo "patches\upstream-ui\001-valentina-ui-foundation.patch"
$Patch2 = Join-Path $Repo "patches\upstream-ui\002-valentina-crm-integration.patch"
$Patch3 = Join-Path $Repo "patches\upstream-ui\003-stable-number-formatting.patch"
$Patch4 = Join-Path $Repo "patches\upstream-ui\004-valentina-route-registration.patch"
$Patch5 = Join-Path $Repo "patches\upstream-ui\005-valentina-browser-launch.patch"
$Patch7 = Join-Path $Repo "patches\upstream-ui\007-valentina-task-first-ui.patch"
$Patch8 = Join-Path $Repo "patches\upstream-ui\008-valentina-business-tools.patch"
$ExpectedUpstreamSha = "f01c1d84c08b1de972d8cc268da25602598adff8"
if ([string]::IsNullOrWhiteSpace($OutputDirectory)) { $OutputDirectory = Join-Path $Repo "dist" }
elseif (-not [IO.Path]::IsPathRooted($OutputDirectory)) { $OutputDirectory = Join-Path $Repo $OutputDirectory }
if (Test-Path $OutputDirectory) { Remove-Item -LiteralPath $OutputDirectory -Recurse -Force }
$packageDir = Join-Path $OutputDirectory "package"
New-Item -ItemType Directory -Path $packageDir -Force | Out-Null
foreach ($tool in @("git","npm","go","certutil","tar")) { if (-not (Get-Command $tool -ErrorAction SilentlyContinue)) { Throw-BuildError "Build step failed" } }
if (-not (Test-Path $Upstream)) { Throw-BuildError "Build step failed" }
$actualUpstream = (& git -C $Upstream rev-parse HEAD).Trim()
if ($LASTEXITCODE -ne 0 -or $actualUpstream -ne $ExpectedUpstreamSha) { Throw-BuildError "Build step failed" }
Write-Host "Upstream SHA verified: $actualUpstream" -ForegroundColor Green
$sourceCommitSha = (& git -C $Repo rev-parse HEAD).Trim()
$sourceParentSha = (& git -C $Repo rev-parse HEAD^).Trim()
$sourceBranch = $env:GITHUB_REF_NAME
if ([string]::IsNullOrWhiteSpace($sourceBranch)) { $sourceBranch = (& git -C $Repo rev-parse --abbrev-ref HEAD).Trim() }
$dirtyFlag = $false
$porcelain = & git -C $Repo status --porcelain --untracked-files=all
if ($porcelain) { $dirtyFlag = $true }
$buildTimestamp = [DateTime]::UtcNow.ToString("o")
$goVersion = (& go version).Trim()
$nodeVersion = (& node --version).Trim()
$npmVersion = (& npm --version).Trim()
$patches = @($Patch1)
if ($Profile -eq "Full") {
    if (-not (Test-Path $Patch2)) { Throw-BuildError "Build step failed" }
    if (-not (Test-Path $Patch3)) { Throw-BuildError "Build step failed" }
    if (-not (Test-Path $Patch4)) { Throw-BuildError "Build step failed" }
    $patches = @($Patch1, $Patch2, $Patch3, $Patch4, $Patch5, $Patch7, $Patch8)
}
$tmp = Join-Path ([IO.Path]::GetTempPath()) ("valentina-build-" + [guid]::NewGuid().ToString("N"))
$copy = Join-Path $tmp "source"
New-Item -ItemType Directory -Path $copy -Force | Out-Null
# Copy current edits to tracked first-party files, never untracked local mirrors.
function Copy-TrackedTree([string]$relativeRoot, [string]$destination) {
    $files = @(& git -C $Repo -c core.quotepath=false ls-files -- $relativeRoot)
    if ($LASTEXITCODE -ne 0 -or $files.Count -eq 0) { Throw-BuildError "No tracked sources under $relativeRoot" }
    foreach ($file in $files) {
        $relative = $file.Substring($relativeRoot.Length).TrimStart('/')
        $target = Join-Path $destination $relative
        New-Item -ItemType Directory -Path (Split-Path $target) -Force | Out-Null
        Copy-Item -LiteralPath (Join-Path $Repo $file) -Destination $target -Force
    }
}
try {
    Write-Host "DEBUG: Step 1 - Copying upstream" -ForegroundColor Cyan; Write-Host "Copying upstream to $copy" -ForegroundColor Cyan
    # Export the exact commit, not the submodule working directory: dirty and
    # untracked upstream files must never make an incomplete root overlay pass.
    $upstreamArchive = Join-Path $tmp "upstream.tar"
    & git -C $Upstream archive --format=tar --output=$upstreamArchive $ExpectedUpstreamSha
    if ($LASTEXITCODE -ne 0) { Throw-BuildError "Pinned upstream export failed" }
    & tar -xf $upstreamArchive -C $copy
    if ($LASTEXITCODE -ne 0) { Throw-BuildError "Pinned upstream extraction failed" }
    & git -C $copy init --quiet
    if ($LASTEXITCODE -ne 0) { Throw-BuildError "Build step failed" }
    & git -C $copy config core.autocrlf false
    & git -C $copy config core.eol lf
    foreach ($patch in $patches) {
        Write-Host "DEBUG: Step 3 - Applying patch: $patch" -ForegroundColor Cyan; Write-Host "Applying patch: $patch" -ForegroundColor Cyan
        # The pinned upstream tree contains mixed CRLF/LF files. The tracked patches
        # are authored with normalized LF context, so tolerate whitespace-only EOL
        # differences while still requiring every patch hunk to match.
        & git -C $copy apply --check --ignore-space-change $patch
        if ($LASTEXITCODE -ne 0) { Throw-BuildError "Build step failed" }
        & git -C $copy apply --ignore-space-change $patch
        if ($LASTEXITCODE -ne 0) { Throw-BuildError "Build step failed" }
    }
    $validationResults.patch_application = @{ status = "passed"; command = "git apply --check <patches>"; result = "applied successfully" }
    $validationResults.upstream_pin_verification = @{ status = "passed"; command = "git -C upstream/huginn rev-parse HEAD"; result = "matched pinned SHA" }
    if ($Profile -eq "Full") {
        Write-Host "DEBUG: Step 5 - Copying CRM sources" -ForegroundColor Cyan; Write-Host "Copying CRM Go source and Vue views for Full profile" -ForegroundColor Cyan
        Copy-Item -LiteralPath (Join-Path $Repo "valentina/launcher/launcher_test.go") -Destination (Join-Path $copy "valentina_launcher_test.go")
        $destValentina = Join-Path $copy "internal\valentina"
        New-Item -ItemType Directory -Path $destValentina -Force | Out-Null
        $destDomain = Join-Path $destValentina "domain"
        New-Item -ItemType Directory -Path $destDomain -Force | Out-Null
        Copy-TrackedTree "valentina/domain" $destDomain
        $licenseAsset = Join-Path $Repo "valentina/api/LICENSE.huginn.txt"
        if ((Get-FileHash -LiteralPath $licenseAsset).Hash -ne (Get-FileHash -LiteralPath (Join-Path $copy "LICENSE")).Hash) { Throw-BuildError "Embedded pinned license differs" }
        $validationResults.embedded_license = @{ status = "passed"; command = "SHA256 exact pinned LICENSE"; result = "byte-identical" }
        $destApi = Join-Path $destValentina "api"
        New-Item -ItemType Directory -Path $destApi -Force | Out-Null
        Copy-TrackedTree "valentina/api" $destApi

        foreach ($packageName in @("sourcepolicy", "sourceadapter")) {
            $sourcePackage = Join-Path $Repo ("valentina\" + $packageName)
            if (Test-Path -LiteralPath $sourcePackage -PathType Container) {
                $destPackage = Join-Path $destValentina $packageName
                New-Item -ItemType Directory -Path $destPackage -Force | Out-Null
                Copy-TrackedTree ("valentina/" + $packageName) $destPackage
            }
        }
        $destViews = Join-Path $copy "web\src\views"
        New-Item -ItemType Directory -Path $destViews -Force | Out-Null
        Copy-TrackedTree "valentina/web/src/views" $destViews
        & (Join-Path $Repo "scripts/add-inbound-dependencies.ps1") -Source $copy -DependencyLock (Join-Path $Repo "valentina/deps/inbound") -Scratch (Join-Path $tmp "inbound-deps")
        Write-Host "CRM sources and locked inbound dependencies copied successfully." -ForegroundColor Green
        $destShims = Join-Path $copy "web\src\shims-vue.d.ts"
        $sourceShims = Join-Path $Repo "valentina\web\src\shims-vue.d.ts"
        New-Item -ItemType Directory -Path (Split-Path $destShims) -Force | Out-Null
        if (-not (Test-Path -LiteralPath $sourceShims -PathType Leaf)) {
            Throw-BuildError "CRM Vue shim file is missing: $sourceShims"
        }
        Copy-Item -LiteralPath $sourceShims -Destination $destShims -Force
        if (-not (Test-Path -LiteralPath $destShims -PathType Leaf)) {
            Throw-BuildError "CRM Vue shim copy failed: $destShims"
        }

        # Copy VALENTINA router (complete version with Overview + CRM + Huginn routes)
        $destRouter = Join-Path $copy "web\\src\\router\\index.ts"
        $sourceRouter = Join-Path $Repo "valentina\\web\\src\\router\\index.ts"
        if (-not (Test-Path -LiteralPath $sourceRouter -PathType Leaf)) {
            Throw-BuildError "CRM router file is missing: $sourceRouter"
        }
        Copy-Item -LiteralPath $sourceRouter -Destination $destRouter -Force
        if (-not (Test-Path -LiteralPath $destRouter -PathType Leaf)) {
            Throw-BuildError "CRM router copy failed: $destRouter"
        }

        # Copy VALENTINA navLayout (complete version with CRM navigation groups)
        $destNavLayout = Join-Path $copy "web\\src\\utils\\navLayout.ts"
        $sourceNavLayout = Join-Path $Repo "valentina\\web\\src\\utils\\navLayout.ts"
        New-Item -ItemType Directory -Path (Split-Path $destNavLayout) -Force | Out-Null
        if (-not (Test-Path -LiteralPath $sourceNavLayout -PathType Leaf)) {
            Throw-BuildError "CRM navLayout file is missing: $sourceNavLayout"
        }
        Copy-Item -LiteralPath $sourceNavLayout -Destination $destNavLayout -Force
        if (-not (Test-Path -LiteralPath $destNavLayout -PathType Leaf)) {
            Throw-BuildError "CRM navLayout copy failed: $destNavLayout"
        }

        # Copy VALENTINA navLayout test (updated expectations with CRM sections)
        $destNavLayoutTest = Join-Path $copy "web\\src\\utils\\__tests__\\navLayout.test.ts"
        $sourceNavLayoutTest = Join-Path $Repo "valentina\\web\\src\\utils\\__tests__\\navLayout.test.ts"
        if (-not (Test-Path -LiteralPath $sourceNavLayoutTest -PathType Leaf)) {
            Throw-BuildError "CRM navLayout test file is missing: $sourceNavLayoutTest"
        }
        Copy-Item -LiteralPath $sourceNavLayoutTest -Destination $destNavLayoutTest -Force
        if (-not (Test-Path -LiteralPath $destNavLayoutTest -PathType Leaf)) {
            Throw-BuildError "CRM navLayout test copy failed: $destNavLayoutTest"
        }
    }
    $webDir = Join-Path $copy "web"
    Write-Host "DEBUG: Step 6 - npm ci" -ForegroundColor Cyan; Write-Host "Installing frontend dependencies..." -ForegroundColor Cyan
    Push-Location $webDir
    & npm ci --no-audit --no-fund 2>&1
    $npmCiExitCode = $LASTEXITCODE
    Pop-Location
    if ($npmCiExitCode -ne 0) { Throw-BuildError "Build step failed" }
    $validationResults.npm_ci = @{ status = "passed"; command = "npm ci --no-audit --no-fund"; result = "exit code 0" }
    Push-Location $webDir
    if (Test-Path "package.json") {
        $pkg = Get-Content "package.json" -Raw | ConvertFrom-Json
        if ($pkg.scripts -and $pkg.scripts.PSObject.Properties.Name -contains "test") {
            Write-Host "DEBUG: Step 7 - npm test" -ForegroundColor Cyan; Write-Host "Running frontend tests..." -ForegroundColor Cyan
            & npm test 2>&1
            $frontendTestExitCode = $LASTEXITCODE
            Pop-Location
            if ($frontendTestExitCode -ne 0) { Throw-BuildError "Build step failed" }
            Write-Host "Frontend tests passed." -ForegroundColor Green
            $validationResults.frontend_tests = @{ status = "passed"; command = "npm test"; result = "exit code 0" }
        } else {
            Pop-Location
        }
    } else {
        Pop-Location
    }
    Push-Location $webDir
    Write-Host "DEBUG: Step 8 - vue-tsc" -ForegroundColor Cyan; Write-Host "Running Vue typecheck..." -ForegroundColor Cyan
    & npx vue-tsc -b 2>&1
    $vueTypecheckExitCode = $LASTEXITCODE
    Pop-Location
    if ($vueTypecheckExitCode -ne 0) { Throw-BuildError "Build step failed" }
    Write-Host "Vue typecheck passed." -ForegroundColor Green
    $validationResults.vue_typecheck = @{ status = "passed"; command = "vue-tsc -b"; result = "exit code 0" }
    Push-Location $webDir
    Write-Host "DEBUG: Step 9 - npm run build" -ForegroundColor Cyan; Write-Host "Running frontend production build..." -ForegroundColor Cyan
    & npm run build 2>&1
    $frontendBuildExitCode = $LASTEXITCODE
    Pop-Location
    if ($frontendBuildExitCode -ne 0) { Throw-BuildError "Build step failed" }
    Write-Host "Frontend production build passed." -ForegroundColor Green
    $validationResults.frontend_production_build = @{ status = "passed"; command = "npm run build"; result = "exit code 0" }
    $licensesDir = Join-Path $packageDir "LICENSES"
    New-Item -ItemType Directory -Path $licensesDir -Force | Out-Null
    $noticePath = Join-Path $licensesDir "THIRD-PARTY-NOTICES.txt"
    & node --test (Join-Path $Repo "scripts/test-license-inventory.mjs")
    if ($LASTEXITCODE -ne 0) { Throw-BuildError "License inventory tests failed" }
    & node (Join-Path $Repo "scripts/license-inventory.mjs") --output $noticePath $copy
    if ($LASTEXITCODE -ne 0 -or -not (Test-Path -LiteralPath $noticePath -PathType Leaf)) { Throw-BuildError "License inventory generation failed" }
    $noticeText = [IO.File]::ReadAllText($noticePath)
    if ($noticeText -notmatch '(?m)^ENTRIES=(\d+) REVIEW_REQUIRED=(\d+) UNIQUE_NOTICE_TEXTS=(\d+)$') { Throw-BuildError "License inventory summary missing" }
    $inventory = @{ status = "review-required"; notice_sha256 = (Get-FileHash -LiteralPath $noticePath).Hash.ToLowerInvariant(); entries = [int]$Matches[1]; review_required = [int]$Matches[2]; unique_notice_texts = [int]$Matches[3]; coverage = "Go build imports and npm lockfile; legal and embedded asset review remains open" }
    if ($inventory.entries -lt 1 -or $inventory.unique_notice_texts -lt 1) { Throw-BuildError "Empty dependency inventory" }
    # Preserve the installer notice coverage of the exact pinned predecessor.
    $legacyNoticePaths = @(& git -C $Upstream -c core.quotepath=false ls-tree -r --name-only $ExpectedUpstreamSha -- vendor/ | Where-Object { (Split-Path $_ -Leaf) -match '^(LICENSE|NOTICE|COPYING)([.\-_].*)?$' })
    if ($LASTEXITCODE -ne 0 -or $legacyNoticePaths.Count -lt 1) { Throw-BuildError "Could not enumerate pinned vendor notices" }
    foreach ($path in $legacyNoticePaths) {
        $legacyHash = (Get-FileHash -LiteralPath (Join-Path $copy $path)).Hash.ToLowerInvariant()
        if (-not $noticeText.Contains("sha256:$legacyHash")) { Throw-BuildError "Previously shipped vendor notice missing from inventory" }
    }
    $inventory.legacy_vendor_notices = $legacyNoticePaths.Count
    if ($Profile -eq "Full") {
        $embeddedNotices = Join-Path $copy "internal/valentina/api/THIRD-PARTY-NOTICES.txt"
        Copy-Item -LiteralPath $noticePath -Destination $embeddedNotices -Force
        if ((Get-FileHash -LiteralPath $embeddedNotices).Hash -ne $inventory.notice_sha256) { Throw-BuildError "Embedded inventory hash mismatch" }
    }
    $validationResults.license_inventory = @{ status = "passed"; command = "node license-inventory.mjs"; result = "generated evidence; legal review remains open" }
    Write-Host "DEBUG: Step 4 - Patches applied" -ForegroundColor Green; Write-Host "All patches applied successfully." -ForegroundColor Green
    Push-Location $copy
    if ($Profile -eq "Full") {
        Write-Host "DEBUG: Step 10 - Go domain tests" -ForegroundColor Cyan; Write-Host "Running Go domain tests..." -ForegroundColor Cyan
        & go test ./internal/valentina/... 2>&1
        $goDomainTestExitCode = $LASTEXITCODE
        if ($goDomainTestExitCode -ne 0) { Throw-BuildError "Build step failed" }
        Write-Host "Go domain tests passed." -ForegroundColor Green
        $validationResults.go_domain_tests = @{ status = "passed"; command = "go test ./internal/valentina/..."; result = "exit code 0" }
        & go test -run '^TestValentinaBrowserLaunch$' . 2>&1
        if ($LASTEXITCODE -ne 0) { Throw-BuildError "Go test failed" }
        Write-Host "Running Go server compile check..." -ForegroundColor Cyan
        & go test -run '^$' ./internal/server 2>&1
        $goServerCompileExitCode = $LASTEXITCODE
        if ($goServerCompileExitCode -ne 0) { Throw-BuildError "Build step failed" }
        Write-Host "Go server compile check passed." -ForegroundColor Green
        $validationResults.server_compile_check = @{ status = "passed"; command = "go test -run '^$' ./internal/server"; result = "exit code 0" }
        $validationResults.server_integration_tests = @{ status = "skipped"; reason = "Upstream Huginn server tests are not Windows-clean (POSIX sh, AWS profile fixtures, Muninn configuration and environment-specific resources); CRM domain/API tests run fully." }
    } else {
        Write-Host "Skipping Go tests (Foundation profile)" -ForegroundColor Yellow
    }
    Write-Host "DEBUG: Step 11 - Go build" -ForegroundColor Cyan; Write-Host "Compiling Windows executable..." -ForegroundColor Cyan
    & go build -tags embed_frontend -o "$packageDir/VALENTINA.exe" 2>&1
    $exeBuildExitCode = $LASTEXITCODE
    Pop-Location
    if ($exeBuildExitCode -ne 0) { Throw-BuildError "Build step failed" }
    $validationResults.windows_executable_compilation = @{ status = "passed"; command = "go build -tags embed_frontend -o VALENTINA.exe"; result = "exit code 0" }
    $exePath = Join-Path $packageDir "VALENTINA.exe"
    if (-not (Test-Path $exePath)) { Throw-BuildError "Build step failed" }
    $linkedModules = @(& go version -m $exePath)
    if ($LASTEXITCODE -ne 0) { Throw-BuildError "Could not enumerate linked Go modules" }
    $linkedCount = 0
    foreach ($line in $linkedModules) {
        if ($line -match '^\s+dep\s+(\S+)\s+(\S+)') {
            if (-not $noticeText.Contains("$($Matches[1])@$($Matches[2]) | Go runtime ")) { Throw-BuildError "Linked module missing from license inventory" }
            $linkedCount++
        }
    }
    if ($linkedCount -lt 1) { Throw-BuildError "Empty linked module inventory" }
    $inventory.linked_go_modules = $linkedCount
    $exeSize = (Get-Item -LiteralPath $exePath).Length
    if ($exeSize -le 0) { Throw-BuildError "Build step failed" }
    Write-Host "EXE size: $exeSize bytes" -ForegroundColor Green
    $exeHash = & certutil -hashfile $exePath SHA256
    $exeHashLine = $exeHash | Select-Object -Skip 1 | Select-Object -First 1
    $exeSha256 = ($exeHashLine -split '\s+')[0].Trim()
    Write-Host "EXE SHA256: $exeSha256" -ForegroundColor Green
    $sha256SumsPath = Join-Path $packageDir "SHA256SUMS.txt"
    "$exeSha256  VALENTINA.exe" | Out-File -FilePath $sha256SumsPath -Encoding utf8
    $readmePath = Join-Path $packageDir "README.txt"
    @"
VALENTINA Windows x64 Build
=========================
Commit: $sourceCommitSha
Parent: $sourceParentSha
Branch: $sourceBranch
Profile: $Profile
Upstream Huginn SHA: $ExpectedUpstreamSha
Build timestamp (UTC): $buildTimestamp
Dirty working tree: $dirtyFlag

Files:
  VALENTINA.exe        - Main application executable
  SHA256SUMS.txt       - SHA256 checksum of VALENTINA.exe
  VALENTINA-BUILD-MANIFEST.json - Build manifest
  LICENSES/            - License and notice files

Verification:
  certutil -hashfile VALENTINA.exe SHA256
"@ | Out-File -FilePath $readmePath -Encoding utf8
    $licensesDir = Join-Path $packageDir "LICENSES"
    New-Item -ItemType Directory -Path $licensesDir -Force | Out-Null
    $upstreamLicense = Join-Path $copy "LICENSE"
    if (Test-Path $upstreamLicense) {
        Copy-Item -LiteralPath $upstreamLicense -Destination (Join-Path $licensesDir "LICENSE.huginn.txt") -Force
    }
    $manifest = @{
        schema_version = 1
        product_name = "VALENTINA"
        product_version = "1.0.0"
        source = @{
            repository = "https://github.com/MiguelDuval/VALENTINA.git"
            branch = $sourceBranch
            full_commit_sha = $sourceCommitSha
            parent_commit_sha = $sourceParentSha
            dirty_working_tree = $dirtyFlag
            build_timestamp_utc = $buildTimestamp
        }
        upstream = @{
            repository = "https://github.com/scrypster/huginn"
            exact_pinned_sha = $ExpectedUpstreamSha
            verified = $true
        }
        build_environment = @{
            operating_system = "Windows"
            architecture = "x64"
            go_version = $goVersion
            node_version = $nodeVersion
            npm_version = $npmVersion
            build_workflow_name = "VALENTINA Windows test build"
            github_actions_run_id = $env:GITHUB_RUN_ID
            github_actions_run_attempt = $env:GITHUB_RUN_ATTEMPT
            github_actions_run_url = "${env:GITHUB_SERVER_URL}/${env:GITHUB_REPOSITORY}/actions/runs/${env:GITHUB_RUN_ID}"
            github_repository = $env:GITHUB_REPOSITORY
        }
        license_inventory = $inventory
        validation = $validationResults
        binary = @{
            file_name = "VALENTINA.exe"
            file_size = $exeSize
            sha256 = $exeSha256
            platform = "Windows"
            architecture = "x64"
        }
        security = @{
            secrets_included = $false
            local_database_included = $false
            user_profile_included = $false
            source_scraping_enabled = $false
            credentials_embedded = $false
        }
        artifact = @{
            artifact_name = "VALENTINA-windows-x64-$sourceCommitSha"
            retention_period_days = 30
            github_actions_run_url = "${env:GITHUB_SERVER_URL}/${env:GITHUB_REPOSITORY}/actions/runs/${env:GITHUB_RUN_ID}"
        }
    }

    $manifest.validation.upstream_pin_verification = @{
        status = "passed"
        command = "git -C upstream/huginn rev-parse HEAD"
        result = "matched pinned SHA"
    }
    $manifest.validation.patch_application = @{
        status = "passed"
        command = "git apply --check <patches>"
        result = "applied successfully"
    }
    $manifestPath = Join-Path $packageDir "VALENTINA-BUILD-MANIFEST.json"
    $manifest | ConvertTo-Json -Depth 10 | Out-File -FilePath $manifestPath -Encoding utf8
    $zipPath = Join-Path $OutputDirectory ("VALENTINA-windows-x64-" + $sourceCommitSha + ".zip")
    if (Test-Path $zipPath) { Remove-Item -LiteralPath $zipPath -Force }
    Compress-Archive -Path "$packageDir*" -DestinationPath $zipPath -Force
    if ($LASTEXITCODE -ne 0) { Throw-BuildError "Build step failed" }
    Write-Host "Build completed successfully." -ForegroundColor Green
    Write-Host "Profile: $Profile" -ForegroundColor Green
    Write-Host "Artifact: $zipPath" -ForegroundColor Green
    Write-Host "EXE SHA256: $exeSha256" -ForegroundColor Green
} finally {
    if (Test-Path $tmp) { Remove-Item -LiteralPath $tmp -Recurse -Force -ErrorAction SilentlyContinue }
}
