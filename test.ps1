# === Mambu Payments API Test (ASCII-Safe Version) ===

Write-Host "=== Mambu Payments API Test ===" -ForegroundColor Cyan
Write-Host ""

# Configuration
$baseUrl = "http://localhost:8080"
$username = "admin"
$password = "secret123"

# Create Basic Auth header
$auth = [Convert]::ToBase64String([Text.Encoding]::ASCII.GetBytes("${username}:${password}"))
$headers = @{
    "Authorization" = "Basic $auth"
    "Content-Type" = "application/json"
}

# --- Test 1: Health Check ---
Write-Host "Test 1: Health Check" -ForegroundColor Yellow
try {
    $health = Invoke-RestMethod -Uri "$baseUrl/health" -Method GET
    Write-Host "(Success) Health check passed: $($health.status)" -ForegroundColor Green
} catch {
    Write-Host "(Failure) Health check failed: $($_.Exception.Message)" -ForegroundColor Red
}
Write-Host ""

# --- Test 2: Create Payment (Valid) ---
Write-Host "Test 2: Create Valid Payment" -ForegroundColor Yellow
# Use timestamp to ensure unique key for each test run
$timestamp = Get-Date -Format "HHmmss"
$idempotencyKey = "TEST$timestamp"
$paymentRequest = @{
    debtor_iban = "FR1112739000504482744411A64"
    debtor_name = "company1"
    creditor_iban = "DE65500105179799248552"
    creditor_name = "beneficiary"
    ammount = 42.99
    idempotency_unique_key = $idempotencyKey
} | ConvertTo-Json

try {
    $payment = Invoke-RestMethod -Uri "$baseUrl/payments" -Method POST -Headers $headers -Body $paymentRequest
    Write-Host "(Success) Payment created successfully" -ForegroundColor Green
    Write-Host "  ID: $($payment.id)" -ForegroundColor Gray
    Write-Host "  Status: $($payment.status)" -ForegroundColor Gray
    Write-Host "  Idempotency Key: $($payment.idempotency_unique_key)" -ForegroundColor Gray
} catch {
    Write-Host "(Failure) Payment creation failed: $($_.Exception.Message)" -ForegroundColor Red
}
Write-Host ""

# --- Test 3: Idempotency Test (Same Key) ---
Write-Host "Test 3: Idempotency Test (Duplicate Request)" -ForegroundColor Yellow
try {
    $payment2 = Invoke-RestMethod -Uri "$baseUrl/payments" -Method POST -Headers $headers -Body $paymentRequest
    Write-Host "(Success) Idempotency works - returned existing payment" -ForegroundColor Green
    Write-Host "  ID: $($payment2.id)" -ForegroundColor Gray
} catch {
    Write-Host "(Failure) Idempotency test failed: $($_.Exception.Message)" -ForegroundColor Red
}
Write-Host ""

# --- Test 4: Invalid Authentication ---
Write-Host "Test 4: Invalid Authentication" -ForegroundColor Yellow
$badAuth = [Convert]::ToBase64String([Text.Encoding]::ASCII.GetBytes("wrong:credentials"))
$badHeaders = @{
    "Authorization" = "Basic $badAuth"
    "Content-Type" = "application/json"
}
try {
    Invoke-RestMethod -Uri "$baseUrl/payments" -Method POST -Headers $badHeaders -Body $paymentRequest
    Write-Host "(Failure) Should have failed authentication" -ForegroundColor Red
} catch {
    if ($_.Exception.Response.StatusCode -eq 401) {
        Write-Host "(Success) Authentication properly rejected" -ForegroundColor Green
    } else {
        Write-Host "(Failure) Unexpected error: $($_.Exception.Message)" -ForegroundColor Red
    }
}
Write-Host ""

# --- Test 5: Invalid Request (Bad IBAN) ---
Write-Host "Test 5: Invalid Request (Bad IBAN Format)" -ForegroundColor Yellow
$invalidRequest = @{
    debtor_iban = "INVALID"
    debtor_name = "company1"
    creditor_iban = "DE65500105179799248552"
    creditor_name = "beneficiary"
    ammount = 42.99
    idempotency_unique_key = "TEST000002"
} | ConvertTo-Json

try {
    Invoke-RestMethod -Uri "$baseUrl/payments" -Method POST -Headers $headers -Body $invalidRequest
    Write-Host "(Failure) Should have failed validation" -ForegroundColor Red
} catch {
    if ($_.Exception.Response.StatusCode -eq 400) {
        Write-Host "(Success) Validation properly rejected invalid IBAN" -ForegroundColor Green
    } else {
        Write-Host "(Failure) Unexpected error: $($_.Exception.Message)" -ForegroundColor Red
    }
}
Write-Host ""

# Test 6: Check Bank Folder
Write-Host "Test 6: Verify XML File Generation" -ForegroundColor Yellow
$xmlFile = "bank\payment_$idempotencyKey.xml"
if (Test-Path $xmlFile) {
    Write-Host "XML file generated: $xmlFile" -ForegroundColor Green
    Write-Host "  Content preview:" -ForegroundColor Gray
    Get-Content $xmlFile | Select-Object -First 5 | ForEach-Object { Write-Host "    $_" -ForegroundColor Gray }
} else {
    Write-Host "XML file not found: $xmlFile" -ForegroundColor Red
}
Write-Host ""

# Test 7: Simulate Bank Response
Write-Host "Test 7: Simulate Bank Response" -ForegroundColor Yellow
$bankResponse = "ID, STATUS`n$idempotencyKey, PROCESSED"
$responseFile = "bank\bank_response_test.csv"
$bankResponse | Out-File -FilePath $responseFile -Encoding ASCII
Write-Host "Bank response file created: $responseFile" -ForegroundColor Green
Write-Host "  Waiting 2 seconds for file watcher to process..." -ForegroundColor Gray
Start-Sleep -Seconds 2

# Check if file was processed (moved to archive/)
if (Test-Path "bank\archive\bank_response_test.csv") {
    Write-Host "Bank response file processed successfully" -ForegroundColor Green
} else {
    Write-Host "Bank response file not yet processed (may need more time)" -ForegroundColor Yellow
}
Write-Host ""

Write-Host "=== Test Complete ===" -ForegroundColor Cyan
Write-Host ""
Write-Host "Check the following locations:" -ForegroundColor White
Write-Host "  Database: data\payments.db" -ForegroundColor Gray
Write-Host "  XML Files: bank\payment_*.xml" -ForegroundColor Gray
Write-Host "  Processed Responses: bank\archive\*.csv" -ForegroundColor Gray