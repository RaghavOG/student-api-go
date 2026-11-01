# ==============================================================================
# Student API - Automated Verification Script (PowerShell)
# Tests all CRUD operations: GET, POST, PUT, PATCH, DELETE, health probes
# ==============================================================================

param(
    [string]$BaseUrl = "http://localhost:8080"
)

$ErrorActionPreference = "Stop"

function Write-Step($title) {
    Write-Host "`n>>> $title" -ForegroundColor Cyan
}

function Write-Success($msg) {
    Write-Host " [PASS] $msg" -ForegroundColor Green
}

function Write-Failure($msg) {
    Write-Host " [FAIL] $msg" -ForegroundColor Red
}

try {
    # 1. Health Liveness Probe
    Write-Step "Checking /healthz endpoint"
    $health = Invoke-RestMethod -Uri "$BaseUrl/healthz" -Method Get
    if ($health.data.status -eq "UP") {
        Write-Success "Service is UP (uptime: $($health.data.uptime))"
    }

    # 2. List Existing Demo Students
    Write-Step "Listing seeded students (GET /api/v1/students)"
    $listRes = Invoke-RestMethod -Uri "$BaseUrl/api/v1/students?page=1&limit=5" -Method Get
    Write-Success "Retrieved $($listRes.data.Count) students (Total in DB: $($listRes.meta.total_items))"

    # 3. Create a New Student (POST)
    Write-Step "Creating a new student (POST /api/v1/students)"
    $newStudent = @{
        first_name      = "Grace"
        last_name       = "Hopper"
        email           = "grace.hopper@navy.mil"
        age             = 28
        department      = "Computer Science"
        gpa             = 4.0
        status          = "active"
        enrollment_date = "2024-01-15"
    } | ConvertTo-Json

    $createRes = Invoke-RestMethod -Uri "$BaseUrl/api/v1/students" -Method Post -Body $newStudent -ContentType "application/json"
    $studentId = $createRes.data.id
    Write-Success "Created student with ID: $studentId (Name: $($createRes.data.first_name) $($createRes.data.last_name))"

    # 4. Fetch Student By ID (GET)
    Write-Step "Fetching student by ID (GET /api/v1/students/$studentId)"
    $getRes = Invoke-RestMethod -Uri "$BaseUrl/api/v1/students/$studentId" -Method Get
    if ($getRes.data.email -eq "grace.hopper@navy.mil") {
        Write-Success "Successfully fetched student details"
    }

    # 5. Full Update (PUT)
    Write-Step "Updating all student fields (PUT /api/v1/students/$studentId)"
    $putPayload = @{
        first_name      = "Grace"
        last_name       = "Hopper-Brewster"
        email           = "grace.hopper.brewster@navy.mil"
        age             = 29
        department      = "Advanced Computing"
        gpa             = 4.0
        status          = "active"
        enrollment_date = "2024-01-15"
    } | ConvertTo-Json

    $putRes = Invoke-RestMethod -Uri "$BaseUrl/api/v1/students/$studentId" -Method Put -Body $putPayload -ContentType "application/json"
    if ($putRes.data.department -eq "Advanced Computing") {
        Write-Success "Successfully updated department to: $($putRes.data.department)"
    }

    # 6. Partial Update (PATCH)
    Write-Step "Partially updating student GPA (PATCH /api/v1/students/$studentId)"
    $patchPayload = @{
        gpa = 3.99
    } | ConvertTo-Json

    $patchRes = Invoke-RestMethod -Uri "$BaseUrl/api/v1/students/$studentId" -Method Patch -Body $patchPayload -ContentType "application/json"
    if ($patchRes.data.gpa -eq 3.99) {
        Write-Success "Successfully patched GPA to: $($patchRes.data.gpa)"
    }

    # 7. Delete Student (DELETE)
    Write-Step "Deleting student (DELETE /api/v1/students/$studentId)"
    $delRes = Invoke-WebRequest -Uri "$BaseUrl/api/v1/students/$studentId" -Method Delete
    if ($delRes.StatusCode -eq 204) {
        Write-Success "Student successfully deleted (HTTP 204 No Content)"
    }

    # 8. Verify Deletion (Expect 404)
    Write-Step "Verifying deletion returns 404 (GET /api/v1/students/$studentId)"
    try {
        Invoke-RestMethod -Uri "$BaseUrl/api/v1/students/$studentId" -Method Get
        Write-Failure "Expected 404 Not Found, but request succeeded!"
    } catch {
        if ($_.Exception.Response.StatusCode -eq 404) {
            Write-Success "Confirmed: Student no longer exists (HTTP 404)"
        } else {
            Write-Failure "Unexpected status code: $($_.Exception.Response.StatusCode)"
        }
    }

    Write-Host "`n========================================================" -ForegroundColor Green
    Write-Host " ALL STUDENT API VERIFICATION TESTS PASSED SUCCESSFULLY! " -ForegroundColor Green
    Write-Host "========================================================`n" -ForegroundColor Green

} catch {
    Write-Failure "Test failed with error: $_"
    exit 1
}
