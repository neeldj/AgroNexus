param(
    [switch]$Stop,
    [switch]$UseSSL
)

$projectRoot = Split-Path $PSScriptRoot -Parent
$nginxRoot = Join-Path $projectRoot 'nginx'
$confPath = Join-Path $nginxRoot 'nginx.conf'
$envFile = Join-Path $projectRoot '.env'

if (-not (Test-Path $nginxRoot)) {
    Write-Host 'Nginx directory not found.' -ForegroundColor Red
    exit 1
}

if (-not (Test-Path (Join-Path $nginxRoot 'logs'))) {
    New-Item -ItemType Directory -Path (Join-Path $nginxRoot 'logs') -Force | Out-Null
}

# ------------------------------------------------------------------
# Load configuration from .env
# ------------------------------------------------------------------
$envConfig = @{}
if (Test-Path $envFile) {
    Get-Content $envFile | ForEach-Object {
        if ($_ -match '^\s*([^#=]+)=(.+)\s*$') {
            $envConfig[$matches[1].Trim()] = $matches[2].Trim()
        }
    }
}

$httpPort = if ($envConfig.ContainsKey('NGINX_HTTP_PORT')) { $envConfig['NGINX_HTTP_PORT'] } else { '80' }
$httpsPort = if ($envConfig.ContainsKey('NGINX_HTTPS_PORT')) { $envConfig['NGINX_HTTPS_PORT'] } else { '443' }
$serverName = if ($envConfig.ContainsKey('NGINX_SERVER_NAME')) { $envConfig['NGINX_SERVER_NAME'] } else { 'localhost' }
$sslCertPath = if ($envConfig.ContainsKey('SSL_CERTIFICATE_PATH')) { $envConfig['SSL_CERTIFICATE_PATH'] } else { '' }
$sslKeyPath = if ($envConfig.ContainsKey('SSL_CERTIFICATE_KEY_PATH')) { $envConfig['SSL_CERTIFICATE_KEY_PATH'] } else { '' }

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

# ------------------------------------------------------------------
# Clean stale processed configs from previous runs
# ------------------------------------------------------------------
$staleConfigs = @(
    (Join-Path $nginxRoot 'conf.d\agronexus-https.conf'),
    (Join-Path $nginxRoot 'conf.d\agronexus-http-redirect.conf')
)
foreach ($stale in $staleConfigs) {
    if (Test-Path $stale) {
        Remove-Item $stale -Force
        Write-Host "[CLEAN] Removed stale config: $stale" -ForegroundColor DarkYellow
    }
}

# ------------------------------------------------------------------
# Validate SSL certificates
# ------------------------------------------------------------------
$hasValidCerts = $false
if ($UseSSL -and $sslCertPath -and $sslKeyPath) {
    $absCertPath = [System.IO.Path]::GetFullPath((Join-Path $projectRoot $sslCertPath))
    $absKeyPath = [System.IO.Path]::GetFullPath((Join-Path $projectRoot $sslKeyPath))
    if ((Test-Path $absCertPath) -and (Test-Path $absKeyPath)) {
        $hasValidCerts = $true
    } else {
        Write-Host "WARNING: SSL certificates not found at:" -ForegroundColor Yellow
        Write-Host "  Cert: $absCertPath" -ForegroundColor Yellow
        Write-Host "  Key:  $absKeyPath" -ForegroundColor Yellow
        Write-Host "Falling back to HTTP-only mode." -ForegroundColor Yellow
    }
}

# ------------------------------------------------------------------
# Process templates
# ------------------------------------------------------------------
if ($hasValidCerts) {
    # Process HTTPS config template (.template → .conf)
    $httpsTemplate = Join-Path $nginxRoot 'conf.d\agronexus-https.conf.template'
    $httpsConfig = Join-Path $nginxRoot 'conf.d\agronexus-https.conf'
    if (Test-Path $httpsTemplate) {
        $content = Get-Content $httpsTemplate -Raw
        $content = $content -replace '\$\{NGINX_HTTPS_PORT\}', $httpsPort
        $content = $content -replace '\$\{NGINX_SERVER_NAME\}', $serverName
        $content = $content -replace '\$\{SSL_CERTIFICATE_PATH\}', $sslCertPath
        $content = $content -replace '\$\{SSL_CERTIFICATE_KEY_PATH\}', $sslKeyPath
        Set-Content -Path $httpsConfig -Value $content -NoNewline
        Write-Host "[OK] HTTPS config: $httpsConfig (port $httpsPort)" -ForegroundColor Green
    }

    # Process HTTP→HTTPS redirect template (.template → .conf)
    $redirectTemplate = Join-Path $nginxRoot 'conf.d\agronexus-http-redirect.conf.template'
    $redirectConfig = Join-Path $nginxRoot 'conf.d\agronexus-http-redirect.conf'
    if (Test-Path $redirectTemplate) {
        $content = Get-Content $redirectTemplate -Raw
        $content = $content -replace '\$\{NGINX_HTTP_PORT\}', $httpPort
        $content = $content -replace '\$\{NGINX_SERVER_NAME\}', $serverName
        Set-Content -Path $redirectConfig -Value $content -NoNewline
        Write-Host "[OK] HTTP redirect config: $redirectConfig (port $httpPort → $httpsPort)" -ForegroundColor Green
    }
}

& $nginxCommand.Source -c $confPath -p $nginxRoot
Write-Host "Nginx started on http://localhost:$httpPort/" -ForegroundColor Green
if ($hasValidCerts) {
    Write-Host "Nginx started on https://localhost:$httpsPort/ (SSL)" -ForegroundColor Green
}
