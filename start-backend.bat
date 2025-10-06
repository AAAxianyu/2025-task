@echo off
chcp 65001 >nul
echo Starting AI Chat System Backend...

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
    echo # Database configuration > backend\.env
    echo DB_HOST=postgres >> backend\.env
    echo DB_PORT=5432 >> backend\.env
    echo DB_NAME=ai_chat >> backend\.env
    echo DB_USER=ai_chat >> backend\.env
    echo DB_PASSWORD=ai_chat_password >> backend\.env
    echo DB_SSLMODE=disable >> backend\.env
    echo. >> backend\.env
    echo # Redis configuration >> backend\.env
    echo REDIS_HOST=redis >> backend\.env
    echo REDIS_PORT=6379 >> backend\.env
    echo REDIS_PASSWORD= >> backend\.env
    echo REDIS_DB=0 >> backend\.env
    echo. >> backend\.env
    echo # JWT configuration >> backend\.env
    echo JWT_SECRET=your_jwt_secret_key_here_change_in_production >> backend\.env
    echo JWT_EXPIRE_HOURS=24 >> backend\.env
    echo. >> backend\.env
    echo # Volcano AI configuration >> backend\.env
    echo VOLCANO_AI_API_KEY=your_volcano_ai_api_key_here >> backend\.env
    echo VOLCANO_AI_BASE_URL=https://ark.cn-beijing.volces.com/api/v3 >> backend\.env
    echo. >> backend\.env
    echo # Server configuration >> backend\.env
    echo PORT=8080 >> backend\.env
    echo HOST=0.0.0.0 >> backend\.env
    echo GIN_MODE=debug >> backend\.env
    echo Please edit backend\.env file and configure your Volcano AI API key
)

REM Start only backend services
echo Starting backend services...
docker-compose up postgres redis backend -d

REM Wait for services to start
echo Waiting for services to start...
timeout /t 15 /nobreak >nul

REM Check service status
echo Checking service status...
docker-compose ps

echo.
echo Backend services started!
echo Backend API: http://localhost:8080
echo Database: localhost:5432
echo Redis: localhost:6379

echo.
echo Usage instructions:
echo 1. Configure Volcano AI API key in backend\.env
echo 2. Test API: curl http://localhost:8080/api/auth/register
echo 3. View logs: docker-compose logs -f backend
echo.
echo Management commands:
echo View logs: docker-compose logs -f
echo Stop services: docker-compose down
echo Restart services: docker-compose restart

pause


