# 恶魔轮盘 API 文档

## 基础信息

- **基础URL**: `http://localhost:8080`
- **认证方式**: 无需认证（房间ID作为标识）
- **数据格式**: JSON
- **字符编码**: UTF-8

## 通用响应格式

```json
{
  "code": 200,
  "data": {},
  "message": "操作成功"
}
```

## 房间相关接口

### 创建房间

**接口地址**: `POST /api/room/create`

**请求参数**:
```json
{
  "name": "房间名称",
  "max_players": 4
}
```

**响应示例**:
```json
{
  "code": 200,
  "data": {
    "id": "uuid-string",
    "name": "房间名称",
    "max_players": 4,
    "status": "waiting",
    "created_at": "2025-01-17T12:00:00Z"
  },
  "message": "房间创建成功"
}
```

### 加入房间

**接口地址**: `POST /api/room/join`

**请求参数**:
```json
{
  "room_id": "房间ID",
  "name": "玩家名称"
}
```

**响应示例**:
```json
{
  "code": 200,
  "data": {
    "room": {
      "id": "uuid-string",
      "name": "房间名称",
      "max_players": 4,
      "status": "waiting",
      "players": [...]
    },
    "player": {
      "id": "uuid-string",
      "name": "玩家名称",
      "health": 100,
      "is_alive": true,
      "position": 0
    }
  },
  "message": "加入房间成功"
}
```

### 获取房间信息

**接口地址**: `GET /api/room/{room_id}`

**响应示例**:
```json
{
  "code": 200,
  "data": {
    "id": "uuid-string",
    "name": "房间名称",
    "max_players": 4,
    "status": "playing",
    "players": [
      {
        "id": "uuid-string",
        "name": "玩家1",
        "health": 100,
        "is_alive": true,
        "position": 0,
        "items": [
          {
            "id": 1,
            "item_type": "converter",
            "quantity": 1
          }
        ]
      }
    ],
    "game": {
      "id": 1,
      "room_id": "uuid-string",
      "current_player": 0,
      "round": 1,
      "status": "playing",
      "bullets": "json-string",
      "created_at": "2025-01-17T12:00:00Z"
    }
  }
}
```

### 离开房间

**接口地址**: `POST /api/room/{room_id}/leave`

**请求参数**:
```json
{
  "player_id": "玩家ID"
}
```

**响应示例**:
```json
{
  "code": 200,
  "message": "离开房间成功"
}
```

### 开始游戏

**接口地址**: `POST /api/room/{room_id}/start`

**响应示例**:
```json
{
  "code": 200,
  "message": "游戏开始"
}
```

## 游戏相关接口

### 执行游戏动作

**接口地址**: `POST /api/game/{room_id}/action`

**请求参数**:
```json
{
  "player_id": "玩家ID",
  "action": "shoot|use_item|skip",
  "item_type": "道具类型（使用道具时）",
  "target_id": "目标玩家ID（某些道具需要）"
}
```

**响应示例**:
```json
{
  "code": 200,
  "message": "动作执行成功"
}
```

### 获取游戏状态

**接口地址**: `GET /api/game/{room_id}/status`

**响应示例**: 同获取房间信息

## 道具相关接口

### 获取道具配置

**接口地址**: `GET /api/item/config`

**响应示例**:
```json
{
  "code": 200,
  "data": [
    {
      "id": 1,
      "type": "converter",
      "name": "实弹虚弹转换器",
      "description": "将一颗实弹转换为虚弹",
      "probability": 0.2,
      "max_quantity": 1,
      "created_at": "2025-01-17T12:00:00Z"
    }
  ]
}
```

## WebSocket 实时通信

### 连接地址

`ws://localhost:8080/ws/{room_id}`

### 消息格式

#### 发送消息格式
```json
{
  "type": "消息类型",
  "player_id": "玩家ID",
  "data": {}
}
```

#### 接收消息格式
```json
{
  "type": "消息类型",
  "data": {},
  "room_id": "房间ID"
}
```

### 消息类型

- `join`: 玩家加入
- `game_update`: 游戏状态更新
- `wheel_spun`: 轮盘旋转结果
- `game_action`: 游戏动作执行

## 健康检查

**接口地址**: `GET /api/health`

**响应示例**:
```json
{
  "status": "ok"
}
```

## 错误码说明

- `200`: 成功
- `400`: 请求参数错误
- `404`: 资源不存在
- `500`: 服务器内部错误

## 数据模型说明

### 道具类型

- `converter`: 实弹虚弹转换器
- `knife`: 伤害翻倍刀
- `beer`: 退子弹的啤酒
- `clip`: 偷别人道具的夹子
- `cigarette`: 恢复伤害的烟
- `handcuffs`: 锁住对方一回合的手铐

### 游戏动作类型

- `shoot`: 开枪射击
- `use_item`: 使用道具
- `skip`: 跳过回合

### 房间状态

- `waiting`: 等待玩家
- `playing`: 游戏进行中
- `finished`: 游戏结束