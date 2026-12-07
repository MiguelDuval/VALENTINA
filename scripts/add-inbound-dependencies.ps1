[CmdletBinding()]
param([Parameter(Mandatory=$true)][string]$Source,
      [Parameter(Mandatory=$true)][string]$DependencyLock,
      [Parameter(Mandatory=$true)][string]$Scratch)
$ErrorActionPreference = 'Stop'
# Add only the independently locked IMAP dependencies to the clean overlay.
# Never regenerate or replace the pinned upstream vendor tree.
if (Test-Path (Join-Path $Source 'vendor/github.com/emersion')) { throw 'Unexpected upstream emersion packages; review the dependency overlay' }
New-Item -ItemType Directory -Path $Scratch -ErrorAction Stop | Out-Null
foreach ($file in @('go.mod','go.sum','imports.go')) {
    Copy-Item -LiteralPath (Join-Path $DependencyLock $file) -Destination (Join-Path $Scratch $file)
}
$env:GOWORK = 'off'
Push-Location $Scratch
try {
    & go mod vendor
    if ($LASTEXITCODE -ne 0) { throw 'Locked inbound dependency vendoring failed' }
} finally { Pop-Location }
$manifest = [IO.File]::ReadAllText((Join-Path $Scratch 'vendor/modules.txt'))
$modules = @('github.com/emersion/go-imap/v2@v2.0.0-beta.8',
             'github.com/emersion/go-message@v0.18.2',
             'github.com/emersion/go-sasl@v0.0.0-20241020182733-b788ff22d5a6')
$headers = @([regex]::Matches($manifest, '(?m)^# ([^ ]+) ([^\r\n]+)$') | ForEach-Object { $_.Groups[1].Value + '@' + $_.Groups[2].Value })
if (@(Compare-Object $modules $headers).Count -ne 0) { throw 'Unexpected dependency graph; review pinned overlay' }
$utf8 = New-Object Text.UTF8Encoding($false)
Push-Location $Source
try {
    foreach ($module in $modules) {
        & go mod edit "-require=$module"
        if ($LASTEXITCODE -ne 0) { throw 'Unable to add locked inbound dependency' }
    }
    $sumFile = Join-Path $Source 'go.sum'
    $existing = @([IO.File]::ReadAllLines($sumFile))
    $locked = @([IO.File]::ReadAllLines((Join-Path $Scratch 'go.sum')) | Where-Object { $_ -match '^github\.com/emersion/' })
    foreach ($line in $locked) {
        if ($existing -notcontains $line) { $existing += $line }
    }
    [IO.File]::WriteAllLines($sumFile, $existing, $utf8)
    Copy-Item -LiteralPath (Join-Path $Scratch 'vendor/github.com/emersion') -Destination (Join-Path $Source 'vendor/github.com/emersion') -Recurse
    $vendorManifest = Join-Path $Source 'vendor/modules.txt'
    [IO.File]::AppendAllText($vendorManifest, "`n" + $manifest, $utf8)
} finally { Pop-Location }
