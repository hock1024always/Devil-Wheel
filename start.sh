#!/bin/bash

# 恶魔轮盘 - 一键启动脚本

echo "========================================"
echo "  恶魔轮盘 (Devil Wheel)"
echo "  一键启动脚本"
echo "========================================"
echo ""

# 检查Docker是否安装
if ! command -v docker &> /dev/null; then
    echo "错误: 未检测到Docker，请先安装Docker"
    echo "安装指南: https://docs.docker.com/get-docker/"
    exit 1
fi

# 检查docker-compose是否安装
if ! command -v docker-compose &> /dev/null; then
    echo "错误: 未检测到docker-compose，请先安装"
    exit 1
fi

echo "正在构建并启动服务..."
docker-compose up -d --build

if [ $? -eq 0 ]; then
    echo ""
    echo "========================================"
    echo "  启动成功!"
    echo "  访问地址: http://localhost:8080"
    echo "========================================"
    echo ""
    echo "常用命令:"
    echo "  查看日志: docker-compose logs -f"
    echo "  停止服务: docker-compose down"
    echo "  重启服务: docker-compose restart"
else
    echo "启动失败，请检查日志"
    docker-compose logs
fi
