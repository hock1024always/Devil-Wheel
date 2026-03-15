@echo off
chcp 65001 >nul
echo ========================================
echo   恶魔轮盘 (Devil Wheel)
echo   一键启动脚本
echo ========================================
echo.

REM 检查Docker是否安装
docker --version >nul 2>&1
if errorlevel 1 (
    echo 错误: 未检测到Docker，请先安装Docker Desktop
    echo 安装指南: https://docs.docker.com/desktop/install/windows-install/
    pause
    exit /b 1
)

echo 正在构建并启动服务...
docker-compose up -d --build

if errorlevel 1 (
    echo 启动失败，请检查日志
    docker-compose logs
    pause
    exit /b 1
)

echo.
echo ========================================
echo   启动成功!
echo   访问地址: http://localhost:8080
echo ========================================
echo.
echo 常用命令:
echo   查看日志: docker-compose logs -f
echo   停止服务: docker-compose down
echo   重启服务: docker-compose restart
echo.
pause
