@echo off
chcp 65001 >nul
setlocal enabledelayedexpansion

REM 博客系统启动脚本 (Windows版本)
REM 使用方法: start.bat [option]
REM 选项:
REM   start     - 启动所有服务
REM   stop      - 停止所有服务
REM   restart   - 重启所有服务
REM   status    - 查看服务状态
REM   logs      - 查看服务日志
REM   clean     - 清理所有数据

set "SCRIPT_DIR=%~dp0"
cd /d "%SCRIPT_DIR%"

if "%1"=="" goto help
if "%1"=="help" goto help
if "%1"=="--help" goto help
if "%1"=="-h" goto help

if "%1"=="start" goto start
if "%1"=="stop" goto stop
if "%1"=="restart" goto restart
if "%1"=="status" goto status
if "%1"=="logs" goto logs
if "%1"=="clean" goto clean

echo [错误] 未知选项: %1
goto help

:start
echo [信息] 启动博客系统...
call :check_docker
if errorlevel 1 exit /b 1

call :check_docker_compose
if errorlevel 1 exit /b 1

if not exist "logs" mkdir logs
if not exist "data" mkdir data

echo [信息] 启动服务...
docker-compose up -d

echo [信息] 等待服务启动...
timeout /t 10 /nobreak >nul

call :check_services_status

echo [信息] 博客系统启动完成！
echo [信息] 访问地址: http://localhost:8080
echo [信息] 查看状态: start.bat status
goto end

:stop
echo [信息] 停止博客系统...
docker-compose down
echo [信息] 博客系统已停止
goto end

:restart
echo [信息] 重启博客系统...
call :stop
timeout /t 2 /nobreak >nul
call :start
goto end

:status
echo [信息] 服务状态:
echo.
docker-compose ps
echo.
echo [信息] 运行中的容器:
docker ps --filter "name=blog_" --format "table {{.Names}}\t{{.Status}}\t{{.Ports}}"
goto end

:logs
echo [信息] 选择要查看日志的服务:
echo 1) 用户服务
echo 2) 博客服务
echo 3) 网关服务
echo 4) MySQL
echo 5) Redis
echo 6) ETCD
echo 7) 所有服务
echo.
set /p choice="请输入选择 (1-7): "

if "%choice%"=="1" (
    docker-compose logs -f user-service
) else if "%choice%"=="2" (
    docker-compose logs -f blog-service
) else if "%choice%"=="3" (
    docker-compose logs -f gateway
) else if "%choice%"=="4" (
    docker-compose logs -f mysql
) else if "%choice%"=="5" (
    docker-compose logs -f redis
) else if "%choice%"=="6" (
    docker-compose logs -f etcd
) else if "%choice%"=="7" (
    docker-compose logs -f
) else (
    echo [错误] 无效选择
)
goto end

:clean
echo [警告] 这将删除所有数据，包括数据库、缓存等！
set /p confirm="确定要继续吗？(y/N): "
if /i "%confirm%"=="y" (
    echo [信息] 清理数据...
    docker-compose down -v
    docker system prune -f
    if exist "logs" rmdir /s /q logs
    if exist "data" rmdir /s /q data
    echo [信息] 数据清理完成
) else (
    echo [信息] 取消清理操作
)
goto end

:help
echo ================================
echo     博客系统管理脚本
echo ================================
echo 使用方法: %0 [选项]
echo.
echo 选项:
echo   start    启动所有服务
echo   stop     停止所有服务
echo   restart  重启所有服务
echo   status   查看服务状态
echo   logs     查看服务日志
echo   clean    清理所有数据
echo   help     显示此帮助信息
echo.
echo 示例:
echo   %0 start    # 启动系统
echo   %0 status   # 查看状态
echo   %0 logs     # 查看日志
goto end

:check_docker
docker info >nul 2>&1
if errorlevel 1 (
    echo [错误] Docker未运行，请先启动Docker
    exit /b 1
)
exit /b 0

:check_docker_compose
docker-compose --version >nul 2>&1
if errorlevel 1 (
    echo [错误] Docker Compose未安装，请先安装Docker Compose
    exit /b 1
)
exit /b 0

:check_services_status
echo [信息] 检查服务状态...
for %%s in (mysql redis etcd user-service blog-service gateway) do (
    docker-compose ps | findstr "%%s.*Up" >nul
    if errorlevel 1 (
        echo [警告] %%s: 未运行
    ) else (
        echo [信息] %%s: 运行中
    )
)
exit /b 0

:end
echo.
pause
