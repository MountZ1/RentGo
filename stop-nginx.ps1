$ErrorActionPreference = "Stop"
$root = $PSScriptRoot
$nginxPrefix = Join-Path $root "nginx"
$pidFile = Join-Path $nginxPrefix "logs\nginx.pid"

if (-not (Test-Path $pidFile)) {
    $listener = Get-NetTCPConnection -LocalPort 80 -State Listen -ErrorAction SilentlyContinue |
        Select-Object -First 1
    if ($listener) {
        throw "Port 80 is in use, but the project Nginx PID file is missing; refusing to stop an unverified process."
    }
    Write-Host "The project Nginx instance is not running."
    exit 0
}

$pidContent = Get-Content -LiteralPath $pidFile -Raw
if ([string]::IsNullOrWhiteSpace($pidContent)) {
    $listener = Get-NetTCPConnection -LocalPort 80 -State Listen -ErrorAction SilentlyContinue |
        Select-Object -First 1
    if ($listener) {
        throw "The project Nginx PID file is empty while port 80 is listening; refusing to stop an unverified process."
    }
    Remove-Item -LiteralPath $pidFile -Force
    Write-Host "Removed the empty project Nginx PID file; Nginx is not listening on port 80."
    exit 0
}

$pidText = $pidContent.Trim()
if ($pidText -notmatch '^\d+$') {
    throw "The project Nginx PID file is invalid: $pidFile"
}
$master = Get-CimInstance Win32_Process -Filter "ProcessId = $pidText" -ErrorAction SilentlyContinue
if (-not $master) {
    Remove-Item $pidFile -Force
    Write-Host "Removed the stale project Nginx PID file."
    exit 0
}
if ($master.Name -ne "nginx.exe" -or $master.CommandLine -notlike "*$nginxPrefix*") {
    throw "The project Nginx PID file points to an unrelated process (PID $pidText); refusing to stop it."
}

if ($env:NGINX_HOME) {
    $nginxExecutable = Join-Path (Resolve-Path $env:NGINX_HOME).Path "nginx.exe"
}
else {
    $nginxCommand = Get-Command nginx.exe -ErrorAction SilentlyContinue
    if (-not $nginxCommand) {
        throw "Nginx was not found. Set NGINX_HOME or add nginx.exe to PATH."
    }
    $nginxExecutable = $nginxCommand.Source
}

if (-not (Test-Path $nginxExecutable)) {
    throw "nginx.exe was not found at $nginxExecutable."
}

& $nginxExecutable -p $nginxPrefix -c "nginx.conf" -s quit
if ($LASTEXITCODE -ne 0) {
    throw "Could not stop the project Nginx instance."
}

for ($attempt = 0; $attempt -lt 10; $attempt++) {
    $master = Get-CimInstance Win32_Process -Filter "ProcessId = $pidText" -ErrorAction SilentlyContinue
    if (-not $master) {
        break
    }
    Start-Sleep -Seconds 1
}
$master = Get-CimInstance Win32_Process -Filter "ProcessId = $pidText" -ErrorAction SilentlyContinue
if ($master) {
    throw "Nginx did not stop gracefully; master process $pidText is still running."
}
if (Test-Path $pidFile) {
    Remove-Item $pidFile -Force
}
Write-Host "Stopped the project Nginx instance."
