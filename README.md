# 恶魔轮盘 (Devil Wheel)

<p align="center">
  <img src="https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go&logoColor=white" alt="Go">
  <img src="https://img.shields.io/badge/WebSocket-实时通信-4FC08D?style=for-the-badge" alt="WebSocket">
  <img src="https://img.shields.io/badge/Docker-部署-2496ED?style=for-the-badge&logo=docker&logoColor=white" alt="Docker">
  <img src="https://img.shields.io/badge/License-MIT-yellow?style=for-the-badge" alt="License">
</p>

<p align="center">
  <b>🎯 生死博弈，谁能存活？</b>
</p>

<p align="center">
  一个基于Web的多人在线恶魔轮盘游戏，灵感来源于 Buckshot Roulette，支持2-4人实时对战。
</p>

---

## ✨ 功能特性

### 🎮 核心玩法
- **多人对战** - 支持2-4人同时在线对战
- **三局两胜** - 紧张刺激的三局制博弈
- **经典机制** - 对自己开枪/对敌人开枪的策略选择
- **道具系统** - 5种特色道具影响战局
- **实时通信** - WebSocket低延迟同步

### 👤 用户系统
- **账号注册/登录** - 完整的用户认证系统
- **个人资料** - 自定义昵称和头像
- **战绩统计** - 胜率、胜场等数据统计
- **好友系统** - 添加好友、查看在线状态
- **排行榜** - 全服玩家排名

### 💬 社交功能
- **好友列表** - 查看好友在线状态
- **好友请求** - 发送/接受好友申请
- **实时聊天** - 房间内文字聊天
- **游戏日志** - 完整的游戏过程记录

### 🎨 界面设计
- **现代化UI** - 暗黑风格游戏界面
- **流畅动画** - 开枪特效、状态切换动画
- **响应式布局** - 支持桌面端和移动端
- **视觉反馈** - 丰富的交互动效

---

## 📸 界面预览

### 大厅界面
- 顶部导航栏显示用户信息和在线统计
- 左侧边栏展示好友列表和好友请求
- 中间区域展示游戏模式选择和房间列表
- 底部显示全服排行榜

### 游戏界面
- 左侧玩家列表显示生命值和状态
- 中间展示霰弹枪和子弹信息
- 底部操作按钮（对自己开枪/对敌人开枪/道具/跳过）
- 右侧道具栏和聊天区域

---

## 🚀 快速开始

### 环境要求

- **Docker** (推荐) 或 **Go 1.21+**
- 现代浏览器 (Chrome/Firefox/Safari/Edge)

### 方式一：Docker一键部署（推荐）

```bash
# 克隆项目
git clone <repository-url>
cd Devil-Wheel

# 运行启动脚本
# Linux/macOS
./start.sh

# Windows
start.bat
```

访问 http://localhost:8080 开始游戏

### 方式二：源码运行

```bash
# 进入后端目录
cd backend

# 下载依赖
go mod tidy

# 运行服务
go run .

# 或编译后运行
go build -o devil-wheel .
./devil-wheel
```

访问 http://localhost:8080

---

## 📖 使用指南

### 1. 注册/登录
1. 点击右上角"注册"按钮创建账号
2. 或使用已有账号点击"登录"
3. 登录后可查看好友列表和个人战绩

### 2. 添加好友
1. 在左侧边栏点击"+添加"按钮
2. 输入好友的用户名或昵称搜索
3. 点击"添加"发送好友请求
4. 在"好友请求"中接受请求

### 3. 创建房间
1. 选择游戏模式（双人/三人/四人）
2. 输入房间名称
3. 点击"创建并进入"

### 4. 加入房间
1. 在房间列表中点击"加入"按钮
2. 或输入房间ID和昵称直接加入

### 5. 开始游戏
1. 房主在所有玩家加入后点击"开始游戏"
2. 每回合选择行动：
   - **对自己开枪** - 空弹可继续，实弹扣血换人
   - **对敌人开枪** - 无论结果都换人
   - **使用道具** - 使用各种道具
   - **跳过回合** - 放弃本回合

---

## 🎲 游戏规则详解

### 基础规则

| 项目 | 说明 |
|------|------|
| 初始生命 | 每位玩家4点生命值 |
| 伤害 | 实弹造成1点伤害（锯子效果翻倍） |
| 出局 | 生命值归零即出局 |
| 胜利条件 | 三局两胜制 |

### 子弹机制

每局随机装填2-8发子弹：
- **第1局**: 2-4发子弹
- **第2局**: 2-6发子弹
- **第3局**: 2-8发子弹

子弹比例随机，至少包含1发实弹和1发空弹。

### 道具系统

| 道具 | 图标 | 效果 |
|------|------|------|
| 放大镜 | 🔍 | 查看当前子弹类型 |
| 香烟 | 🚬 | 恢复1点生命值 |
| 手铐 | ⛓️ | 使目标跳过下一回合 |
| 锯子 | 🪚 | 下次射击伤害翻倍 |
| 饮料 | 🥤 | 退掉当前子弹 |

### 回合流程

```
1. 当前玩家回合开始
   ↓
2. 选择行动：
   - 对自己开枪 → 空弹继续/实弹扣血换人
   - 对敌人开枪 → 射击后换人
   - 使用道具 → 执行道具效果
   - 跳过回合 → 直接换人
   ↓
3. 检查游戏状态
   - 只剩1人存活 → 本局结束
   - 子弹用完 → 重新装填
   ↓
4. 切换到下一位玩家
```

---

## 🏗️ 项目架构

```
Devil-Wheel/
├── backend/                    # Go后端服务
│   ├── main.go                # 程序入口
│   ├── config/                # 配置和内存存储
│   │   └── config.go          # 全局存储定义
│   ├── models/                # 数据模型
│   │   └── room.go            # 游戏常量定义
│   ├── router/                # 路由配置
│   │   └── router.go          # API路由
│   └── service/               # 业务逻辑
│       ├── user.go            # 用户系统
│       ├── friend.go          # 好友系统
│       ├── room.go            # 房间管理
│       ├── game.go            # 游戏核心逻辑
│       ├── websocket.go       # WebSocket服务
│       ├── chat.go            # 聊天服务
│       └── item.go            # 道具配置
├── static/                     # 前端静态文件
│   ├── index.html             # 大厅页面
│   ├── game.html              # 游戏页面
│   ├── css/style.css          # 样式文件
│   └── js/                    # JavaScript文件
│       ├── index.js           # 大厅逻辑
│       └── game.js            # 游戏逻辑
├── Dockerfile                 # Docker构建
├── docker-compose.yml         # Docker编排
├── start.sh                   # Linux/macOS启动
├── start.bat                  # Windows启动
└── README.md                  # 说明文档
```

---

## 🔌 API接口文档

### 用户相关

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/user/register | 用户注册 |
| POST | /api/user/login | 用户登录 |
| GET | /api/user/:id/profile | 获取用户信息 |
| POST | /api/user/profile/update | 更新用户信息 |
| POST | /api/user/:id/logout | 用户登出 |
| GET | /api/user/:id/stats | 获取用户统计 |
| GET | /api/leaderboard | 获取排行榜 |

### 好友相关

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /api/friend/search | 搜索用户 |
| POST | /api/friend/add | 添加好友 |
| GET | /api/friend/:userId/requests | 获取好友请求 |
| POST | /api/friend/respond | 响应好友请求 |
| GET | /api/friend/:userId/list | 获取好友列表 |
| GET | /api/friend/:userId/online | 获取在线好友 |
| POST | /api/friend/:userId/remove/:friendId | 删除好友 |

### 房间相关

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/room/create | 创建房间 |
| POST | /api/room/join | 加入房间 |
| GET | /api/room/:id | 获取房间信息 |
| POST | /api/room/:id/leave | 离开房间 |
| POST | /api/room/:id/start | 开始游戏 |
| GET | /api/room/list | 获取房间列表 |

### 游戏相关

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/game/:id/action | 执行游戏动作 |
| GET | /api/game/:id/status | 获取游戏状态 |

### WebSocket

连接地址: `ws://host/ws/:roomId?player_id=xxx`

消息类型：
- `player_joined` - 玩家加入
- `player_left` - 玩家离开
- `game_started` - 游戏开始
- `shoot_result` - 射击结果
- `item_used` - 道具使用
- `turn_changed` - 回合切换
- `round_end` - 局结束
- `game_end` - 游戏结束
- `chat` - 聊天消息

---

## 🛠️ 开发计划

### 已完成 ✅
- [x] 用户注册/登录系统
- [x] 好友系统（添加/删除/在线状态）
- [x] 2-4人房间系统
- [x] 三局两胜游戏机制
- [x] 5种道具系统
- [x] 实时WebSocket通信
- [x] 游戏内聊天
- [x] 排行榜系统
- [x] 响应式UI设计
- [x] Docker一键部署

### 计划中 📋
- [ ] 数据库持久化（MySQL/Redis）
- [ ] AI对手模式
- [ ] 观战模式
- [ ] 游戏回放
- [ ] 更多道具类型
- [ ] 音效系统
- [ ] 移动端APP
- [ ] 国际化支持

---

## 🤝 贡献指南

欢迎提交Issue和Pull Request！

1. Fork 本项目
2. 创建特性分支 (`git checkout -b feature/AmazingFeature`)
3. 提交更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 创建 Pull Request

---

## 📄 许可证

本项目采用 [MIT](LICENSE) 许可证

---

## 🙏 致谢

- 灵感来源于 [Buckshot Roulette](https://store.steampowered.com/app/2835570/Buckshot_Roulette/)
- 使用 [Gin](https://github.com/gin-gonic/gin) Web框架
- 使用 [Gorilla WebSocket](https://github.com/gorilla/websocket) 实现实时通信

---

<p align="center">
  <b>🎮 享受游戏，愿运气与你同在！</b>
</p>
