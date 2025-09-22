@echo off
echo Verifying Kafka scripts setup...

REM Check if scripts directory exists
if not exist "scripts" (
    echo ERROR: scripts directory not found!
    exit /b 1
)

REM Check required files
set REQUIRED_FILES=scripts\docker-compose.yml scripts\start-kafka-docker.bat scripts\stop-kafka-docker.bat scripts\setup-kafka-kraft.bat scripts\setup-kafka-complete.bat

for %%f in (%REQUIRED_FILES%) do (
    if not exist "%%f" (
        echo ERROR: Required file not found: %%f
        exit /b 1
    )
)

echo All required script files are present.
echo.
echo Scripts directory contents:
dir scripts
echo.
echo Setup complete! You can now use the scripts in the scripts directory to manage Kafka.