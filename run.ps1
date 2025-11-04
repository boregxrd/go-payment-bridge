# Mambu Payments API - Run Script

Write-Host "=== Starting Mambu Payments API ===" -ForegroundColor Cyan
Write-Host ""

# Load environment variables from .env file
if (Test-Path ".env") {
    Write-Host "Loading environment variables from .env..." -ForegroundColor Yellow
    Get-Content .env | ForEach-Object {
        if ($_ -match '^([^=]+)=(.*)$' -and !$_.StartsWith('#')) {
            $name = $matches[1].Trim()
            $value = $matches[2].Trim()
            [Environment]::SetEnvironmentVariable($name, $value, "Process")
            Write-Host "  $name = $value" -ForegroundColor Gray
        }
    }
    Write-Host ""
} else {
    Write-Host "Warning: .env file not found. Using defaults." -ForegroundColor Yellow
    Write-Host ""
}

# Create required directories
$dataDir = "data"
$bankDir = "bank"

if (!(Test-Path $dataDir)) {
    New-Item -ItemType Directory -Path $dataDir | Out-Null
    Write-Host "Created directory: $dataDir" -ForegroundColor Green
}

if (!(Test-Path $bankDir)) {
    New-Item -ItemType Directory -Path $bankDir | Out-Null
    Write-Host "Created directory: $bankDir" -ForegroundColor Green
}

Write-Host ""
Write-Host "Starting server..." -ForegroundColor Green
Write-Host "Press Ctrl+C to stop" -ForegroundColor Yellow
Write-Host ""

# Run the application
go run cmd/server/main.go
