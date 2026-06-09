$ErrorActionPreference = "Stop"

$services = @("postgres", "opa", "temporal", "temporal-ui", "backend", "frontend")
$composeFile = Join-Path $PSScriptRoot "..\docker-compose.yml"

Write-Host "Waiting for services to become healthy..."

foreach ($service in $services) {
    Write-Host ("  {0,-14}" -f "${service}:") -NoNewline

    $timeout = 180
    $healthy = $false

    while ($timeout -gt 0) {
        $raw = docker compose -f $composeFile ps --format json $service 2>$null
        if ($raw -match '"Health"\s*:\s*"healthy"') {
            Write-Host "healthy"
            $healthy = $true
            break
        }
        Start-Sleep -Seconds 2
        $timeout -= 2
    }

    if (-not $healthy) {
        Write-Host "timeout"
        exit 1
    }
}

Write-Host "All services are healthy."
