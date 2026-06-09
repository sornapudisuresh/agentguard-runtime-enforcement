param(
    [Parameter(Position = 0)]
    [ValidateSet("up", "down", "build", "rebuild", "logs", "ps", "health", "clean", "env")]
    [string]$Command = "up"
)

$ErrorActionPreference = "Stop"
$Root = Split-Path $PSScriptRoot -Parent
$EnvFile = Join-Path $Root ".env"
$EnvExample = Join-Path $Root ".env.example"
$ComposeFile = Join-Path $Root "docker-compose.yml"

function Ensure-Env {
    if (-not (Test-Path $EnvFile)) {
        Copy-Item $EnvExample $EnvFile
        Write-Host "Created .env from .env.example"
    }
}

switch ($Command) {
    "env" {
        Ensure-Env
    }
    "up" {
        Ensure-Env
        docker compose -f $ComposeFile up -d
    }
    "down" {
        docker compose -f $ComposeFile down
    }
    "build" {
        Ensure-Env
        docker compose -f $ComposeFile build
    }
    "rebuild" {
        Ensure-Env
        docker compose -f $ComposeFile build --no-cache
    }
    "logs" {
        docker compose -f $ComposeFile logs -f
    }
    "ps" {
        docker compose -f $ComposeFile ps
    }
    "health" {
        & (Join-Path $PSScriptRoot "health.ps1")
    }
    "clean" {
        docker compose -f $ComposeFile down -v
    }
}
