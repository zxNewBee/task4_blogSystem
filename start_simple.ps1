# Simple Blog System Startup Script

param(
    [Parameter(Position=0)]
    [ValidateSet("start", "stop", "status")]
    [string]$Action = "start"
)

$Services = @(
    @{
        Name = "user-service"
        Path = "internal\user\user.exe"
        Config = "internal\user\etc\user.yaml"
        Port = 8081
    },
    @{
        Name = "blog-service"
        Path = "internal\blog\blog.exe"
        Config = "internal\blog\etc\blog.yaml"
        Port = 8082
    },
    @{
        Name = "gateway-service"
        Path = "internal\gateway\gateway.exe"
        Config = "internal\gateway\etc\gateway.yaml"
        Port = 8080
    }
)

function Start-Service {
    param($Service)
    
    Write-Host "Starting $($Service.Name)..." -ForegroundColor Green
    
    if (Test-Path $Service.Path) {
        Start-Process -FilePath $Service.Path -ArgumentList "-f", $Service.Config -WindowStyle Hidden
        Start-Sleep -Seconds 2
        Write-Host "$($Service.Name) started successfully!" -ForegroundColor Green
    } else {
        Write-Host "$($Service.Name) executable not found: $($Service.Path)" -ForegroundColor Red
    }
}

function Stop-Service {
    param($Service)
    
    Write-Host "Stopping $($Service.Name)..." -ForegroundColor Yellow
    
    $processes = Get-Process | Where-Object { 
        $_.ProcessName -like "*user*" -or 
        $_.ProcessName -like "*blog*" -or 
        $_.ProcessName -like "*gateway*"
    }
    
    foreach ($process in $processes) {
        try {
            $process.Kill()
            Write-Host "Stopped process: $($process.ProcessName) (PID: $($process.Id))" -ForegroundColor Yellow
        } catch {
            Write-Host "Failed to stop process: $($process.ProcessName)" -ForegroundColor Red
        }
    }
}

function Get-ServiceStatus {
    Write-Host "=== Service Status ===" -ForegroundColor Cyan
    
    foreach ($Service in $Services) {
        $processes = Get-Process | Where-Object { 
            $_.ProcessName -like "*$($Service.Name.Split('-')[0])*"
        }
        
        if ($processes) {
            Write-Host "$($Service.Name): Running" -ForegroundColor Green
        } else {
            Write-Host "$($Service.Name): Not running" -ForegroundColor Red
        }
    }
    
    Write-Host "=== Port Status ===" -ForegroundColor Cyan
    foreach ($Service in $Services) {
        $port = Get-NetTCPConnection -LocalPort $Service.Port -ErrorAction SilentlyContinue
        if ($port) {
            Write-Host "Port $($Service.Port): Listening" -ForegroundColor Green
        } else {
            Write-Host "Port $($Service.Port): Not listening" -ForegroundColor Red
        }
    }
}

# Main logic
switch ($Action.ToLower()) {
    "start" {
        Write-Host "=== Starting Blog System Services ===" -ForegroundColor Cyan
        
        # Check dependencies
        Write-Host "Checking dependencies..." -ForegroundColor Yellow
        $etcdRunning = Get-NetTCPConnection -LocalPort 2379 -ErrorAction SilentlyContinue
        if (-not $etcdRunning) {
            Write-Host "Warning: ETCD service not running" -ForegroundColor Red
        }
        
        $mysqlRunning = Get-NetTCPConnection -LocalPort 3306 -ErrorAction SilentlyContinue
        if (-not $mysqlRunning) {
            Write-Host "Warning: MySQL service not running" -ForegroundColor Red
        }
        
        $redisRunning = Get-NetTCPConnection -LocalPort 6379 -ErrorAction SilentlyContinue
        if (-not $redisRunning) {
            Write-Host "Warning: Redis service not running" -ForegroundColor Red
        }
        
        # Start services
        foreach ($Service in $Services) {
            Start-Service $Service
            Start-Sleep -Seconds 1
        }
        
        Write-Host "All services started!" -ForegroundColor Green
        Write-Host "Gateway: http://localhost:8080" -ForegroundColor Cyan
        Write-Host "User Service: http://localhost:8081" -ForegroundColor Cyan
        Write-Host "Blog Service: http://localhost:8082" -ForegroundColor Cyan
    }
    
    "stop" {
        Write-Host "=== Stopping Blog System Services ===" -ForegroundColor Cyan
        foreach ($Service in $Services) {
            Stop-Service $Service
        }
        Write-Host "All services stopped!" -ForegroundColor Green
    }
    
    "status" {
        Get-ServiceStatus
    }
}

Write-Host "Script completed!" -ForegroundColor Cyan
