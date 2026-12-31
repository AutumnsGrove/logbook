# Logbook update watcher for Windows. Task Scheduler runs "update.ps1 -Watch" as SYSTEM. The port of
# deploy/watcher/update.sh, with the same signal files (docs/UPDATE.md).
#
# Safety rules:
#   - The app cannot name a download. The only source is this repository's GitHub releases.
#   - The download must match the published SHA-256 before anything is stopped.
#   - This script, the program and .env sit where only an administrator can write.
#   - A result file is written on every update path.
#   - If the new version is not healthy, the old program and the database snapshot go back.
param(
    [string]$InstallDir = $PSScriptRoot,
    [switch]$Watch,
    # Define the functions and do nothing: the installer and the tests use this.
    [switch]$Load
)

$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'   # the progress bar slows downloads badly in 5.1
[Net.ServicePointManager]::SecurityProtocol = [Net.SecurityProtocolType]::Tls12
# Started from PowerShell 7, 5.1 inherits its module path and then cannot load Get-FileHash.
if ($PSVersionTable.PSEdition -eq 'Desktop') {
    $env:PSModulePath = [Environment]::GetEnvironmentVariable('PSModulePath', 'Machine')
}

$Repo = 'AutumnsGrove/logbook'
$TaskName = 'Logbook'
$AssetName = 'logbook-windows-amd64.exe'
$EnvFile = Join-Path $InstallDir '.env'
$Exe = Join-Path $InstallDir 'logbook.exe'
$NewExe = Join-Path $InstallDir 'logbook.new.exe'
$PrevExe = Join-Path $InstallDir 'logbook.prev.exe'
$HealthPolls = 60
$HealthSleep = 2

function Get-Setting([string]$Name, [string]$Default) {
    if (Test-Path -LiteralPath $EnvFile) {
        foreach ($line in [IO.File]::ReadAllLines($EnvFile)) {
            $key, $value = $line.Trim() -split '=', 2
            if ($null -ne $value -and $key.Trim() -eq $Name) {
                $value = $value.Trim().Trim('"')
                if ($value) { return $value }
            }
        }
    }
    return $Default
}

function Resolve-Setting([string]$Name, [string]$Default) {
    $path = Get-Setting $Name $Default
    if ([IO.Path]::IsPathRooted($path)) { return $path }
    return Join-Path $InstallDir $path
}

function Get-SignalDir { Resolve-Setting 'LOGBOOK_UPDATE_DIR' 'update-signal' }
function Get-DataDir { Resolve-Setting 'LOGBOOK_DATA_DIR' 'data' }
function Get-Port { (Get-Setting 'LOGBOOK_ADDR' '127.0.0.1:8906') -replace '^.*:', '' }
function Get-Now { [DateTime]::UtcNow.ToString('yyyy-MM-ddTHH:mm:ssZ') }

# Atomic, and without the byte order mark that 5.1 adds: the app rejects JSON that starts with one.
function Write-Signal([string]$Name, [string]$Content) {
    $dir = Get-SignalDir
    [void][IO.Directory]::CreateDirectory($dir)
    $path = Join-Path $dir $Name
    [IO.File]::WriteAllText("$path.tmp", "$Content`n", (New-Object Text.UTF8Encoding $false))
    # The app may be reading the old file at this instant.
    for ($try = 1; ; $try++) {
        try {
            if (Test-Path -LiteralPath $path) { [IO.File]::Replace("$path.tmp", $path, [NullString]::Value) }
            else { [IO.File]::Move("$path.tmp", $path) }
            return
        } catch {
            if ($try -ge 20) { throw }
            Start-Sleep -Milliseconds 100
        }
    }
}

function Write-Result([string]$Status, [string]$Detail, [string]$Target) {
    $Detail = $Detail -replace '[\x00-\x1f]', ' '
    if ($Detail.Length -gt 400) { $Detail = '...' + $Detail.Substring($Detail.Length - 400) }
    Write-Signal 'result' (ConvertTo-Json -Compress ([ordered]@{
                status = $Status; detail = $Detail; target = $Target; finished_at = (Get-Now)
            }))
}

function Write-Available([string]$Current, $Latest) {
    Write-Signal 'available.json' (ConvertTo-Json -Compress ([ordered]@{
                current = $Current; latest = $Latest.Version; latest_digest = $Latest.Sha256
                checked_at = (Get-Now); update_available = ($Current -ne $Latest.Version)
            }))
}

function Remove-Signal([string]$Name) {
    Remove-Item -LiteralPath (Join-Path (Get-SignalDir) $Name) -Force -ErrorAction SilentlyContinue
}

# --- the outside world. The tests replace these. ---

function Get-Release([string]$Tag) {
    $which = 'latest'
    if ($Tag -ne 'latest') { $which = "tags/$Tag" }
    Invoke-RestMethod -UseBasicParsing -TimeoutSec 30 -Headers @{ 'User-Agent' = 'logbook-updater' } `
        -Uri "https://api.github.com/repos/$Repo/releases/$which"
}

function Get-Download([string]$Url, [string]$Path) {
    Invoke-WebRequest -UseBasicParsing -TimeoutSec 300 -Uri $Url -OutFile $Path
}

function Start-App { Start-ScheduledTask -TaskName $TaskName }

# Only the process running this install's program: another copy is not ours to stop.
function Get-AppProcess {
    Get-Process -Name 'logbook' -ErrorAction SilentlyContinue | Where-Object { $_.Path -eq $Exe }
}

function Stop-App {
    Stop-ScheduledTask -TaskName $TaskName -ErrorAction SilentlyContinue
    $running = @(Get-AppProcess)
    if ($running.Count) {
        $running | Stop-Process -Force
        $running | Wait-Process -Timeout 30
    }
    # Windows can hold the file a moment longer. After 15 s, let whatever replaces it report why.
    for ($i = 0; $i -lt 150 -and (Test-Path -LiteralPath $Exe); $i++) {
        try { [IO.File]::Open($Exe, 'Open', 'ReadWrite', 'None').Dispose(); return }
        catch { Start-Sleep -Milliseconds 100 }
    }
}

# Only a listener the app would collide with. tailscale serve uses the same port on other addresses.
function Test-PortTaken([int]$Port) {
    $own = (Get-Setting 'LOGBOOK_ADDR' '127.0.0.1:8906') -replace ':[^:]*$' -replace '[\[\]]'
    [bool](Get-NetTCPConnection -State Listen -LocalPort $Port -ErrorAction SilentlyContinue |
            Where-Object { $_.LocalAddress -in $own, '127.0.0.1', '0.0.0.0', '::' })
}

# --- the update ---

function Get-Health {
    try {
        Invoke-RestMethod -UseBasicParsing -TimeoutSec 3 -Uri "http://127.0.0.1:$(Get-Port)/healthz"
    } catch { $null }
}

function Wait-Healthy([string]$Version) {
    for ($i = 0; $i -lt $HealthPolls; $i++) {
        $health = Get-Health
        if ($health -and $health.status -eq 'ok' -and $health.version -eq $Version) { return $true }
        Start-Sleep -Seconds $HealthSleep
    }
    return $false
}

function Get-CurrentVersion {
    try {
        $version = & $Exe version
        if ($LASTEXITCODE -eq 0 -and $version) { return "$version".Trim() }
    } catch { }
    return 'unknown'
}

# Ask GitHub what the newest release is, and refuse anything that is not shaped like ours.
function Get-Latest {
    $tag = Get-Setting 'LOGBOOK_UPDATE_TAG' 'latest'
    if ($tag -notmatch '^[A-Za-z0-9._-]{1,64}$') { throw "LOGBOOK_UPDATE_TAG in .env is not a valid tag name: $tag" }
    $release = Get-Release $tag
    $version = "$($release.tag_name)"
    if ($version -notmatch '^r\d+\.[0-9a-f]{7,40}$') { throw "the release is not named like a version: $version" }
    $prefix = "https://github.com/$Repo/releases/download/$version/"
    $urls = @{}
    foreach ($name in $AssetName, "$AssetName.sha256") {
        $asset = @($release.assets | Where-Object { $_.name -eq $name })
        if ($asset.Count -ne 1) { throw "release $version has no $name" }
        if ($asset[0].browser_download_url -cne "$prefix$name") { throw "refusing a download from an unexpected address" }
        $urls[$name] = $asset[0].browser_download_url
    }
    $sumFile = Join-Path $InstallDir 'logbook.new.sha256'
    Get-Download $urls["$AssetName.sha256"] $sumFile
    $sum = (([IO.File]::ReadAllText($sumFile)).Trim() -split '\s+')[0].ToLower()
    Remove-Item -LiteralPath $sumFile -Force
    if ($sum -notmatch '^[0-9a-f]{64}$') { throw "release $version has an unreadable checksum" }
    return [pscustomobject]@{ Version = $version; Url = $urls[$AssetName]; Sha256 = $sum }
}

function Save-Program($Latest) {
    Get-Download $Latest.Url $NewExe
    $got = (Get-FileHash -LiteralPath $NewExe -Algorithm SHA256).Hash.ToLower()
    if ($got -ne $Latest.Sha256) {
        Remove-Item -LiteralPath $NewExe -Force
        throw "the download does not match its checksum, so nothing was changed"
    }
}

function Invoke-Snapshot {
    $out = & $Exe --env-file $EnvFile snapshot 2>&1
    if ($LASTEXITCODE -ne 0) { throw "$out" }
}

function Restore-Previous([bool]$SnapshotTaken) {
    Stop-App
    Copy-Item -LiteralPath $PrevExe -Destination $Exe -Force
    $db = Join-Path (Get-DataDir) 'logbook.db'
    $snapshot = Join-Path (Get-DataDir) 'backups\pre-update.db'
    if ($SnapshotTaken -and (Test-Path -LiteralPath $snapshot)) {
        Copy-Item -LiteralPath $snapshot -Destination $db -Force
        Remove-Item -LiteralPath "$db-wal", "$db-shm" -Force -ErrorAction SilentlyContinue
    }
    Start-App
    if (-not (Wait-Healthy (Get-CurrentVersion))) { throw 'the previous version did not come back healthy' }
}

function Install-Latest {
    $script:Target = ''
    $latest = Get-Latest
    $script:Target = $latest.Version
    $current = Get-CurrentVersion
    if ($current -eq $latest.Version) {
        Write-Available $current $latest
        Write-Result 'skipped' 'already running the newest version' $latest.Version
        return
    }
    Save-Program $latest

    # The migrations only go forward, so the snapshot is what makes rolling back safe. If the app is
    # not running the update goes ahead without one: it may be the fix.
    $snapshotTaken = $false
    $wasRunning = $null -ne (Get-Health)
    try {
        Invoke-Snapshot
        $snapshotTaken = $true
    } catch {
        if ($wasRunning) { throw "could not take a database snapshot, so nothing was changed: $_" }
    }

    Copy-Item -LiteralPath $Exe -Destination $PrevExe -Force
    $problem = 'it never reported healthy'
    try {
        Stop-App
        Move-Item -LiteralPath $NewExe -Destination $Exe -Force
        Start-App
        $healthy = Wait-Healthy $latest.Version
    } catch {
        $healthy = $false
        $problem = "$_"
    }
    if (-not $healthy) {
        try { Restore-Previous $snapshotTaken }
        catch { throw "update failed AND rollback to the previous version also failed, Logbook may be down right now: $problem; $_" }
        throw "the new version did not start, so the previous one is back: $problem"
    }
    Write-Available $latest.Version $latest
    Write-Result 'ok' "updated to $($latest.Version)" $latest.Version
}

# Held by whoever is updating or starting the app. Nothing when someone else has it.
function Lock-Update {
    try { [IO.File]::Open((Join-Path $InstallDir '.update.lock'), 'OpenOrCreate', 'ReadWrite', 'None') }
    catch { $null }
}

# Bring the app back if it has died, but never while an update is swapping the program.
function Restart-DeadApp {
    $lock = Lock-Update
    if (-not $lock) { return }
    try { if (-not (Get-AppProcess)) { Start-App } }
    finally { $lock.Dispose() }
}

# Act on whatever the app has asked for. One run at a time.
function Invoke-Signals([switch]$Update) {
    $signals = Get-SignalDir
    $requested = Join-Path $signals 'requested'
    $hasRequest = Test-Path -LiteralPath $requested
    $hasCheck = Test-Path -LiteralPath (Join-Path $signals 'check')
    if (-not ($Update -or $hasRequest -or $hasCheck)) { return }
    $lock = Lock-Update
    if (-not $lock) {
        Write-Output 'an update run is already in progress, skipping'
        return
    }
    try {
        if (-not ($Update -or $hasRequest)) {
            # Check only: change nothing. On failure the app keeps showing the old answer.
            try { Write-Available (Get-CurrentVersion) (Get-Latest) }
            catch { Write-Output "could not look up the newest version: $_" }
            return
        }
        $script:Target = ''
        try {
            # The app only ever writes the word "latest". Anything else is a bug or tampering.
            if ($hasRequest -and ([IO.File]::ReadAllText($requested)).Trim() -cne 'latest') {
                throw "refusing an unexpected update request (expected the word 'latest')"
            }
            Install-Latest
        } catch {
            Write-Result 'failed' "$($_.Exception.Message)" $script:Target
        } finally {
            Remove-Signal 'requested'
        }
    } finally {
        Remove-Signal 'check'
        Remove-Item -LiteralPath $NewExe -Force -ErrorAction SilentlyContinue
        $lock.Dispose()
    }
}

if ($Load) { return }

if (-not $Watch) {
    # By hand: update to the newest version now.
    Invoke-Signals -Update
    return
}

$beat = [DateTime]::MinValue
while ($true) {
    try {
        if (([DateTime]::UtcNow - $beat).TotalSeconds -ge 60) {
            Write-Signal 'heartbeat' (Get-Now)
            $beat = [DateTime]::UtcNow
            Restart-DeadApp
        }
        Invoke-Signals
    } catch {
        Write-Output "watcher: $_"
    }
    Start-Sleep -Seconds 2
}
