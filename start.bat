@echo off
chcp 65001 >nul
echo Starting AI Chat System...

REM Check if Docker is running
docker --version >nul 2>&1
if %errorlevel% neq 0 (
    echo Docker is not installed. Please install Docker first.
    pause
    exit /b 1
)

docker-compose --version >nul 2>&1
if %errorlevel% neq 0 (
    echo Docker Compose is not installed. Please install Docker Compose first.
    pause
    exit /b 1
)

REM Create environment file if not exists
if not exist backend\.env (
    echo Creating environment configuration...
    copy backend\env.example backend\.env
    echo Please edit backend\.env file and configure your Volcano AI API key
)

REM Build and start services
echo Building and starting services...
docker-compose up --build -d

REM Wait for services to start
echo Waiting for services to start...
timeout /t 15 /nobreak >nul

REM Check service status
echo Checking service status...
docker-compose ps

echo.
echo Service startup completed!
echo Frontend: http://localhost:3000
echo Backend API: http://localhost:8080
echo Database: localhost:5432
echo Redis: localhost:6379

echo.
echo Usage instructions:
echo 1. Visit http://localhost:3000 to register an account
echo 2. Configure Volcano AI API key in backend\.env
echo 3. Restart services: docker-compose restart
echo.
echo Management commands:
echo View logs: docker-compose logs -f
echo Stop services: docker-compose down
echo Restart services: docker-compose restart

pause