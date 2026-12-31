# Tests update.ps1 against real Logbook binaries on a spare loopback port. Only the GitHub release and
# Task Scheduler are stood in. Run by: go run ./tools/task watcher-test
$ErrorActionPreference = 'Stop'
$script:Failed = 0

function Assert-That([string]$What, [bool]$Ok, $Got = '') {
    if ($Ok) { Write-Host "  ok   $What" }
    else { $script:Failed++; Write-Host "  FAIL $What $Got" }
}

$repoRoot = (Resolve-Path (Join-Path $PSScriptRoot '..\..')).Path
$sandbox = Join-Path ([IO.Path]::GetTempPath()) "logbook-update-test-$PID"
$builds = Join-Path $sandbox 'builds'
$install = Join-Path $sandbox 'Program Files'   # a space, like the real one
[void](New-Item -ItemType Directory -Force $builds, $install)

function New-Build([string]$Version) {
    $out = Join-Path $builds "$Version.exe"
    Push-Location $repoRoot
    try {
        & go build -ldflags "-X github.com/AutumnsGrove/logbook/internal/version.Version=$Version" -o $out ./cmd/logbook
        if ($LASTEXITCODE -ne 0) { throw 'go build failed' }
    } finally { Pop-Location }
    return $out
}

$v1 = 'r1.aaaaaaa'
$v2 = 'r2.bbbbbbb'
$firstBuild = New-Build $v1
$secondBuild = New-Build $v2
$garbage = Join-Path $builds 'garbage.exe'
[IO.File]::WriteAllText($garbage, 'not a program')

$listener = New-Object Net.Sockets.TcpListener ([Net.IPAddress]::Loopback), 0
$listener.Start(); $port = $listener.LocalEndpoint.Port; $listener.Stop()

. (Join-Path $PSScriptRoot 'update.ps1') -InstallDir $install -Load
$HealthPolls = 15
$HealthSleep = 1

function Start-App {
    if ($script:DamageDatabase) {
        # Stands in for a new version whose migration ruins the database before it dies.
        $script:DamageDatabase = $false
        [IO.File]::WriteAllText((Join-Path $sandbox 'data\logbook.db'), ('ruined ' * 1000))
    }
    Start-Process -FilePath $Exe -ArgumentList '--env-file', "`"$EnvFile`"", 'serve' -WindowStyle Hidden
}
function Stop-ScheduledTask { }   # there is no task here

# The fake release: what GitHub would answer, and where its files come from.
function Set-Release([string]$Tag, [string]$File, [string]$Sum = '', [string]$Base = '') {
    if (-not $Sum) { $Sum = (Get-FileHash -LiteralPath $File -Algorithm SHA256).Hash.ToLower() }
    if (-not $Base) { $Base = "https://github.com/AutumnsGrove/logbook/releases/download/$Tag" }
    $script:Release = @{ Tag = $Tag; File = $File; Sum = $Sum; Base = $Base }
    $script:Downloads = 0
}
function Get-Release([string]$Tag) {
    if (-not $script:Release) { throw 'no network' }
    $assets = foreach ($name in $AssetName, "$AssetName.sha256") {
        [pscustomobject]@{ name = $name; browser_download_url = "$($script:Release.Base)/$name" }
    }
    [pscustomobject]@{ tag_name = $script:Release.Tag; assets = $assets }
}
function Get-Download([string]$Url, [string]$Path) {
    if ($Url.EndsWith('.sha256')) { [IO.File]::WriteAllText($Path, "$($script:Release.Sum)  $AssetName`n"); return }
    $script:Downloads++
    Copy-Item -LiteralPath $script:Release.File -Destination $Path -Force
}

$signals = Join-Path $sandbox 'update-signal'
[IO.File]::WriteAllLines($EnvFile, @(
        "LOGBOOK_ADDR=127.0.0.1:$port",
        "LOGBOOK_DATA_DIR=$(Join-Path $sandbox 'data')",
        "LOGBOOK_UPDATE_DIR=$signals"))

function Send-Signal([string]$Name, [string]$Word = 'latest') {
    [void](New-Item -ItemType Directory -Force $signals)
    [IO.File]::WriteAllText((Join-Path $signals $Name), "$Word`n")
}
function Read-Json([string]$Name) {
    $path = Join-Path $signals $Name
    if (Test-Path -LiteralPath $path) { [IO.File]::ReadAllText($path) | ConvertFrom-Json }
}
function Reset-Install {
    Stop-App
    Copy-Item -LiteralPath $firstBuild -Destination $Exe -Force
    Remove-Item -Recurse -Force $signals -ErrorAction SilentlyContinue
    Start-App
    if (-not (Wait-Healthy $v1)) { throw "the old build did not start on port $port" }
}
function Test-Untouched([string]$Because) {
    Assert-That "$Because`: still the old version, running" ((Get-Health).version -eq $v1) (Get-Health).version
    Assert-That "$Because`: the request is cleared" (-not (Test-Path (Join-Path $signals 'requested')))
}

try {
    # Started from PowerShell 7 (as in CI), 5.1 inherits a module path whose first Utility module it
    # cannot load. A fresh process, because this one has the real module already.
    Write-Host 'started from PowerShell 7'
    $foreign = Join-Path $sandbox 'PowerShell 7 modules'
    [void](New-Item -ItemType Directory -Force (Join-Path $foreign 'Microsoft.PowerShell.Utility'))
    [IO.File]::WriteAllText((Join-Path $foreign 'Microsoft.PowerShell.Utility\Microsoft.PowerShell.Utility.psd1'),
        "@{ ModuleVersion='7.0.0.0'; PowerShellVersion='3.0'; CmdletsToExport=@('Get-FileHash'); NestedModules=@('missing.dll') }")
    $inherited = $env:PSModulePath
    $env:PSModulePath = "$foreign;$inherited"
    try {
        $probe = Join-Path $sandbox 'probe.ps1'
        [IO.File]::WriteAllText($probe, ". '$(Join-Path $PSScriptRoot 'update.ps1')' -InstallDir '$install' -Load`n(Get-FileHash -LiteralPath '$probe').Algorithm`n")
        $ErrorActionPreference = 'Continue'
        $got = "$(& powershell.exe -NoProfile -ExecutionPolicy Bypass -File $probe 2>&1)"
        $ErrorActionPreference = 'Stop'
    } finally { $env:PSModulePath = $inherited }
    Assert-That 'can still hash a download' ($got -eq 'SHA256') $got

    Write-Host 'check'
    Reset-Install
    Set-Release $v2 $secondBuild
    Send-Signal 'check'
    Invoke-Signals
    $a = Read-Json 'available.json'
    Assert-That 'says a new version is available' ($a.update_available -and $a.latest -eq $v2)
    Assert-That 'downloads and changes nothing' ($script:Downloads -eq 0 -and (Get-Health).version -eq $v1)
    Assert-That 'clears the signal' (-not (Test-Path (Join-Path $signals 'check')))
    $first = [IO.File]::ReadAllBytes((Join-Path $signals 'available.json'))[0]
    Assert-That 'writes JSON with no byte order mark' ($first -eq [byte][char]'{') $first

    Write-Host 'check with no network'
    $script:Release = $null
    Send-Signal 'check'
    Invoke-Signals | Out-Null
    Assert-That 'keeps the old answer' ((Read-Json 'available.json').latest -eq $v2)

    Write-Host 'update'
    Set-Release $v2 $secondBuild
    Send-Signal 'requested'
    Invoke-Signals
    $r = Read-Json 'result'
    Assert-That 'reports ok' ($r.status -eq 'ok') $r.detail
    Assert-That 'the new version is running' ((Get-Health).version -eq $v2)
    Assert-That 'took a snapshot first' (Test-Path (Join-Path $sandbox 'data\backups\pre-update.db'))
    Assert-That 'clears the request' (-not (Test-Path (Join-Path $signals 'requested')))

    Write-Host 'update when already newest'
    Send-Signal 'requested'
    Invoke-Signals
    Assert-That 'skips' ((Read-Json 'result').status -eq 'skipped' -and $script:Downloads -eq 1)

    Write-Host 'the download does not match its checksum'
    Reset-Install
    Set-Release $v2 $secondBuild ('0' * 64)
    Send-Signal 'requested'
    Invoke-Signals
    Assert-That 'fails and says why' ((Read-Json 'result').detail -like '*checksum*')
    Test-Untouched 'bad checksum'

    Write-Host 'a download from somewhere else'
    Set-Release $v2 $secondBuild '' 'https://example.invalid'
    Send-Signal 'requested'
    Invoke-Signals
    Assert-That 'is refused' ((Read-Json 'result').detail -like '*unexpected address*')
    Test-Untouched 'foreign address'

    Write-Host 'a request that names something'
    Set-Release $v2 $secondBuild
    Send-Signal 'requested' 'https://example.invalid/evil.exe'
    Invoke-Signals
    Assert-That 'is refused' ((Read-Json 'result').detail -like '*refusing*' -and $script:Downloads -eq 0)
    Test-Untouched 'bad request'

    Write-Host 'the new version is not a working program'
    Set-Release $v2 $garbage
    Send-Signal 'requested'
    Invoke-Signals
    $r = Read-Json 'result'
    Assert-That 'reports the rollback' ($r.status -eq 'failed' -and $r.detail -like '*previous one is back*') $r.detail
    Test-Untouched 'broken program'

    Write-Host 'the new version reports the wrong version'
    $HealthPolls = 3
    Set-Release 'r3.ccccccc' $secondBuild
    Send-Signal 'requested'
    Invoke-Signals
    $HealthPolls = 15
    Assert-That 'rolls back' ((Read-Json 'result').detail -like '*previous one is back*')
    Test-Untouched 'wrong version'

    Write-Host 'the new version damages the database'
    Reset-Install
    Set-Release $v2 $garbage
    $script:DamageDatabase = $true
    Send-Signal 'requested'
    Invoke-Signals
    Assert-That 'rolls back' ((Read-Json 'result').detail -like '*previous one is back*') (Read-Json 'result').detail
    Test-Untouched 'damaged database'

    Write-Host 'the app is not running (an update may be the fix)'
    Stop-App
    Set-Release $v2 $secondBuild
    Invoke-Signals -Update
    Assert-That 'updates anyway' ((Read-Json 'result').status -eq 'ok' -and (Get-Health).version -eq $v2)

    Write-Host 'bringing back a dead app'
    Stop-App
    $held = [IO.File]::Open((Join-Path $install '.update.lock'), 'OpenOrCreate', 'ReadWrite', 'None')
    try {
        Restart-DeadApp
        Assert-That 'waits while an update holds the lock' (-not (Get-AppProcess))
    } finally { $held.Dispose() }
    Restart-DeadApp
    Assert-That 'starts it once the lock is free' (Wait-Healthy $v2)

    # Windows can keep a program file locked for a moment after its process has ended.
    Write-Host 'the program file is released late'
    Stop-App
    $locked = Join-Path $sandbox 'locked'
    $holder = Start-Process powershell.exe -WindowStyle Hidden -PassThru -ArgumentList '-NoProfile', '-Command',
        "`$f = [IO.File]::Open('$Exe', 'Open', 'Read', 'None'); [IO.File]::WriteAllText('$locked', 'x'); Start-Sleep 3; `$f.Dispose()"
    for ($i = 0; $i -lt 100 -and -not (Test-Path $locked); $i++) { Start-Sleep -Milliseconds 100 }
    Stop-App
    $free = $true
    try { [IO.File]::Open($Exe, 'Open', 'ReadWrite', 'None').Dispose() } catch { $free = $false }
    Assert-That 'stopping waits until the file can be replaced' $free
    $holder | Wait-Process

    # tailscale serve listens on this port too, on the tailnet addresses. 127.0.0.2 stands in for one.
    Write-Host 'is the port taken'
    Stop-App
    foreach ($case in @{ Address = '127.0.0.2'; Taken = $false }, @{ Address = '127.0.0.1'; Taken = $true },
        @{ Address = '0.0.0.0'; Taken = $true }) {
        $other = New-Object Net.Sockets.TcpListener ([Net.IPAddress]::Parse($case.Address)), $port
        $other.Start()
        try { Assert-That "a listener on $($case.Address): $($case.Taken)" ((Test-PortTaken $port) -eq $case.Taken) }
        finally { $other.Stop() }
    }

    # The app may be set to bind another loopback address.
    $saved = [IO.File]::ReadAllText($EnvFile)
    [IO.File]::WriteAllText($EnvFile, "LOGBOOK_ADDR=127.0.0.2:$port`n")
    $other = New-Object Net.Sockets.TcpListener ([Net.IPAddress]::Parse('127.0.0.2')), $port
    $other.Start()
    try { Assert-That 'a listener on the configured address: True' (Test-PortTaken $port) }
    finally { $other.Stop(); [IO.File]::WriteAllText($EnvFile, $saved) }

    Write-Host 'the watch loop'
    Remove-Item -Recurse -Force $signals
    $script = Join-Path $PSScriptRoot 'update.ps1'
    $watcher = Start-Process powershell.exe -WindowStyle Hidden -PassThru -ArgumentList `
        '-NoProfile', '-ExecutionPolicy', 'Bypass', '-File', "`"$script`"", '-InstallDir', "`"$install`"", '-Watch'
    try {
        for ($i = 0; $i -lt 30 -and -not (Test-Path (Join-Path $signals 'heartbeat')); $i++) { Start-Sleep 1 }
        $beat = [IO.File]::ReadAllText((Join-Path $signals 'heartbeat')).Trim()
        Assert-That 'writes a heartbeat the app can read' ($beat -match '^\d{4}-\d\d-\d\dT\d\d:\d\d:\d\dZ$') $beat
        Send-Signal 'requested' 'something else'
        for ($i = 0; $i -lt 30 -and (Test-Path (Join-Path $signals 'requested')); $i++) { Start-Sleep 1 }
        Assert-That 'picks up a signal' (-not (Test-Path (Join-Path $signals 'requested')) -and
            (Read-Json 'result').detail -like '*refusing*')
    } finally {
        $watcher | Stop-Process -Force
    }
} finally {
    Stop-App
    Remove-Item -Recurse -Force $sandbox -ErrorAction SilentlyContinue
}

if ($script:Failed) { Write-Host "$($script:Failed) failed"; exit 1 }
Write-Host 'all passed'
