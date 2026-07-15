param([switch]$Stop)

$projectRoot = Split-Path $PSScriptRoot -Parent
$nginxRoot = Join-Path $projectRoot 'nginx'
$confPath = Join-Path $nginxRoot 'nginx.conf'

if (-not (Test-Path $nginxRoot)) {
    Write-Host 'Nginx directory not found.' -ForegroundColor Red
    exit 1
}

if (-not (Test-Path (Join-Path $nginxRoot 'logs'))) {
    New-Item -ItemType Directory -Path (Join-Path $nginxRoot 'logs') -Force | Out-Null
}

$nginxCommand = Get-Command nginx -ErrorAction SilentlyContinue
if (-not $nginxCommand) {
    Write-Host 'Nginx executable was not found on PATH. Install Nginx and try again.' -ForegroundColor Yellow
    exit 1
}

if ($Stop) {
    & $nginxCommand.Source -c $confPath -p $nginxRoot -s stop
    Write-Host 'Nginx stopped.' -ForegroundColor Green
    exit 0
}

& $nginxCommand.Source -c $confPath -p $nginxRoot
Write-Host 'Nginx started on http://localhost/' -ForegroundColor Green
