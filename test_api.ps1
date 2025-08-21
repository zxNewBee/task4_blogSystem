# 测试用户注册和登录API
Write-Host "测试用户认证API..." -ForegroundColor Green

# 测试用户注册
Write-Host "`n1. 测试用户注册..." -ForegroundColor Yellow
$registerBody = @{
    username = "testuser"
    password = "123456"
    email = "test@example.com"
} | ConvertTo-Json

try {
    $registerResponse = Invoke-RestMethod -Uri "http://localhost:8080/api/register" -Method POST -ContentType "application/json" -Body $registerBody
    Write-Host "注册成功: $($registerResponse.message)" -ForegroundColor Green
} catch {
    Write-Host "注册失败: $($_.Exception.Message)" -ForegroundColor Red
}

# 测试用户登录
Write-Host "`n2. 测试用户登录..." -ForegroundColor Yellow
$loginBody = @{
    username = "testuser"
    password = "123456"
} | ConvertTo-Json

try {
    $loginResponse = Invoke-RestMethod -Uri "http://localhost:8080/api/login" -Method POST -ContentType "application/json" -Body $loginBody
    Write-Host "登录成功: $($loginResponse.message)" -ForegroundColor Green
    Write-Host "Token: $($loginResponse.token)" -ForegroundColor Cyan
    
    # 保存token用于后续测试
    $token = $loginResponse.token
} catch {
    Write-Host "登录失败: $($_.Exception.Message)" -ForegroundColor Red
    exit
}

# 测试获取用户信息
Write-Host "`n3. 测试获取用户信息..." -ForegroundColor Yellow
try {
    $headers = @{
        "Authorization" = "Bearer $token"
    }
    $profileResponse = Invoke-RestMethod -Uri "http://localhost:8080/api/profile" -Method GET -Headers $headers
    Write-Host "获取用户信息成功:" -ForegroundColor Green
    Write-Host "  ID: $($profileResponse.id)" -ForegroundColor White
    Write-Host "  用户名: $($profileResponse.username)" -ForegroundColor White
    Write-Host "  邮箱: $($profileResponse.email)" -ForegroundColor White
} catch {
    Write-Host "获取用户信息失败: $($_.Exception.Message)" -ForegroundColor Red
}

Write-Host "`n测试完成!" -ForegroundColor Green
