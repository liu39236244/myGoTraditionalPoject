# Go-Zero + Gin-Vue-Admin 混合架构项目

## 项目架构

本项目结合了 **go-zero** 微服务框架和 **gin-vue-admin** 管理后台，提供高性能、可扩展的解决方案。

```
project-root/
├── services/                    # go-zero 微服务
│   ├── api-gateway/            # API 网关 (Port: 8888)
│   ├── data-parser/            # 数据解析服务 (Port: 8001)
│   └── data-receiver/          # 数据接收服务 (Port: 8002)
│
├── admin/                       # gin-vue-admin 管理后台
│   ├── server/                 # Gin 后端
│   └── web/                    # Vue 前端
│
├── common/                      # 公共模块
├── proto/                       # gRPC 定义
└── deploy/                      # 部署配置
```

## 服务说明

### 1. API Gateway (端口: 8888)
- 统一入口，路由请求到各个微服务
- 健康检查: `GET /api/health`

### 2. Data Parser Service (端口: 8001)
- 高性能数据解析服务
- 支持 JSON、CSV 等格式解析
- API: `POST /api/parser/parse`

### 3. Data Receiver Service (端口: 8002)
- 高性能数据接收服务
- 支持多数据源接收
- API: `POST /api/receiver/receive`

### 4. Gin-Vue-Admin (端口: 8880)
- 管理后台系统
- 用户管理、权限管理、业务管理

## 快速开始

### 1. 安装依赖

```bash
# Windows
install-deps.bat

# Linux/Mac
./install-deps.sh
```

### 2. 启动服务

```bash
# Windows
start-services.bat

# Linux/Mac
./start-services.sh
```

### 3. 访问服务

- API Gateway: http://localhost:8888
- Data Parser: http://localhost:8001
- Data Receiver: http://localhost:8002
- Gin-Vue-Admin: http://localhost:8880

## API 测试

### 健康检查
```bash
curl http://localhost:8888/api/health
```

### 数据解析
```bash
curl -X POST http://localhost:8001/api/parser/parse \
  -H "Content-Type: application/json" \
  -d '{
    "dataType": "json",
    "data": "{\"name\":\"test\",\"value\":123}"
  }'
```

### 数据接收
```bash
curl -X POST http://localhost:8002/api/receiver/receive \
  -H "Content-Type: application/json" \
  -d '{
    "source": "test-source",
    "data": "sample data"
  }'
```

## 技术栈

### 后端
- **go-zero**: 微服务框架
- **gin-vue-admin**: 管理后台框架
- **Go 1.24**: 编程语言

### 前端
- **Vue3**: 前端框架
- **Element Plus**: UI 组件库
- **TypeScript**: 类型安全

## 开发指南

### 添加新的微服务

1. 在 `services/` 目录下创建新服务
2. 定义 API 文件 (`.api`)
3. 生成代码结构
4. 实现业务逻辑

### 配置修改

每个服务的配置文件位于 `etc/` 目录下：
- `api-gateway.yaml`
- `data-parser.yaml`
- `data-receiver.yaml`

## 许可证

MIT License
