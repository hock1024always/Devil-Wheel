# 恶魔轮盘 (Devil Wheel)

一个基于Web的多人在线恶魔轮盘游戏，支持2-4人同时对战。

## 功能特性

- 🎯 支持2-4人在线对战
- 🔫 2-8发随机实弹虚弹
- 🛠️ 6种特色道具系统
- 🌐 实时WebSocket通信
- 📱 响应式前端界面

## 道具系统

1. **实弹虚弹转换器** - 将一颗实弹转换为虚弹
2. **伤害翻倍刀** - 下次射击伤害翻倍
3. **退子弹的啤酒** - 退出一颗子弹
4. **偷别人道具的夹子** - 随机偷取其他玩家一个道具
5. **恢复伤害的烟** - 恢复部分生命值
6. **锁住对方一回合的手铐** - 锁住目标玩家一回合

## 技术架构

### 后端 (Go + Gin)
- **框架**: Gin Web Framework
- **数据库**: MySQL + GORM
- **实时通信**: WebSocket (gorilla/websocket)
- **架构**: MVC模式 (main/router/service/models)

### 前端 (HTML/CSS/JavaScript)
- **纯前端三件套**: 无框架依赖
- **响应式设计**: 支持移动端
- **实时通信**: 原生WebSocket API

## 项目结构

```
Devil-Wheel/
├── backend/                    # Go后端
│   ├── main.go                # 程序入口
│   ├── router/                # 路由层
│   │   └── router.go
│   ├── service/               # 业务逻辑层
│   │   ├── room.go           # 房间管理
│   │   ├── game.go           # 游戏逻辑
│   │   ├── item.go           # 道具管理
│   │   └── websocket.go      # WebSocket服务
│   ├── models/               # 数据模型
│   │   └── room.go           # 数据库模型
│   └── config/               # 配置管理
│       └── config.go
├── frontend/                  # 前端页面
│   ├── index.html            # 首页（组队界面）
│   ├── game.html             # 游戏界面
│   ├── css/
│   │   └── style.css         # 样式文件
│   └── js/
│       ├── index.js          # 首页逻辑
│       └── game.js           # 游戏逻辑
├── config/                   # 配置文件
│   └── game.json             # 游戏配置
└── docs/                     # 文档
    └── api.md                # API文档
```

## 快速开始

### 环境要求

- Go 1.21+
- MySQL 5.7+
- Node.js (可选，用于前端开发)

### 安装依赖

```bash
cd backend
go mod tidy
```

### 配置数据库

1. 创建MySQL数据库
```sql
CREATE DATABASE devil_wheel CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

2. 修改环境变量或config/config.go中的数据库配置
```go
DB_HOST=localhost
DB_PORT=3306
DB_USER=root
DB_PASSWORD=your_password
DB_NAME=devil_wheel
```

### 运行项目

```bash
# 后端
cd backend
go run .

# 前端通过浏览器访问 http://localhost:8080
```

## API文档

详细的API文档请查看 [docs/api.md](docs/api.md)

## 开发进度

### ✅ 已完成 (v1.0.0)
- [x] 后端基础框架搭建 (Gin + GORM + MySQL)
- [x] 数据库模型设计和数据持久化
- [x] 完整的HTTP REST API接口
- [x] WebSocket实时通信系统
- [x] 前端响应式页面设计
- [x] 轮盘转动和子弹生成逻辑
- [x] 伤害计算和生命值管理
- [x] 回合管理和玩家轮流系统
- [x] 完整的6种道具功能实现
- [x] 轮盘旋转动画效果
- [x] 实时游戏状态同步
- [x] 游戏开始/结束流程
- [x] 完整的API文档

### 🎮 核心功能
- **房间系统**: 创建/加入/离开房间，支持2-4人游戏
- **游戏引擎**: 随机子弹生成，实虚弹比例可配置
- **道具系统**: 6种特色道具，影响游戏进程
- **实时对战**: WebSocket实时通信，状态同步
- **动画效果**: 轮盘旋转动画，游戏结果提示
- **用户界面**: 现代化响应式设计，支持移动端

### 🔄 后续优化
- [ ] 音效系统
- [ ] 更多游戏模式
- [ ] 玩家统计和排行榜
- [ ] 游戏回放功能
- [ ] AI对手模式
- [ ] 国际化支持

## 游戏规则

### 基本规则
1. **准备阶段**: 玩家创建或加入房间，选择游戏模式（2-4人）
2. **游戏开始**: 系统随机生成2-8发子弹，实弹比例30%-70%随机
3. **轮流行动**: 玩家按顺序轮流进行以下操作：
   - 旋转轮盘（决定下一发是实弹还是虚弹）
   - 开枪射击
   - 使用道具
   - 跳过回合

### 伤害机制
- **实弹**: 造成50点伤害，生命值降至0时死亡
- **虚弹**: 不造成伤害，安全通过
- **特殊效果**: 某些道具可以翻倍伤害或恢复生命

### 道具系统
游戏中随机分配6种道具，每位玩家初始获得1-3个道具：

1. **实弹虚弹转换器** 🎯
   - 将下一发实弹转换为虚弹，确保安全

2. **伤害翻倍刀** ⚔️
   - 下次射击伤害翻倍（100点伤害）

3. **退子弹的啤酒** 🍺
   - 移除一发子弹，增加安全系数

4. **偷别人道具的夹子** 🛠️
   - 随机偷取其他玩家一个道具

5. **恢复伤害的烟** 🚬
   - 恢复25点生命值，最高100点

6. **锁住对方一回合的手铐** ⛓️
   - 锁住目标玩家，使其跳过一回合

### 胜利条件
- **最后存活**: 房间内最后一名存活玩家获胜
- **全员死亡**: 理论上不会发生，总有安全弹

### 特殊说明
- 游戏开始时，所有玩家生命值为100
- 子弹序列完全随机，无法预测
- 道具使用时机很重要，合理分配资源是取胜关键

## 贡献指南

1. Fork 本项目
2. 创建特性分支 (`git checkout -b feature/AmazingFeature`)
3. 提交更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 创建 Pull Request

## 部署说明

### 开发环境
```bash
# 克隆项目
git clone <repository-url>
cd devil-wheel

# 启动项目
./start.bat  # Windows
# 或手动执行:
# cd backend && go run .
```

### 生产环境
```bash
# 1. 配置环境变量
export DB_HOST=your_mysql_host
export DB_PORT=3306
export DB_USER=your_username
export DB_PASSWORD=your_password
export DB_NAME=devil_wheel

# 2. 编译项目
cd backend
go build -o devil-wheel .

# 3. 运行服务
./devil-wheel

# 4. 配置反向代理 (Nginx示例)
server {
    listen 80;
    server_name your-domain.com;

    location / {
        proxy_pass http://127.0.0.1:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }

    location /ws {
        proxy_pass http://127.0.0.1:8080;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
    }
}
```

### Docker部署
```dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY backend/ .
RUN go mod tidy && go build -o devil-wheel .

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/devil-wheel .
COPY --from=builder /app/static ./static
CMD ["./devil-wheel"]
```

## 技术特点

- **高性能**: Go语言编写，后端性能优异
- **实时通信**: WebSocket保证低延迟游戏体验
- **可扩展**: 模块化设计，易于添加新功能
- **跨平台**: 支持Windows、Linux、macOS
- **响应式**: 前端适配各种设备屏幕

## 贡献指南

1. Fork 本项目
2. 创建特性分支 (`git checkout -b feature/AmazingFeature`)
3. 提交更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 创建 Pull Request

## 许可证

本项目采用 MIT 许可证 - 查看 [LICENSE](LICENSE) 文件了解详情