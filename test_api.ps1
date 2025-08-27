# Blog System API Test Script
# Usage: .\test_api.ps1

Write-Host "=== Blog System API Test ===" -ForegroundColor Cyan

$BaseUrl = "http://localhost:8080"

# Test function
function Test-API {
    param(
        [string]$Method,
        [string]$Endpoint,
        [string]$Body = "",
        [string]$Description
    )
    
    Write-Host "`nTesting: $Description" -ForegroundColor Yellow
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
        
        Write-Host "Response: " -ForegroundColor Green -NoNewline
        $response | ConvertTo-Json -Depth 3 | Write-Host -ForegroundColor Green
        return $true
    } catch {
        Write-Host "Error: $($_.Exception.Message)" -ForegroundColor Red
        return $false
    }
}

# Wait for services to start
Write-Host "Waiting for services to start..." -ForegroundColor Yellow
Start-Sleep -Seconds 5

# Test user registration
$registerBody = @{
    username = "testuser"
    password = "123456"
    email = "test@example.com"
    nickname = "Test User"
} | ConvertTo-Json

Test-API -Method "POST" -Endpoint "/api/user/register" -Body $registerBody -Description "User Registration"

# Test user login
$loginBody = @{
    username = "testuser"
    password = "123456"
} | ConvertTo-Json

$loginResult = Test-API -Method "POST" -Endpoint "/api/user/login" -Body $loginBody -Description "User Login"

# Test create article
$articleBody = @{
    user_id = 1
    title = "Test Article"
    content = "This is a test article content for verifying blog system functionality."
    summary = ""
    tags = @("test", "debug")
} | ConvertTo-Json

Test-API -Method "POST" -Endpoint "/api/article" -Body $articleBody -Description "Create Article"

# Test get article list
Test-API -Method "GET" -Endpoint "/api/articles" -Description "Get Article List"

# Test get article detail
Test-API -Method "GET" -Endpoint "/api/article/1" -Description "Get Article Detail"

# Test create comment
$commentBody = @{
    article_id = 4
    user_id = 1
    content = "This is a test comment"
    parent_id = 0
} | ConvertTo-Json

Test-API -Method "POST" -Endpoint "/api/comment" -Body $commentBody -Description "Create Comment"

# Test get comment list
Test-API -Method "GET" -Endpoint "/api/article/4/comments" -Description "Get Article Comment List"

# Test get user info
Test-API -Method "GET" -Endpoint "/api/user/info?user_id=1" -Description "Get User Info"

Write-Host "`n=== API Test Completed ===" -ForegroundColor Cyan
Write-Host "If all tests are successful, the blog system is running normally!" -ForegroundColor Green
