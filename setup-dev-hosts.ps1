$ErrorActionPreference = "Stop"
$identity = [Security.Principal.WindowsIdentity]::GetCurrent()
$principal = [Security.Principal.WindowsPrincipal]::new($identity)
if (-not $principal.IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)) {
    throw "Run this script from an elevated PowerShell window to update the Windows hosts file."
}

$hostsPath = Join-Path $env:SystemRoot "System32\drivers\etc\hosts"
$domains = @(
    "api-fleet.test",
    "api-fleets.test",
    "api-auth.test",
    "api-booking.test",
    "api-inventory.test",
    "api-payment.test",
    "api-pricing.test",
    "api-review.test",
    "api-search.test",
    "api-user.test",
    "api-gateway.test",
    "rentgo.test"
)
$lines = Get-Content -Path $hostsPath
foreach ($domain in $domains) {
    $exists = $false
    foreach ($line in $lines) {
        $entry = ($line -split "#", 2)[0].Trim()
        if ($entry -match "(^|\s)$([regex]::Escape($domain))(\s|$)") {
            $exists = $true
            break
        }
    }
    if (-not $exists) {
        Add-Content -Path $hostsPath -Value "127.0.0.1 $domain" -Encoding ASCII
        Write-Host "Added $domain"
    }
    else {
        Write-Host "Already configured: $domain"
    }
}

ipconfig /flushdns | Out-Null
Write-Host "Windows hosts entries are ready."
