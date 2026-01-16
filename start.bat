@echo off
echo ========================================
echo        恶魔轮盘游戏启动脚本
echo ========================================

echo 检查Go环境...
go version >nul 2>&1
if errorlevel 1 (
    echo 错误: 未安装Go语言环境
    echo 请访问 https://golang.org/dl/ 下载并安装Go
    pause
    exit /b 1
)

echo 正在下载Go依赖...
cd backend
go mod tidy
if errorlevel 1 (
    echo 错误: 依赖下载失败
    pause
    exit /b 1
)

echo 正在编译项目...
go build -o devil-wheel.exe .
if errorlevel 1 (
    echo 错误: 编译失败
    pause
    exit /b 1
)

echo 正在启动后端服务器...
start "Devil Wheel Backend" devil-wheel.exe

echo 等待服务器启动...
timeout /t 3 /nobreak > nul

echo.
echo ========================================
echo          服务器启动成功！
echo ========================================
echo.
echo 游戏访问地址:
echo http://localhost:8080
echo.
echo 操作说明:
echo 1. 在首页选择游戏模式创建房间
echo 2. 复制房间ID分享给朋友
echo 3. 所有玩家加入后，房主点击"开始游戏"
echo 4. 享受游戏乐趣！
echo.
echo 按任意键停止服务器...
pause > nul

echo 正在停止服务器...
taskkill /FI "WINDOWTITLE eq Devil Wheel Backend*" /T /F > nul 2>nul

echo 服务器已停止。
echo 感谢使用恶魔轮盘游戏！
pause