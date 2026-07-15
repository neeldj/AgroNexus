# ============================================================================
# Database Initialization Script
# ============================================================================
# Initializes the SQLite database, applies all migrations, and seeds test data
# Usage: powershell -ExecutionPolicy Bypass -File database/init.ps1
# This script loads DB_PATH from .env file or accepts it as a parameter

param(
    [string]$DBPath = "",
    [switch]$Clean = $false,
    [switch]$Verbose = $false
)

function Write-Color([string]$message, [string]$color = "Green") {
    Write-Host $message -ForegroundColor $color
}

function Write-ErrorMsg([string]$message) {
    Write-Host "[ERROR] $message" -ForegroundColor Red
}

function Write-InfoMsg([string]$message) {
    Write-Host "[INFO] $message" -ForegroundColor Cyan
}

Write-Color "============================================================================" "Cyan"
Write-Color "Agricultural Insurance GIS Platform - Database Initialization" "Cyan"
Write-Color "============================================================================" "Cyan"

# Load .env file if it exists
$envPath = ".env"
if (Test-Path $envPath) {
    Write-InfoMsg "Loading environment variables from .env..."
    $envContent = Get-Content $envPath -Raw
    $envContent -split '\n' | ForEach-Object {
        $line = $_.Trim()
        if ($line -and -not $line.StartsWith("#")) {
            $parts = $line -split "=", 2
            if ($parts.Count -eq 2) {
                $key = $parts[0].Trim()
                $value = $parts[1].Trim()
                [Environment]::SetEnvironmentVariable($key, $value)
            }
        }
    }
    Write-Color "[OK] Environment variables loaded" "Green"
}

# Determine database path
if (-not $DBPath) {
    $DBPath = [Environment]::GetEnvironmentVariable("DB_PATH")
    if (-not $DBPath) {
        $DBPath = "agri-insurance.db"
    }
}

# If path is relative, make it relative to current location
if (-not [System.IO.Path]::IsPathRooted($DBPath)) {
    $DBPath = Join-Path (Get-Location) $DBPath
}

# Convert to absolute path
$DBPath = (Resolve-Path -Path $DBPath -ErrorAction SilentlyContinue).Path
if (-not $DBPath) {
    $DBPath = Join-Path (Get-Location) "agri-insurance.db"
}

Write-InfoMsg "Database path: $DBPath"

# Clean existing database if requested
if ($Clean -and (Test-Path $DBPath)) {
    Write-Color "Removing existing database..." "Yellow"
    Remove-Item $DBPath -Force
    Write-Color "[OK] Existing database removed" "Green"
}

# Create database file if it doesn't exist
if (-not (Test-Path $DBPath)) {
    Write-InfoMsg "Creating new database file..."
    $null = New-Item -Path $DBPath -ItemType File
    Write-Color "[OK] Database file created" "Green"
}

# Check if sqlite3 is available
Write-InfoMsg "Checking for sqlite3 command..."
$sqliteCmd = Get-Command sqlite3 -ErrorAction SilentlyContinue
if (-not $sqliteCmd) {
    Write-ErrorMsg "sqlite3 command not found. Please install SQLite3."
    Write-Color "Download from: https://www.sqlite.org/download.html" "Yellow"
    exit 1
}
Write-Color "[OK] sqlite3 found" "Green"

# Apply migrations in sequence
$migrations = @(
    "001_create_users.sql",
    "002_create_otps.sql",
    "003_create_refresh_tokens.sql",
    "004_create_farmers.sql",
    "005_create_land_plots.sql",
    "006_create_policies.sql",
    "007_create_reports.sql",
    "008_add_coordinates_to_land_plots.sql",
    "009_populate_coordinates.sql",
    "010_customer_module_schema.sql"
)

$migrationDir = "database\migrations"
Write-InfoMsg "Applying migrations from $migrationDir..."

foreach ($migration in $migrations) {
    $migrationPath = Join-Path $migrationDir $migration
    
    if (-not (Test-Path $migrationPath)) {
        Write-ErrorMsg "Migration not found: $migrationPath"
        exit 1
    }
    
    Write-InfoMsg "Applying: $migration"
    
    try {
        $sqlContent = Get-Content $migrationPath -Raw
        # Execute the SQL file
        & sqlite3 $DBPath ".read $migrationPath" 2>&1 | ForEach-Object {
            if ($Verbose) {
                Write-Host "  $_"
            }
        }
        Write-Color "  [OK] $migration applied" "Green"
    }
    catch {
        Write-ErrorMsg "Failed to apply $migration : $_"
        exit 1
    }
}

Write-Color "[OK] All migrations applied successfully" "Green"

# Load seed data for demo users and sample GIS data
$seedDir = Join-Path $PSScriptRoot "database\seeds"
$seedFiles = @("test_data.sql", "pune_extended_data.sql", "customer_module_seed.sql")

foreach ($seedFile in $seedFiles) {
    $seedPath = Join-Path $seedDir $seedFile
    if (Test-Path $seedPath) {
        Write-InfoMsg "Loading seed data from $seedPath..."
        try {
            $formattedPath = $seedPath.Replace('\', '/')
            & sqlite3 $DBPath ".read '$formattedPath'" 2>&1 | ForEach-Object {
                if ($Verbose) {
                    Write-Host "  $_"
                }
            }
            Write-Color "  [OK] $seedFile loaded successfully" "Green"
        }
        catch {
            Write-ErrorMsg "Failed to load $seedFile : $_"
            exit 1
        }
    } else {
        Write-InfoMsg "Seed file not found, skipping: $seedFile"
    }
}

# Verify database health
Write-InfoMsg "Verifying database..."
try {
    # Check user count
    $userCount = & sqlite3 $DBPath "SELECT COUNT(*) FROM users" 2>&1
    Write-Color "  Users: $userCount" "Green"
    
    # Check farmer count
    $farmerCount = & sqlite3 $DBPath "SELECT COUNT(*) FROM farmers" 2>&1
    Write-Color "  Farmers: $farmerCount" "Green"
    
    # Check land plot count
    $plotCount = & sqlite3 $DBPath "SELECT COUNT(*) FROM land_plots" 2>&1
    Write-Color "  Land Plots: $plotCount" "Green"
    
    # Check policy count
    $policyCount = & sqlite3 $DBPath "SELECT COUNT(*) FROM policies" 2>&1
    Write-Color "  Policies: $policyCount" "Green"
    
    # Check admin user
    $adminUser = & sqlite3 $DBPath "SELECT email FROM users WHERE role='admin' LIMIT 1" 2>&1
    Write-Color "  Admin User: $adminUser" "Green"
}
catch {
    Write-ErrorMsg "Database verification failed: $_"
    exit 1
}

Write-Color "`n============================================================================" "Cyan"
Write-Color "Database initialization complete!" "Green"
Write-Color "============================================================================" "Cyan"
Write-Color "`nTest Credentials:" "Yellow"
Write-Color "  Admin: admin@test.com / admin123" "White"
Write-Color "  Underwriter: underwriter@test.com / admin123" "White"
Write-Color "  Customer: customer@test.com / admin123" "White"
Write-Color "  Farmer: farmer@test.com / farmer123" "White"
Write-Color "`nDatabase Location: $DBPath" "Yellow"

# Display summary
Write-Color "`nDatabase Summary:" "Cyan"
Write-Color "  * 1 admin user" "White"
Write-Color "  * 15 farmers in Pune district (Hinjewadi, Kharadi, Marunji, Maan, Jambhe, etc.)" "White"
Write-Color "  * 30 land plots near Pune city (centered around TCS Circle 18.5814N, 73.6897E)" "White"
Write-Color "  * 45 insurance policies with various statuses" "White"
Write-Color "  * Ready for microservice testing" "White"

exit 0
