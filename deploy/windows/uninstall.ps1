# Removes Logbook from Windows. Needs an administrator. Your data stays unless you ask otherwise.
param(
    [string]$InstallDir = (Join-Path $env:ProgramFiles 'Logbook'),
    [string]$DataRoot = (Join-Path $env:ProgramData 'Logbook'),
    # Also delete the database, snapshots and logs. There is no way back.
    [switch]$RemoveData
)

$ErrorActionPreference = 'Stop'
$me = [Security.Principal.WindowsPrincipal][Security.Principal.WindowsIdentity]::GetCurrent()
if (-not $me.IsInRole('Administrators')) { throw 'Run this from PowerShell opened with "Run as administrator".' }

# The updater first, or it would start the app again.
foreach ($task in 'Logbook Updater', 'Logbook') {
    Stop-ScheduledTask -TaskName $task -ErrorAction SilentlyContinue
    Unregister-ScheduledTask -TaskName $task -Confirm:$false -ErrorAction SilentlyContinue
}
$exe = Join-Path $InstallDir 'logbook.exe'
$running = @(Get-Process -Name 'logbook' -ErrorAction SilentlyContinue | Where-Object { $_.Path -eq $exe })
if ($running.Count) { $running | Stop-Process -Force; $running | Wait-Process -Timeout 30 }

Set-Location $env:SystemRoot
if (Test-Path -LiteralPath $InstallDir) { Remove-Item -LiteralPath $InstallDir -Recurse -Force }
if ($RemoveData -and (Test-Path -LiteralPath $DataRoot)) {
    Remove-Item -LiteralPath $DataRoot -Recurse -Force
    Write-Output 'Logbook and its data are gone.'
} else {
    Write-Output "Logbook is gone. Your data is still in $DataRoot"
}
Write-Output 'To stop sharing it with your phone: tailscale serve --https=8906 off'
