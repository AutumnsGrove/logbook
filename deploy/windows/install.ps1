# Installs Logbook on Windows 11, or repairs an install. Needs an administrator (docs/INSTALL.md).
# The program goes in Program Files and the data in ProgramData. It runs as LOCAL SERVICE from boot,
# with nobody signed in. Nothing here opens it to the network: tailscale serve does that.
param(
    [string]$InstallDir = (Join-Path $env:ProgramFiles 'Logbook'),
    [string]$DataRoot = (Join-Path $env:ProgramData 'Logbook'),
    # Install this program instead of downloading the newest release.
    [string]$FromFile = '',
    # Keep a copy of what this prints, for when it runs in a window that closes.
    [string]$Transcript = ''
)

$ErrorActionPreference = 'Stop'
if ($Transcript) { Start-Transcript -Path $Transcript -Force | Out-Null }

try {
    $me = [Security.Principal.WindowsIdentity]::GetCurrent()
    if (-not ([Security.Principal.WindowsPrincipal]$me).IsInRole('Administrators')) {
        throw 'Run this from PowerShell opened with "Run as administrator".'
    }
    if ($FromFile) { $FromFile = (Resolve-Path -LiteralPath $FromFile).Path }

    . (Join-Path $PSScriptRoot 'update.ps1') -InstallDir $InstallDir -Load

    function Set-Access([string]$Path, [string[]]$Grants) {
        # By SID, so it works whatever language Windows is in.
        & icacls.exe $Path /inheritance:r /grant:r $Grants | Out-Null
        if ($LASTEXITCODE -ne 0) { throw "could not set permissions on $Path" }
    }
    $system = '*S-1-5-18'; $admins = '*S-1-5-32-544'; $service = '*S-1-5-19'; $users = '*S-1-5-32-545'

    # The updater runs these files as SYSTEM, so only an administrator may write them.
    [void](New-Item -ItemType Directory -Force $InstallDir)
    Set-Access $InstallDir "${system}:(OI)(CI)F", "${admins}:(OI)(CI)F", "${service}:(OI)(CI)RX", "${users}:(OI)(CI)RX"

    # The data is yours: the app may write it, you may read it, other accounts may not.
    [void](New-Item -ItemType Directory -Force $DataRoot)
    & icacls.exe $DataRoot /setowner $admins | Out-Null
    Set-Access $DataRoot "${system}:(OI)(CI)F", "${admins}:(OI)(CI)F", "${service}:(OI)(CI)M", "*$($me.User.Value):(OI)(CI)RX"

    if (-not (Test-Path -LiteralPath $EnvFile)) {
        $hostName = ''
        if (Get-Command tailscale -ErrorAction SilentlyContinue) {
            $status = & tailscale status --json | Out-String | ConvertFrom-Json
            if ($status.Self.DNSName) { $hostName = $status.Self.DNSName.TrimEnd('.') }
        }
        if (-not $hostName) {
            Write-Warning "Tailscale gave no name. Put it in LOGBOOK_ALLOWED_HOSTS in $EnvFile to use your phone."
        }
        [IO.File]::WriteAllLines($EnvFile, @(
                '# Settings for this install. README.md says what each one is.',
                "LOGBOOK_DATA_DIR=$(Join-Path $DataRoot 'data')",
                "LOGBOOK_UPDATE_DIR=$(Join-Path $DataRoot 'update-signal')",
                "LOGBOOK_LOG_FILE=$(Join-Path $DataRoot 'logs\logbook.log')",
                "LOGBOOK_ALLOWED_HOSTS=$hostName",
                'LOGBOOK_FRAME_ORIGINS='))
    }
    # It will hold a model key one day.
    Set-Access $EnvFile "${system}:F", "${admins}:F", "${service}:R"

    # Unregistering leaves a running watcher alive, and it could restart the old program mid-repair.
    Stop-ScheduledTask -TaskName 'Logbook Updater' -ErrorAction SilentlyContinue
    Unregister-ScheduledTask -TaskName 'Logbook Updater' -Confirm:$false -ErrorAction SilentlyContinue
    Stop-App
    $port = [int](Get-Port)
    if (Get-NetTCPConnection -State Listen -LocalPort $port -ErrorAction SilentlyContinue) {
        throw "something else is already listening on port $port"
    }

    if ($FromFile) { Copy-Item -LiteralPath $FromFile -Destination $NewExe -Force }
    else { Save-Program (Get-Latest) }
    Move-Item -LiteralPath $NewExe -Destination $Exe -Force
    foreach ($script in 'update.ps1', 'uninstall.ps1') {
        Copy-Item -LiteralPath (Join-Path $PSScriptRoot $script) -Destination $InstallDir -Force
    }

    $forever = @{
        ExecutionTimeLimit = [TimeSpan]::Zero; MultipleInstances = 'IgnoreNew'; StartWhenAvailable = $true
        AllowStartIfOnBatteries = $true; DontStopIfGoingOnBatteries = $true
        RestartCount = 3; RestartInterval = (New-TimeSpan -Minutes 1)
    }
    $boot = New-ScheduledTaskTrigger -AtStartup

    Register-ScheduledTask -TaskName $TaskName -Force -Trigger $boot `
        -Settings (New-ScheduledTaskSettingsSet @forever) `
        -Principal (New-ScheduledTaskPrincipal -UserId 'NT AUTHORITY\LOCALSERVICE' -LogonType ServiceAccount) `
        -Action (New-ScheduledTaskAction -Execute $Exe -Argument "--env-file `"$EnvFile`" serve" -WorkingDirectory $InstallDir) |
        Out-Null

    # Every 5 minutes is a no-op while it runs, and starts it again if it has died.
    $again = New-ScheduledTaskTrigger -Once -At (Get-Date) -RepetitionInterval (New-TimeSpan -Minutes 5)
    $updater = Join-Path $InstallDir 'update.ps1'
    Register-ScheduledTask -TaskName 'Logbook Updater' -Force -Trigger $boot, $again `
        -Settings (New-ScheduledTaskSettingsSet @forever) `
        -Principal (New-ScheduledTaskPrincipal -UserId 'NT AUTHORITY\SYSTEM' -LogonType ServiceAccount) `
        -Action (New-ScheduledTaskAction -Execute 'powershell.exe' -WorkingDirectory $InstallDir `
            -Argument "-NoProfile -NonInteractive -ExecutionPolicy Bypass -File `"$updater`" -Watch") |
        Out-Null

    Start-App
    $version = Get-CurrentVersion
    if (-not (Wait-Healthy $version)) {
        throw "installed, but it did not answer on port $port. Look in $(Join-Path $DataRoot 'logs\logbook.log')"
    }
    Start-ScheduledTask -TaskName 'Logbook Updater'

    Write-Output "Logbook $version is running at http://127.0.0.1:$port"
    Write-Output "For your phone: tailscale serve --bg --https=$port http://127.0.0.1:$port"
} catch {
    Write-Output "FAILED: $_"
    exit 1
} finally {
    if ($Transcript) { Stop-Transcript | Out-Null }
}
