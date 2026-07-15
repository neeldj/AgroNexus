# Start All Services - PowerShell Script
# This script starts all AgriSompo services in individual terminal windows

$projectRoot = $PSScriptRoot

# Define services with their paths and ports
$services = @(
    @{ Name = "Auth Service"; Path = "$projectRoot\backend\auth-service"; Command = "go run cmd/main.go"; Port = 8001 },
    @{ Name = "Customer/Underwriter Service"; Path = "$projectRoot\backend\customer-service"; Command = "go run cmd/main.go"; Port = 8004 },
    @{ Name = "Analytics Service"; Path = "$projectRoot\backend\analytics-service"; Command = "go run cmd/main.go"; Port = 8082 },
    @{ Name = "GIS Service"; Path = "$projectRoot\backend\gis-report-service"; Command = "go run cmd/main.go"; Port = 8083 },
    @{ Name = "Frontend"; Path = "$projectRoot\frontend"; Command = "npm run dev"; Port = 3000 }
)

Write-Host "========================================" -ForegroundColor Cyan
Write-Host "AgriSompo - Multi-Service Launcher" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan
Write-Host ""

foreach ($service in $services) {
    Write-Host "Starting: $($service.Name) (Port: $($service.Port))..." -ForegroundColor Green
    
    $psCommand = "Set-Location '$($service.Path)'; Write-Host 'Starting $($service.Name) on port $($service.Port)...' -ForegroundColor Cyan; Write-Host '========================================' -ForegroundColor Cyan; $($service.Command); Read-Host 'Press Enter to exit'"
    
    # Start in a new PowerShell window
    Start-Process powershell -ArgumentList "-NoExit", "-Command", $psCommand
    
    # Stagger startup to avoid conflicts
    Start-Sleep -Seconds 2
}

Write-Host ""
Write-Host "========================================" -ForegroundColor Cyan
Write-Host "All services started!" -ForegroundColor Green
Write-Host "========================================" -ForegroundColor Cyan
Write-Host ""
Write-Host "Service URLs:" -ForegroundColor Yellow
Write-Host "  Auth Service:               http://localhost:8001/health" -ForegroundColor White
Write-Host "  Customer/Underwriter API:   http://localhost:8004" -ForegroundColor White
Write-Host "  Analytics Service:          http://localhost:8082/health" -ForegroundColor White
Write-Host "  GIS Service:                http://localhost:8083/health" -ForegroundColor White
Write-Host "  Frontend:                   http://localhost:3000" -ForegroundColor White
Write-Host ""
Write-Host "Login Credentials:" -ForegroundColor Yellow
Write-Host "  Admin:       admin@test.com / admin123" -ForegroundColor White
Write-Host "  Underwriter: underwriter@test.com / admin123" -ForegroundColor White
Write-Host "  Customer:    customer@test.com / admin123" -ForegroundColor White
Write-Host "  Farmer:      farmer@test.com / farmer123" -ForegroundColor White
