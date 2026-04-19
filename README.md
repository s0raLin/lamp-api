# Lamp API - 灯具管理系统

基于 Go + Gin + GORM 的灯具管理 RESTful API 服务。

## 项目结构

```
lamp-api/
├── main.go           # 程序入口
├── .env              # 环境配置文件
├── db/
│   └── db.go         # 数据库连接与初始化
├── model/
│   └── lamp.go       # 数据模型定义
├── service/
│   └── lamp.go       # 业务逻辑层
├── handler/
│   └── lamp.go       # HTTP 处理器
├── router/
│   └── router.go     # 路由配置
└── util/
    └── getEnv.go     # 环境变量工具
```

## 技术栈

- **Go 1.21+**
- **Gin** - HTTP 框架
- **GORM** - ORM 框架
- **MySQL** - 数据库

## 快速开始

### 1. 环境要求

- Go 1.21 或更高版本
- MySQL 5.7+

### 2. 配置环境变量

创建 `.env` 文件：

```env
# 数据库配置
DB_HOST=localhost
DB_PORT=3306
DB_USER=root
DB_PASSWORD=your_password
DB_NAME=lamp_db
DB_CHARSET=utf8mb4

# 连接池配置（可选）
DB_MAX_IDLE_CONNS=10
DB_MAX_OPEN_CONNS=100
DB_CONN_MAX_LIFETIME=3600

# 应用配置
APP_PORT=8080
```

### 3. 安装依赖

```bash
go mod tidy
```

### 4. 启动服务

```bash
go run main.go
```

服务启动后访问：`http://localhost:8080`

---

## API 接口文档

### 基础信息

| 项目 | 说明 |
|------|------|
| 基础路径 | `/api/v1/lamps` |
| 认证方式 | 无 |

---

### 1. 创建灯具

**请求**
```
POST /api/v1/lamps
Content-Type: application/json
```

**请求体**
```json
{
    "brand": "Philips",
    "model": " Hue A19",
    "power": 60,
    "color_temp": 4000
}
```

**响应示例**
```json
{
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "brand": "Philips",
    "model": "Hue A19",
    "power": 60,
    "color_temp": 4000,
    "created_at": "2024-01-01T12:00:00+08:00",
    "updated_at": "2024-01-01T12:00:00+08:00"
}
```

---

### 2. 获取所有灯具

**请求**
```
GET /api/v1/lamps
```

**响应示例**
```json
[
    {
        "id": "550e8400-e29b-41d4-a716-446655440000",
        "brand": "Philips",
        "model": "Hue A19",
        "power": 60,
        "color_temp": 4000,
        "created_at": "2024-01-01T12:00:00+08:00",
        "updated_at": "2024-01-01T12:00:00+08:00"
    }
]
```

---

### 3. 获取单个灯具

**请求**
```
GET /api/v1/lamps/:id
```

**参数**
| 参数 | 类型 | 说明 |
|------|------|------|
| id | string | 灯具 UUID |

**响应示例**
```json
{
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "brand": "Philips",
    "model": "Hue A19",
    "power": 60,
    "color_temp": 4000,
    "created_at": "2024-01-01T12:00:00+08:00",
    "updated_at": "2024-01-01T12:00:00+08:00"
}
```

---

### 4. 更新灯具

**请求**
```
PUT /api/v1/lamps/:id
Content-Type: application/json
```

**请求体**
```json
{
    "brand": "Philips",
    "model": "Hue A19 V2",
    "power": 80,
    "color_temp": 5000
}
```

**响应**
```json
{
    "message": "更新成功"
}
```

---

### 5. 删除灯具

**请求**
```
DELETE /api/v1/lamps/:id
```

**响应**
```json
{
    "message": "删除成功"
}
```

---

## 数据模型

### Lamp 灯具表

| 字段 | 类型 | 说明 | 约束 |
|------|------|------|------|
| id | varchar(36) | 主键 UUID | 主键 |
| brand | varchar | 品牌 | 非空、索引 |
| model | varchar | 型号 | 非空、索引 |
| power | int | 功率 (W) | 非空，最小 1 |
| color_temp | int | 色温 (K) | 非空，2700-6500 |
| created_at | datetime | 创建时间 | 自动 |
| updated_at | datetime | 更新时间 | 自动 |
| deleted_at | datetime | 删除时间 | 软删除 |

---

## 业务流程图

```
┌─────────────┐
│   Client    │
└──────┬──────┘
       │
       ▼
┌─────────────┐     ┌─────────────┐     ┌─────────────┐
│   Router    │────▶│   Handler   │────▶│  Service    │
│  (路由层)   │     │  (处理层)   │     │  (业务层)   │
└─────────────┘     └─────────────┘     └──────┬──────┘
                                               │
                                               ▼
                                        ┌─────────────┐
                                        │     DB      │
                                        │  (GORM)     │
                                        └─────────────┘
```

---

## 项目截图

### 目录结构

![项目结构](images/structure.png)

### API 测试 (ApiFox/浏览器)

![API 测试](images/api-test1.png)
![API 测试](images/api-test2.png)
![API 测试](images/api-test3.png)
![API 测试](images/api-test4.png)

### 数据库表结构

![数据库结构](images/database.png)

---

## 常见问题

### 1. 连接数据库失败

检查 `.env` 文件中的数据库配置是否正确，确保 MySQL 服务已启动。

### 2. 端口被占用

修改 `.env` 中的 `APP_PORT` 为其他端口。

### 3. 迁移表失败

确保数据库用户有创建表的权限。

---

## 扩展建议

- [ ] 添加 JWT 认证
- [ ] 添加分页功能
- [ ] 添加搜索/过滤功能
- [ ] 添加日志记录
- [ ] 添加单元测试
- [ ] 使用 Docker 部署
