#requires -Version 7.0
# Installed shortcut contract + server readiness + real headless Edge UI smoke.
# Disposable hosted CI only. Does NOT mutate OS default-browser associations.
#
# What this test verifies:
#   1. Installed Start Menu shortcut targets VALENTINA.exe with args 'serve --open-browser'
#   2. Invoking the shortcut starts the server on loopback and it becomes ready
#   3. Second shortcut invocation reaches the same daemon (same PID), not a replacement
#   4. The server binds loopback only, with a single listener
#   5. CRM data remains persisted across the second shortcut invocation
#   6. Real headless Edge can reach the local server and load a page (UI smoke)
#
# What this test does NOT verify (owner Windows 11 interactive, pending):
#   - OS default-browser dispatch via 'cmd /C start URL' from the running server
#   - A visible browser window opening on the operator's desktop
#
# The registry shell/open/command override used previously is intentionally NOT used:
# Windows UserChoice hash validation can ignore that override, making it non-deterministic
# on hosted runners. It is also a potentially dangerous per-user association change.
[CmdletBinding()]
param([Parameter(Mandatory=$true)][string]$ShortcutPath)
$ErrorActionPreference = 'Stop'
if ($env:GITHUB_ACTIONS -ne 'true' -or $env:RUNNER_ENVIRONMENT -ne 'github-hosted' -or $env:RUNNER_OS -ne 'Windows') { throw 'Browser launch acceptance requires disposable hosted Windows' }
function Require($ok,$message) { if (-not $ok) { throw "Browser launch acceptance: $message" } }
function Diagnose($message) { Write-Warning "BROWSER_LAUNCH_DIAGNOSTIC: $message" }

# Phase 1: Installed shortcut contract — validates the browser launch command.
$link = (New-Object -ComObject WScript.Shell).CreateShortcut((Resolve-Path $ShortcutPath).Path)
Require ($link.Arguments -eq 'serve --open-browser') 'Unexpected installed shortcut arguments'
$exe = $link.TargetPath
Require (Test-Path $exe) 'Shortcut target does not exist'
Require ($link.TargetPath -eq (Resolve-Path $exe).Path) 'Shortcut target path mismatch'
$edge = Join-Path ${env:ProgramFiles(x86)} 'Microsoft/Edge/Application/msedge.exe'
Require (Test-Path $edge) 'Installed Edge required'

# Phase 2: Isolated profile for the server — never touches the runner's app profile.
function Free-Port {
    $listener = [Net.Sockets.TcpListener]::new([Net.IPAddress]::Loopback,0)
    $listener.Start(); $value=$listener.LocalEndpoint.Port; $listener.Stop(); return $value
}
$port=Free-Port
$root=Join-Path $env:RUNNER_TEMP ('valentina-launch-' + [guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Path "$root/.huginn","$root/local","$root/roaming" -Force | Out-Null
$config=@{version=13;web_ui=@{enabled=$true;port=$port;auto_open=$false;bind='127.0.0.1'};scheduler_enabled=$false;tools_enabled=$false;mcp_servers=@()} | ConvertTo-Json -Depth 4
[IO.File]::WriteAllText("$root/.huginn/config.json",$config)
# Only this child script's environment changes; never use the runner's app profile.
$env:USERPROFILE=$root; $env:HUGINN_HOME=$root
$env:APPDATA="$root/roaming"; $env:LOCALAPPDATA="$root/local"
$env:NVIDIA_NIM_API_KEY=''; $env:VALENTINA_INTAKE_HMAC_SECRET=''
$base="http://127.0.0.1:$port"
$daemonId=$null
$edgeProc=$null
try {
    # Phase 3: Launch the installed shortcut twice. Verify server readiness, same
    # daemon PID, loopback-only bind, and CRM restart persistence.
    for ($cycle=1;$cycle -le 2;$cycle++) {
        Start-Process -FilePath $ShortcutPath -WindowStyle Hidden
        $ready=$false
        $lastErr=$null
        for ($attempt=0;$attempt -lt 60;$attempt++) {
            Start-Sleep -Milliseconds 500
            try {
                $tokenResp = Invoke-RestMethod "$base/api/v1/token" -TimeoutSec 2 -ErrorAction Stop
                $token = $tokenResp.token
                $resp = Invoke-RestMethod "$base/api/v1/valentina/licenses" -Headers @{Authorization="Bearer $token"} -TimeoutSec 2 -ErrorAction Stop
                if ($resp -and $resp.upstream_commit -eq 'f01c1d84c08b1de972d8cc268da25602598adff8') { $ready=$true; break }
            } catch { $lastErr = $_.Exception.Message }
        }
        if (-not $ready) {
            Diagnose "Cycle ${cycle}: server not ready after 30s (last error: $lastErr)"
            Diagnose "Cycle ${cycle}: shortcut=$ShortcutPath exe=$exe port=$port root=$root"
        }
        Require $ready "Server did not become ready on shortcut cycle $cycle"

        $currentId=[int](Get-Content "$root/.huginn/serve.pid" -Raw).Trim()
        if ($cycle -eq 1) { $daemonId=$currentId } else { Require ($currentId -eq $daemonId) 'Second launch replaced the server' }
        $process=Get-Process -Id $daemonId -ErrorAction Stop
        Require ($process.Path -eq $exe) 'Unexpected server process'

        $listeners=@([Net.NetworkInformation.IPGlobalProperties]::GetIPGlobalProperties().GetActiveTcpListeners() | Where-Object Port -eq $port)
        Require ($listeners.Count -eq 1 -and $listeners[0].Address.ToString() -eq '127.0.0.1') 'Non-loopback or duplicate listener'

        $token=(Invoke-RestMethod "$base/api/v1/token" -TimeoutSec 5).token
        $headers=@{Authorization="Bearer $token"}
        if ($cycle -eq 1) {
            $body=@{request_summary='Synthetic shortcut persistence';inbound_channel='manual';privacy_notice=$true} | ConvertTo-Json
            $lead=Invoke-RestMethod "$base/api/v1/valentina/leads" -Method Post -Headers $headers -ContentType 'application/json' -Body $body -TimeoutSec 8
            Require (-not [string]::IsNullOrWhiteSpace($lead.lead_id)) 'No lead ID returned on cycle 1'
        } else {
            $retained=Invoke-RestMethod "$base/api/v1/valentina/leads/$($lead.lead_id)" -Headers $headers -TimeoutSec 5
            Require ($null -ne $retained -and $retained.lead_id -eq $lead.lead_id) 'Synthetic CRM record lost across restart'
        }
    }

    # Phase 4: Real headless Edge UI smoke. Launch Edge headless directly to the
    # local server URL (not via the shortcut's OS default-browser dispatch) and
    # verify a page loads through the Chrome DevTools Protocol. This validates
    # that a real browser can reach the served local UI, without relying on the
    # unreliable registry shell/open/command override.
    $debugPort=Free-Port
    $edgeArgs = @("--headless","--no-first-run","--no-default-browser-check","--remote-debugging-port=$debugPort","--user-data-dir=$root/browser",$base)
    $edgeProc = Start-Process -FilePath $edge -ArgumentList $edgeArgs -PassThru -WindowStyle Hidden
    $pageObserved=$false
    $lastErr=$null
    for ($attempt=0;$attempt -lt 60;$attempt++) {
        Start-Sleep -Milliseconds 500
        try {
            $pages=@(Invoke-RestMethod "http://127.0.0.1:$debugPort/json/list" -TimeoutSec 1 -ErrorAction Stop | Where-Object { $_.type -eq 'page' -and $_.url.StartsWith($base) })
            if ($pages.Count -ge 1) { $pageObserved=$true; break }
        } catch { $lastErr = $_.Exception.Message }
    }
    if (-not $pageObserved) {
        Diagnose "Headless Edge: no page to $base after 30s (last error: $lastErr)"
        Diagnose "Headless Edge: debugPort=$debugPort edgeProc=$($edgeProc.Id)"
    }
    Require $pageObserved 'Headless Edge did not open a page to the local server'

    Write-Output 'BROWSER_LAUNCH_ACCEPTANCE=PASS (installed shortcut twice, same daemon, loopback, retained CRM, headless Edge UI smoke)'
} finally {
    # Stop only this isolated test profile's processes, never an arbitrary server.
    if ($edgeProc -and (Get-Process -Id $edgeProc.Id -ErrorAction SilentlyContinue)) {
        Stop-Process -Id $edgeProc.Id -ErrorAction SilentlyContinue
    }
    if (-not $daemonId -and (Test-Path "$root/.huginn/serve.pid")) { $daemonId=[int](Get-Content "$root/.huginn/serve.pid" -Raw).Trim() }
    if ($daemonId) {
        $owned=Get-Process -Id $daemonId -ErrorAction SilentlyContinue
        if ($owned -and $owned.Path -eq $exe) { Stop-Process -Id $daemonId -ErrorAction SilentlyContinue }
    }
    if (Test-Path "$root/.huginn/tray.pid") {
        $trayId=[int](Get-Content "$root/.huginn/tray.pid" -Raw).Trim()
        $tray=Get-Process -Id $trayId -ErrorAction SilentlyContinue
        if ($tray -and $tray.Path -eq $exe) { Stop-Process -Id $trayId -ErrorAction SilentlyContinue }
    }
    foreach ($process in Get-CimInstance Win32_Process -ErrorAction SilentlyContinue | Where-Object { $_.CommandLine -and $_.CommandLine.Contains($root) -and $_.Name -eq 'msedge.exe' }) { Stop-Process -Id $process.ProcessId -ErrorAction SilentlyContinue }
}
