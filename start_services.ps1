# Blog System Service Management Script
# Usage: .\start_services.ps1 [start|stop|restart|status|logs]

param(
    [Parameter(Position=0)]
    [ValidateSet("start", "stop", "restart", "status", "logs")]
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
        $process = Start-Process -FilePath $Service.Path -ArgumentList "-f", $Service.Config -PassThru -WindowStyle Hidden
        Start-Sleep -Seconds 2
        
        if ($process.HasExited) {
            Write-Host "$($Service.Name) failed to start!" -ForegroundColor Red
        } else {
            Write-Host "$($Service.Name) started successfully (PID: $($process.Id))" -ForegroundColor Green
        }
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
    Write-Host "`n=== Service Status ===" -ForegroundColor Cyan
    
    foreach ($Service in $Services) {
        $processes = Get-Process | Where-Object { 
            $_.ProcessName -like "*$($Service.Name.Split('-')[0])*"
        }
        
        if ($processes) {
            Write-Host "$($Service.Name): Running" -ForegroundColor Green
            foreach ($process in $processes) {
                Write-Host "  - PID: $($process.Id), Memory: $([math]::Round($process.WorkingSet64/1MB, 2)) MB" -ForegroundColor Gray
            }
        } else {
            Write-Host "$($Service.Name): Not running" -ForegroundColor Red
        }
    }
    
    Write-Host "`n=== Port Status ===" -ForegroundColor Cyan
    foreach ($Service in $Services) {
        $port = Get-NetTCPConnection -LocalPort $Service.Port -ErrorAction SilentlyContinue
        if ($port) {
            Write-Host "Port $($Service.Port): Listening" -ForegroundColor Green
        } else {
            Write-Host "Port $($Service.Port): Not listening" -ForegroundColor Red
        }
    }
}

function Show-Logs {
    Write-Host "`n=== Service Logs ===" -ForegroundColor Cyan
    Write-Host "Note: Current version uses console output, please check individual service console windows for log information" -ForegroundColor Yellow
}

# Main logic
switch ($Action.ToLower()) {
    "start" {
        Write-Host "=== Starting Blog System Services ===" -ForegroundColor Cyan
        
        # Check dependencies
        Write-Host "Checking dependencies..." -ForegroundColor Yellow
        $etcdRunning = Get-NetTCPConnection -LocalPort 2379 -ErrorAction SilentlyContinue
        if (-not $etcdRunning) {
            Write-Host "Warning: ETCD service not running, please start ETCD first" -ForegroundColor Red
            Write-Host "You can use: docker run -d --name etcd -p 2379:2379 quay.io/coreos/etcd:v3.5.0" -ForegroundColor Yellow
        }
        
        $mysqlRunning = Get-NetTCPConnection -LocalPort 3306 -ErrorAction SilentlyContinue
        if (-not $mysqlRunning) {
            Write-Host "Warning: MySQL service not running, please start MySQL first" -ForegroundColor Red
        }
        
        $redisRunning = Get-NetTCPConnection -LocalPort 6379 -ErrorAction SilentlyContinue
        if (-not $redisRunning) {
            Write-Host "Warning: Redis service not running, please start Redis first" -ForegroundColor Red
        }
        
        # Start services
        foreach ($Service in $Services) {
            Start-Service $Service
            Start-Sleep -Seconds 1
        }
        
        Write-Host "`nAll services started!" -ForegroundColor Green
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
    
    "restart" {
        Write-Host "=== Restarting Blog System Services ===" -ForegroundColor Cyan
        foreach ($Service in $Services) {
            Stop-Service $Service
        }
        Start-Sleep -Seconds 2
        foreach ($Service in $Services) {
            Start-Service $Service
            Start-Sleep -Seconds 1
        }
        Write-Host "All services restarted!" -ForegroundColor Green
    }
    
    "status" {
        Get-ServiceStatus
    }
    
    "logs" {
        Show-Logs
    }
}

Write-Host "Script execution completed!" -ForegroundColor Cyan
