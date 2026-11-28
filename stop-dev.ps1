param(
    [ValidateSet("all", "fleet", "gateway", "frontend", "nginx")]
    [string]$Service = "all"
)

$ErrorActionPreference = "Stop"
$root = $PSScriptRoot
$servicesDirectory = Join-Path $root "nginx\logs\services"
$servicePorts = @{
    fleet    = 8081
    gateway  = 3000
    frontend = 5173
}

function Stop-ManagedService {
    param([string]$ServiceId)

    $pidFile = Join-Path $servicesDirectory "$ServiceId.pid"
    if (-not (Test-Path $pidFile)) {
        $port = $servicePorts[$ServiceId]
        $listener = Get-NetTCPConnection -LocalPort $port -State Listen -ErrorAction SilentlyContinue |
            Select-Object -First 1
        if ($listener) {
            Write-Warning "$ServiceId is listening on port $port but was not started by the current dev.ps1; leaving it running."
        }
        else {
            Write-Host "$ServiceId is not running under dev.ps1."
        }
        return
    }

    $pidText = (Get-Content $pidFile -Raw).Trim()
    if ($pidText -notmatch '^\d+$') {
        throw "The $ServiceId PID file is invalid: $pidFile"
    }
    $servicePid = [int]$pidText
    $serviceProcess = Get-CimInstance Win32_Process `
        -Filter "ProcessId = $servicePid" -ErrorAction SilentlyContinue
    if (-not $serviceProcess) {
        Remove-Item $pidFile -Force
        Write-Host "$ServiceId was already stopped."
        return
    }
    if ($serviceProcess.Name -notin @("powershell.exe", "pwsh.exe") -or
        $serviceProcess.CommandLine -notlike "*RentGoDevService:$ServiceId*") {
        throw "The $ServiceId PID file points to an unrelated process (PID $servicePid); refusing to stop it."
    }

    $allProcesses = @(Get-CimInstance Win32_Process)
    $descendantIds = [System.Collections.Generic.List[int]]::new()
    $parentIds = @($servicePid)
    while ($parentIds.Count -gt 0) {
        $children = @($allProcesses | Where-Object { $_.ParentProcessId -in $parentIds })
        if ($children.Count -eq 0) {
            break
        }
        foreach ($child in $children) {
            $descendantIds.Add([int]$child.ProcessId)
        }
        $parentIds = @($children | ForEach-Object { [int]$_.ProcessId })
    }

    for ($index = $descendantIds.Count - 1; $index -ge 0; $index--) {
        Stop-Process -Id $descendantIds[$index] -Force -ErrorAction SilentlyContinue
    }
    Stop-Process -Id $servicePid -Force -ErrorAction SilentlyContinue
    Remove-Item $pidFile -Force
    Write-Host "Stopped $Service."
}

$servicesToStop = if ($Service -eq "all") {
    @("frontend", "gateway", "fleet", "nginx")
}
else {
    @($Service)
}

foreach ($serviceId in $servicesToStop) {
    if ($serviceId -eq "nginx") {
        & (Join-Path $root "stop-nginx.ps1")
    }
    else {
        Stop-ManagedService $serviceId
    }
}
