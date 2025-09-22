@echo off
echo Starting Kafka using Docker...

REM Check if Docker is installed
docker --version >nul 2>&1
if %errorlevel% neq 0 (
    echo Docker is not installed or not in PATH
    echo Please install Docker Desktop from https://www.docker.com/products/docker-desktop
    exit /b 1
)

REM Create data directory if it doesn't exist
if not exist "kafka-data" mkdir "kafka-data"

REM Start Kafka using Docker Compose
echo Starting Kafka container...
docker-compose up -d

if %errorlevel% equ 0 (
    echo Kafka is starting...
    echo.
    echo To check if Kafka is running:
    echo   docker-compose logs -f
    echo.
    echo To stop Kafka:
    echo   docker-compose down
    echo.
    echo Kafka should be available at localhost:9092
) else (
    echo Failed to start Kafka
    exit /b 1
)