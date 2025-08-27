# 博客系统项目结构测试脚本
Write-Host "=== Blog System Code Structure Test ===" -ForegroundColor Green

# 检查必要的目录是否存在
$dirs = @(
    "api/user",
    "api/blog", 
    "internal/user",
    "internal/blog",
    "internal/gateway",
    "sql"
)

Write-Host "`nChecking directory structure:" -ForegroundColor Yellow
foreach ($dir in $dirs) {
    if (Test-Path $dir) {
        Write-Host "✅ $dir directory exists" -ForegroundColor Green
    } else {
        Write-Host "❌ $dir directory missing" -ForegroundColor Red
    }
}

# 检查关键文件是否存在
$files = @(
    "go.mod",
    "internal/user/user.go",
    "internal/blog/blog.go", 
    "internal/gateway/gateway.go",
    "sql/init.sql",
    "README.md"
)

Write-Host "`nChecking key files:" -ForegroundColor Yellow
foreach ($file in $files) {
    if (Test-Path $file) {
        Write-Host "✅ $file file exists" -ForegroundColor Green
    } else {
        Write-Host "❌ $file file missing" -ForegroundColor Red
    }
}

# 检查配置文件
$configFiles = @(
    "internal/user/etc/user.yaml",
    "internal/blog/etc/blog.yaml",
    "internal/gateway/etc/gateway.yaml"
)

Write-Host "`nChecking config files:" -ForegroundColor Yellow
foreach ($file in $configFiles) {
    if (Test-Path $file) {
        Write-Host "✅ $file config file exists" -ForegroundColor Green
    } else {
        Write-Host "❌ $file config file missing" -ForegroundColor Red
    }
}

# 检查Go模块
Write-Host "`nChecking Go module:" -ForegroundColor Yellow
if (Test-Path "go.mod") {
    Write-Host "✅ go.mod file exists" -ForegroundColor Green
    $goModContent = Get-Content "go.mod" | Select-Object -First 5
    Write-Host "Module content preview:" -ForegroundColor Cyan
    $goModContent | ForEach-Object { Write-Host "  $_" -ForegroundColor Gray }
} else {
    Write-Host "❌ go.mod file missing" -ForegroundColor Red
}

# 检查protobuf文件
Write-Host "`nChecking Protobuf definitions:" -ForegroundColor Yellow
$protoFiles = @(
    "api/user/user.proto",
    "api/blog/blog.proto"
)

foreach ($file in $protoFiles) {
    if (Test-Path $file) {
        Write-Host "✅ $file file exists" -ForegroundColor Green
    } else {
        Write-Host "❌ $file file missing" -ForegroundColor Red
    }
}

Write-Host "`n=== Test completed ===" -ForegroundColor Green
Write-Host "`nNote: Compilation errors will occur due to missing dependencies." -ForegroundColor Yellow
Write-Host "Need to run 'go mod tidy' to install dependencies first." -ForegroundColor Yellow
