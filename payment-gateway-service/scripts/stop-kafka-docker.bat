@echo off
echo Stopping Kafka Docker container...

REM Check if Docker is installed
docker --version >nul 2>&1
if %errorlevel% neq 0 (
    echo Docker is not installed or not in PATH
    exit /b 1
)

REM Stop Kafka using Docker Compose
docker-compose down

if %errorlevel% equ 0 (
    echo Kafka container stopped successfully
) else (
    echo Failed to stop Kafka container
    exit /b 1
)