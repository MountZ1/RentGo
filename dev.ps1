$ErrorActionPreference = "Stop"
$root = $PSScriptRoot
$nginxPrefix = Join-Path $root "nginx"
$nginxConfig = Join-Path $nginxPrefix "nginx.conf"

if ($env:NGINX_HOME) {
    $nginxHome = (Resolve-Path $env:NGINX_HOME).Path
    $nginxExecutable = Join-Path $nginxHome "nginx.exe"
}
else {
    $nginxCommand = Get-Command nginx.exe -ErrorAction SilentlyContinue
    if (-not $nginxCommand) {
        throw "Nginx is required. Install Nginx and set NGINX_HOME to its installation directory."
    }
    $nginxExecutable = $nginxCommand.Source
    $nginxHome = Split-Path $nginxExecutable -Parent
}

if (-not (Test-Path $nginxExecutable)) {
    throw "nginx.exe was not found at $nginxExecutable."
}
$nginxPrefixArgument = $nginxPrefix
$nginxPIDFile = Join-Path $nginxPrefix "logs\nginx.pid"

function Get-ProjectNginxMaster {
    if (-not (Test-Path $nginxPIDFile)) {
        return $null
    }

    $pidContent = Get-Content -LiteralPath $nginxPIDFile -Raw
    if ([string]::IsNullOrWhiteSpace($pidContent)) {
        return $null
    }

    $pidText = $pidContent.Trim()
    if ($pidText -notmatch '^\d+$') {
        throw "The project Nginx PID file is invalid: $nginxPIDFile"
    }

    $master = Get-CimInstance Win32_Process -Filter "ProcessId = $pidText" -ErrorAction SilentlyContinue
    if (-not $master) {
        Remove-Item $nginxPIDFile -Force
        return $null
    }

    if ($master.Name -ne "nginx.exe" -or $master.CommandLine -notlike "*$nginxPrefix*") {
        throw "The project Nginx PID file points to an unrelated process (PID $pidText); refusing to signal it."
    }
    return $master
}

$projectNginxMaster = Get-ProjectNginxMaster
$port80Listener = Get-NetTCPConnection -LocalPort 80 -State Listen -ErrorAction SilentlyContinue |
    Select-Object -First 1
$nginxAlreadyRunning = $false
if ($port80Listener) {
    $listenerProcess = Get-CimInstance Win32_Process `
        -Filter "ProcessId = $($port80Listener.OwningProcess)" -ErrorAction SilentlyContinue
    if ($projectNginxMaster -and
        $listenerProcess.Name -eq "nginx.exe" -and
        $listenerProcess.ParentProcessId -eq $projectNginxMaster.ProcessId -and
        $listenerProcess.CommandLine -like "*$nginxPrefix*") {
        $nginxAlreadyRunning = $true
        Write-Host "Project Nginx is already running on port 80; reusing it."
    }
    else {
        $listenerProcess = Get-Process -Id $port80Listener.OwningProcess -ErrorAction SilentlyContinue
        $owner = if ($listenerProcess) {
            "$($listenerProcess.ProcessName) (PID $($listenerProcess.Id))"
        }
        else {
            "PID $($port80Listener.OwningProcess)"
        }
        throw "Port 80 is already used by $owner. Stop or reconfigure it, then rerun this script."
    }
}
elseif ($projectNginxMaster) {
    throw "Project Nginx master PID $($projectNginxMaster.ProcessId) is running but port 80 is not listening. Stop it with .\stop-nginx.ps1, then retry."
}

$nginxRuntimeDirectories = @(
    "logs",
    "logs\services",
    "temp\client_body_temp",
    "temp\proxy_temp",
    "temp\fastcgi_temp",
    "temp\uwsgi_temp",
    "temp\scgi_temp"
)
foreach ($directory in $nginxRuntimeDirectories) {
    New-Item -ItemType Directory -Path (Join-Path $nginxPrefix $directory) -Force | Out-Null
}
& $nginxExecutable -p $nginxPrefixArgument -c "nginx.conf" -t
if ($LASTEXITCODE -ne 0) {
    throw "Nginx configuration test failed."
}

Push-Location (Join-Path $root "fleet-service")
try {
    go run ./cmd/migrate up
    if ($LASTEXITCODE -ne 0) {
        throw "Fleet database migrations failed."
    }
}
finally {
    Pop-Location
}

function Start-DevWindow {
    param(
        [string]$ServiceId,
        [string]$Title,
        [string]$WorkingDirectory,
        [string]$Command
    )

    $windowCommand = "`$Host.UI.RawUI.WindowTitle = '$Title'; $Command; # RentGoDevService:$ServiceId"
    $process = Start-Process -FilePath "powershell.exe" `
        -WorkingDirectory $WorkingDirectory `
        -ArgumentList @("-NoExit", "-Command", $windowCommand) `
        -PassThru
    $pidFile = Join-Path $nginxPrefix "logs\services\$ServiceId.pid"
    Set-Content -Path $pidFile -Value $process.Id
}

function Test-DevEndpoint {
    param([string]$Url)

    try {
        $response = Invoke-WebRequest -Uri $Url -TimeoutSec 2 -UseBasicParsing
        return $response.StatusCode -eq 200
    }
    catch {
        return $false
    }
}

function Start-OrReuseDevService {
    param(
        [string]$ServiceId,
        [string]$Title,
        [string]$WorkingDirectory,
        [string]$Command,
        [int]$Port,
        [string]$HealthURL
    )

    $listener = Get-NetTCPConnection -LocalPort $Port -State Listen -ErrorAction SilentlyContinue |
        Select-Object -First 1
    if ($listener) {
        if (Test-DevEndpoint $HealthURL) {
            Write-Host "$Title is already healthy on port $Port; reusing it."
            return
        }
        $process = Get-Process -Id $listener.OwningProcess -ErrorAction SilentlyContinue
        $owner = if ($process) { $process.ProcessName } else { "PID $($listener.OwningProcess)" }
        throw "Port $Port is used by $owner, but $Title is not healthy."
    }

    Start-DevWindow $ServiceId $Title $WorkingDirectory $Command
    for ($attempt = 0; $attempt -lt 30; $attempt++) {
        if (Test-DevEndpoint $HealthURL) {
            Write-Host "$Title is healthy on port $Port."
            return
        }
        Start-Sleep -Seconds 1
    }
    throw "$Title did not become healthy on port $Port."
}

Start-OrReuseDevService "fleet" "RentGo Fleet API" (Join-Path $root "fleet-service") `
    "`$env:HTTP_ADDR=':8081'; go run ./cmd" 8081 "http://127.0.0.1:8081/health"
Start-OrReuseDevService "gateway" "RentGo Gateway" (Join-Path $root "gateway") `
    "`$env:PORT='3000'; `$env:FLEET_SERVICE_URL='http://api-fleet.test'; bun run dev" 3000 "http://127.0.0.1:3000/health"
Start-OrReuseDevService "frontend" "RentGo Admin Frontend" (Join-Path $root "admin-frontend") `
    "bun run dev -- --host 0.0.0.0 --port 5173" 5173 "http://127.0.0.1:5173/"
Start-Sleep -Seconds 2
if (-not $nginxAlreadyRunning) {
    $nginxArguments = "-p `"$nginxPrefixArgument`" -c nginx.conf"
    Start-Process -FilePath $nginxExecutable `
        -WorkingDirectory $nginxPrefix `
        -ArgumentList $nginxArguments | Out-Null
}
else {
    & $nginxExecutable -p $nginxPrefixArgument -c "nginx.conf" -s reload
    if ($LASTEXITCODE -ne 0) {
        throw "Could not reload the project Nginx configuration."
    }
}

$nginxReady = $false
for ($attempt = 0; $attempt -lt 10; $attempt++) {
    $projectNginxMaster = Get-ProjectNginxMaster
    $portReady = Test-NetConnection 127.0.0.1 -Port 80 -InformationLevel Quiet `
        -WarningAction SilentlyContinue -ErrorAction SilentlyContinue
    if ($projectNginxMaster -and $portReady) {
        $nginxReady = $true
        break
    }
    Start-Sleep -Seconds 1
}
if (-not $nginxReady) {
    throw "Nginx did not start listening on port 80. Check $nginxPrefix\logs\error.log."
}

Write-Host "Started or reused Fleet API, gateway, frontend, and Nginx."
Write-Host "Fleet API: http://api-fleet.test/api/v1"
Write-Host "Gateway:   http://api-gateway.test/api/v1"
Write-Host "Frontend:  http://rentgo.test"
Write-Host "Stop services with .\stop-dev.ps1 -Service all (or fleet, gateway, frontend, nginx)."
Write-Host "Nginx listens on port 80; application ports remain internal (Fleet 8081, gateway 3000, SvelteKit 5173)."
