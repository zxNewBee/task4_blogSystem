# Blog System Debug Test Script
# Usage: .\debug_test.ps1

Write-Host "=== Blog System Debug Test ===" -ForegroundColor Cyan

$BaseUrl = "http://localhost:8080"

# Test function with detailed error information
function Test-API-Debug {
    param(
        [string]$Method,
        [string]$Endpoint,
        [string]$Body = "",
        [string]$Description
    )
    
    Write-Host "`n=== Testing: $Description ===" -ForegroundColor Yellow
    Write-Host "Request: $Method $BaseUrl$Endpoint" -ForegroundColor Gray
    
    try {
        $headers = @{
            "Content-Type" = "application/json"
        }
        
        if ($Method -eq "GET") {
            $response = Invoke-RestMethod -Uri "$BaseUrl$Endpoint" -Method $Method -Headers $headers
        } else {
            $response = Invoke-RestMethod -Uri "$BaseUrl$Endpoint" -Method $Method -Headers $headers -Body $Body
        }
        
        Write-Host "✅ SUCCESS" -ForegroundColor Green
        Write-Host "Response: " -ForegroundColor Green -NoNewline
        $response | ConvertTo-Json -Depth 3 | Write-Host -ForegroundColor Green
        return $true
    } catch {
        Write-Host "❌ ERROR" -ForegroundColor Red
        Write-Host "Error Type: $($_.Exception.GetType().Name)" -ForegroundColor Red
        Write-Host "Error Message: $($_.Exception.Message)" -ForegroundColor Red
        
        if ($_.Exception.Response) {
            $statusCode = $_.Exception.Response.StatusCode
            Write-Host "Status Code: $statusCode" -ForegroundColor Red
            
            try {
                $errorStream = $_.Exception.Response.GetResponseStream()
                $reader = New-Object System.IO.StreamReader($errorStream)
                $errorBody = $reader.ReadToEnd()
                Write-Host "Error Body: $errorBody" -ForegroundColor Red
            } catch {
                Write-Host "Could not read error body" -ForegroundColor Red
            }
        }
        return $false
    }
}

# Wait for services to start
Write-Host "Waiting for services to start..." -ForegroundColor Yellow
Start-Sleep -Seconds 3

# Test 1: User Login (should work)
$loginBody = @{
    username = "testuser"
    password = "123456"
} | ConvertTo-Json

$loginResult = Test-API-Debug -Method "POST" -Endpoint "/api/user/login" -Body $loginBody -Description "User Login"

# Test 2: Get User Info (should work)
Test-API-Debug -Method "GET" -Endpoint "/api/user/info?user_id=1" -Description "Get User Info"

# Test 3: Create Article (debug 500 error)
$articleBody = @{
    user_id = 1
    title = "Debug Test Article"
    content = "This is a debug test article to identify the 500 error issue."
} | ConvertTo-Json

Test-API-Debug -Method "POST" -Endpoint "/api/article" -Body $articleBody -Description "Create Article"

# Test 4: Get Article List (debug 500 error)
Test-API-Debug -Method "GET" -Endpoint "/api/articles" -Description "Get Article List"

# Test 5: Get Article Detail (debug 400 error)
Test-API-Debug -Method "GET" -Endpoint "/api/article/1" -Description "Get Article Detail"

# Test 6: Create Comment (debug 500 error)
$commentBody = @{
    article_id = 1
    user_id = 1
    content = "This is a debug test comment."
} | ConvertTo-Json

Test-API-Debug -Method "POST" -Endpoint "/api/comment" -Body $commentBody -Description "Create Comment"

# Test 7: Get Comment List (debug 400 error)
Test-API-Debug -Method "GET" -Endpoint "/api/article/1/comments" -Description "Get Article Comment List"

Write-Host "`n=== Debug Test Completed ===" -ForegroundColor Cyan
